package bedrock

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"sync"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/go-raknet"
	"github.com/sandertv/gophertunnel/minecraft"
)

const DatagramLayer = "raknet_udp_payload"
const DatagramBoundary = "RakNet UDP socket observations include pre-authentication traffic until capture shutdown. No IP headers, kernel drops, other transports or peer delivery guarantees. Full read buffers may be truncated."

// DatagramCapture owns the observation lifetime, not the network sockets.
type DatagramCapture struct {
	mu       sync.Mutex
	recorder *capture.Recorder
	err      error
}

func NewDatagramCapture(r *capture.Recorder, enabled bool) *DatagramCapture {
	if !enabled {
		return nil
	}
	return &DatagramCapture{recorder: r}
}

func (d *DatagramCapture) Stop() error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.recorder = nil
	return d.err
}

type observedRakNet struct {
	logger                       *slog.Logger
	settings                     minecraft.RakNet
	sink                         *DatagramCapture
	session, connection, channel string
	hop                          int
}

// Wrap preserves custom and identity-aware transports unchanged.
func (d *DatagramCapture) Wrap(base minecraft.Network, logger *slog.Logger, session, connection, channel string, hop int) minecraft.Network {
	if d == nil {
		return base
	}
	var settings minecraft.RakNet
	switch r := base.(type) {
	case nil:
	case minecraft.RakNet:
		settings = r
	case *minecraft.RakNet:
		settings = *r
	default:
		return base
	}
	return observedRakNet{logger: logger, settings: settings, sink: d, session: session, connection: connection, channel: channel, hop: hop}
}

func (n observedRakNet) dialer(stage string) raknet.Dialer {
	return raknet.Dialer{ErrorLog: n.logger, MaxMTU: n.settings.MaxMTU, ClientGUID: n.settings.ClientGUID, UpstreamDialer: udpTap{network: n, stage: stage}}
}
func (n observedRakNet) DialContext(ctx context.Context, address string) (net.Conn, error) {
	return n.dialer("raknet.dial").DialContext(ctx, address)
}
func (n observedRakNet) PingContext(ctx context.Context, address string) ([]byte, error) {
	return n.dialer("raknet.ping").PingContext(ctx, address)
}
func (n observedRakNet) Listen(address string) (minecraft.NetworkListener, error) {
	n.connection, n.hop = "", 0
	return (raknet.ListenConfig{ErrorLog: n.logger, UpstreamPacketListener: udpTap{network: n, stage: "raknet.listener"}}).Listen(address)
}

type udpTap struct {
	network observedRakNet
	stage   string
}

func (t udpTap) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	var dialer net.Dialer
	if t.network.settings.LocalAddr != nil {
		dialer.LocalAddr = t.network.settings.LocalAddr
	}
	c, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}
	return &udpStream{Conn: c, tap: t}, nil
}

func (t udpTap) ListenPacket(network, address string) (net.PacketConn, error) {
	c, err := (&net.ListenConfig{}).ListenPacket(context.Background(), network, address)
	if err != nil {
		return nil, err
	}
	return &udpListener{PacketConn: c, tap: t}, nil
}

type udpStream struct {
	net.Conn
	tap udpTap
}
type udpListener struct {
	net.PacketConn
	tap udpTap
}

func (c *udpStream) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.tap.record(false, c.RemoteAddr(), c.LocalAddr(), b, n, err)
	return n, err
}
func (c *udpStream) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.tap.record(true, c.LocalAddr(), c.RemoteAddr(), b, n, err)
	return n, err
}
func (c *udpListener) ReadFrom(b []byte) (int, net.Addr, error) {
	n, peer, err := c.PacketConn.ReadFrom(b)
	c.tap.record(false, peer, c.LocalAddr(), b, n, err)
	return n, peer, err
}
func (c *udpListener) WriteTo(b []byte, peer net.Addr) (int, error) {
	n, err := c.PacketConn.WriteTo(b, peer)
	c.tap.record(true, c.LocalAddr(), peer, b, n, err)
	return n, err
}

func (t udpTap) record(write bool, src, dst net.Addr, b []byte, n int, opErr error) {
	if !write && n == 0 && errors.Is(opErr, net.ErrClosed) {
		return
	}
	network := t.network
	d := network.sink
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.recorder == nil {
		return
	}
	op := "read"
	meta := map[string]any{"bytes": n}
	if write {
		op = "write"
		meta["attempted_bytes"] = len(b)
	} else {
		meta["buffer_bytes"] = len(b)
		meta["possible_truncation"] = n == len(b)
		b = b[:n]
		if n == 0 && opErr != nil {
			b = nil
		}
	}
	meta["operation"] = op
	if b != nil {
		describeDatagram(b, meta)
	}
	data, err := json.Marshal(meta)
	if err == nil {
		direction := capture.DirectionServerToClient
		if write == (network.channel == "upstream") {
			direction = capture.DirectionClientToServer
		}
		event := capture.Event{Kind: "transport.datagram", Stage: t.stage, SessionID: network.session, ConnectionID: network.connection, Hop: network.hop, Channel: network.channel, Direction: direction, Source: endpoint(src), Destination: endpoint(dst), Severity: capture.SeverityDebug, Data: data}
		if opErr != nil {
			event.Error = captureError(op, opErr)
			event.Severity = capture.SeverityWarn
			if b == nil {
				event.Kind = "transport.socket_error"
			}
		}
		_, err = d.recorder.Record(context.Background(), capture.Record{Event: event, Raw: b, Representation: DatagramLayer, MediaType: "application/octet-stream"})
	}
	if d.err == nil {
		d.err = err
	}
}

func uint24LE(p []byte) uint32 { return uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 }

func describeDatagram(b []byte, m map[string]any) {
	if len(b) == 0 {
		m["class"] = "empty"
		return
	}
	m["first_byte"] = b[0]
	if b[0]&0x80 == 0 {
		m["class"] = "unconnected_or_unknown"
		return
	}
	switch b[0] & 0x60 {
	case 0:
		m["class"] = "data"
		if len(b) < 4 {
			m["parse_error"] = "short sequence"
			return
		}
		m["datagram_sequence"] = uint24LE(b[1:])
		return
	case 0x40:
		m["class"] = "ack"
	case 0x20:
		m["class"] = "nack"
	default:
		m["class"] = "unknown"
		m["parse_error"] = "conflicting acknowledgement flags"
		return
	}
	if len(b) < 3 {
		m["parse_error"] = "short record count"
		return
	}
	count := binary.BigEndian.Uint16(b[1:])
	m["record_count"] = count
	rest := b[3:]
	var ranges [][2]uint32
	for range count {
		if len(rest) < 4 || rest[0] > 1 || rest[0] == 0 && len(rest) < 7 {
			m["parse_error"] = "invalid acknowledgement record"
			break
		}
		lo := uint24LE(rest[1:])
		hi := lo
		if rest[0] == 0 {
			hi = uint24LE(rest[4:])
			rest = rest[3:]
			if hi < lo {
				m["parse_error"] = "reversed range"
			}
		}
		ranges = append(ranges, [2]uint32{lo, hi})
		rest = rest[4:]
	}
	m["ranges"] = ranges
	if len(rest) != 0 {
		m["unread_bytes"] = len(rest)
	}
}

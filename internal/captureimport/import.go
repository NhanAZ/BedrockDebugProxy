// Package captureimport normalizes local packet files into separate v1 sessions.
package captureimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/buildinfo"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const (
	maxSource  = 16 << 30
	maxRecord  = 16 << 20
	maxPackets = 2000000
)

type Result struct {
	ID               string `json:"capture_id"`
	SHA              string `json:"source_sha256"`
	Packets          int    `json:"packets"`
	HeaderErrors     int    `json:"header_errors"`
	ClockAdjustments int    `json:"clock_adjustments"`
}

type observation struct {
	time           time.Time
	direction      capture.Direction
	channel, stage string
	bytes          []byte
	declared       *capture.PacketInfo
	data           map[string]any
}

type source struct {
	start     time.Time
	version   int
	protocol  int
	game      string
	cacheSize int64
	count     int
}

type visitor func(observation) error

func scan(ctx context.Context, r io.Reader, format string, visit visitor) (source, error) {
	var s source
	if err := ctx.Err(); err != nil {
		return s, err
	}
	var expanded int64
	accept := func(o observation) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.count++
		expanded += int64(len(o.bytes))
		if s.count > maxPackets || expanded > maxSource {
			return errors.New("import exceeds 2000000 packets or 16 GiB of packet bytes")
		}
		if s.start.IsZero() {
			s.start = o.time
		}
		if !validTime(o.time) || o.time.After(s.start.Add(time.Duration(1<<63-1))) {
			return errors.New("timestamp outside nanosecond range")
		}
		if visit != nil {
			return visit(o)
		}
		return nil
	}
	var err error
	switch format {
	case "proxypass":
		err = readProxyPass(r, &s, accept)
	case "pcap2":
		err = readPCAP2(r, &s, accept)
	default:
		return s, errors.New("unsupported input format")
	}
	if err == nil && s.count == 0 {
		err = errors.New("capture contains no packet records")
	}
	return s, err
}

func validTime(t time.Time) bool {
	return t.Equal(time.Unix(0, t.UnixNano()))
}

// Import preflights the entire container before reserving the destination.
// The second parse only reads the preserved, digest-checked source.
func Import(ctx context.Context, format, path, destination string) (Result, error) {
	var result Result
	file, err := os.Open(path)
	if err != nil {
		return result, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return result, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSource {
		return result, errors.New("expected a regular source file up to 16 GiB")
	}
	hash := sha256.New()
	size := info.Size()
	meta, err := scan(ctx, io.TeeReader(io.NewSectionReader(file, 0, size), hash), format, nil)
	if err != nil {
		return result, fmt.Errorf("validate %s: %w", format, err)
	}
	result.SHA = hex.EncodeToString(hash.Sum(nil))
	result.ID = format + "-" + result.SHA
	if err := os.Mkdir(destination, 0700); err != nil {
		return result, fmt.Errorf("reserve new capture directory: %w", err)
	}
	now := meta.start
	options := map[string]string{"source_format": format, "source_version": fmt.Sprint(meta.version), "source_sha256": result.SHA}
	if meta.protocol > 0 {
		options["source_protocol"] = fmt.Sprint(meta.protocol)
	}
	if meta.game != "" {
		options["source_game_version"] = meta.game
	}
	recorder, err := capture.New(destination, capture.Options{
		CaptureID: result.ID, GeneratorName: "bedrock-engineering-suite-import", Version: buildinfo.Version, Commit: buildinfo.Commit,
		Now: func() time.Time { return now }, Values: options, WriterQueueCapacity: 1,
		RawLayers:   []string{"import.source", "packet.raw"},
		Limitations: []string{"Imported observations only. Source may omit packets. No local body decoding, session verification or resource-pack reconstruction."},
	})
	if err != nil {
		return result, err
	}
	err = record(ctx, file, size, recorder, format, meta, &now, &result)
	if err != nil {
		return result, errors.Join(err, recorder.Close("failed", err))
	}
	if err := recorder.Close("closed", nil); err != nil {
		return result, err
	}
	verified, err := capture.Verify(destination)
	if err != nil {
		return result, err
	}
	if len(verified.Issues) > 0 {
		return result, fmt.Errorf("import verification failed with %d issues", len(verified.Issues))
	}
	return result, nil
}

func record(ctx context.Context, file *os.File, size int64, r *capture.Recorder, format string, meta source, now *time.Time, result *Result) error {
	details := map[string]any{"format": format, "version": meta.version, "packets": meta.count}
	if format == "pcap2" {
		details["opaque_cache_bytes"] = meta.cacheSize
	}
	data, err := json.Marshal(details)
	if err != nil {
		return err
	}
	origin, err := r.RecordReader(ctx, capture.Event{Kind: "import.source", Direction: capture.DirectionInternal, Data: data},
		io.NewSectionReader(file, 0, size), size, "application/octet-stream", format+"_source")
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() != size || origin.Blob.SHA256 != result.SHA {
		return errors.New("source changed during import")
	}
	saved, err := os.OpenInRoot(r.Root(), filepath.FromSlash(origin.Blob.Path))
	if err != nil {
		return err
	}
	defer func() { _ = saved.Close() }()
	copied, err := scan(ctx, saved, format, func(o observation) error {
		event, body, representation := splitPacket(o)
		event.ParentSequence = &origin.Sequence
		if event.Error != nil {
			result.HeaderErrors++
		}
		if o.time.Before(*now) {
			result.ClockAdjustments++
			event.Annotations = append(event.Annotations, "Source time precedes the previous event. Timeline held at the previous time.")
			if result.ClockAdjustments == 1 {
				if err := r.AddLimitation("Source clock moved backwards. See source_time on imported records."); err != nil {
					return err
				}
			}
		} else {
			*now = o.time
		}
		o.data["source_time"] = o.time.UTC().Format(time.RFC3339Nano)
		data, err := json.Marshal(o.data)
		if err != nil {
			return err
		}
		event.Data = data
		_, err = r.Record(ctx, capture.Record{Event: event, Raw: body, MediaType: "application/octet-stream", Representation: representation})
		if err == nil {
			result.Packets++
		}
		return err
	})
	if err != nil {
		return err
	}
	if copied != meta {
		return errors.New("preserved source metadata changed")
	}
	return nil
}

func splitPacket(o observation) (capture.Event, []byte, string) {
	e := capture.Event{Kind: "packet.raw", Direction: o.direction, Channel: o.channel, Stage: o.stage, Packet: o.declared}
	buf := bytes.NewReader(o.bytes)
	var h packet.Header
	if err := h.Read(buf); err != nil {
		e.Kind = "packet.decode_error"
		e.Severity = capture.SeverityError
		e.Error = &capture.ErrorInfo{Operation: "import.header", Message: "Missing or unreadable packet header"}
		return e, o.bytes, "unparsed_packet"
	}
	o.data["header_hex"] = hex.EncodeToString(o.bytes[:len(o.bytes)-buf.Len()])
	if e.Packet == nil {
		e.Packet = &capture.PacketInfo{ID: h.PacketID, SenderSubClient: h.SenderSubClient, TargetSubClient: h.TargetSubClient}
	} else if e.Packet.ID != h.PacketID || (o.data["observation"] != nil && (e.Packet.SenderSubClient != h.SenderSubClient || e.Packet.TargetSubClient != h.TargetSubClient)) {
		e.Kind = "packet.decode_error"
		e.Severity = capture.SeverityError
		e.Error = &capture.ErrorInfo{Operation: "import.header", Message: "Packet header disagrees with source metadata"}
		return e, o.bytes, "unparsed_packet"
	}
	e.Packet.SenderSubClient = h.SenderSubClient
	e.Packet.TargetSubClient = h.TargetSubClient
	return e, o.bytes[len(o.bytes)-buf.Len():], "packet_payload"
}

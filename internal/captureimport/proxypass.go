package captureimport

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func readProxyPass(input io.Reader, meta *source, visit visitor) error {
	lines := bufio.NewScanner(input)
	lines.Buffer(make([]byte, 65536), maxRecord+2)
	if !lines.Scan() {
		return errors.New("missing or oversized ProxyPass header")
	}
	var header struct {
		Format   int       `json:"proxypass"`
		Start    time.Time `json:"start"`
		Protocol int       `json:"protocolVersion"`
		Game     string    `json:"minecraftVersion"`
	}
	if len(lines.Bytes()) > maxRecord || !utf8.Valid(lines.Bytes()) || json.Unmarshal(lines.Bytes(), &header) != nil || header.Format != 1 || !validTime(header.Start) || len(header.Game) > 128 {
		return errors.New("expected a ProxyPass v1 header with a valid start time and game version up to 128 bytes")
	}
	meta.start = header.Start.UTC()
	meta.version = header.Format
	meta.protocol = header.Protocol
	meta.game = header.Game
	for line := 2; lines.Scan(); line++ {
		raw := lines.Bytes()
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		o, err := proxyObservation(raw, line)
		if err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
		if err := visit(o); err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read ProxyPass line (16 MiB maximum): %w", err)
	}
	return nil
}

func proxyObservation(line []byte, number int) (observation, error) {
	var row struct {
		Time        time.Time       `json:"time"`
		ID          *uint32         `json:"id"`
		Name        *string         `json:"name"`
		Direction   string          `json:"direction"`
		Bytes       *string         `json:"bytes"`
		Blocked     bool            `json:"blocked"`
		Packet      json.RawMessage `json:"packet"`
		Observation json.RawMessage `json:"observation"`
	}
	var o observation
	if len(line) > maxRecord || !utf8.Valid(line) || json.Unmarshal(line, &row) != nil || row.ID == nil || row.Name == nil || !validTime(row.Time) {
		return o, errors.New("invalid ProxyPass packet or line exceeds 16 MiB")
	}
	switch strings.ToLower(row.Direction) {
	case "client_bound":
		o.direction = capture.DirectionServerToClient
	case "server_bound":
		o.direction = capture.DirectionClientToServer
	default:
		return o, errors.New("unknown ProxyPass direction")
	}
	o.channel = "proxypass"
	o.time = row.Time.UTC()
	o.declared = &capture.PacketInfo{ID: *row.ID, Name: *row.Name}
	o.data = map[string]any{"line": number, "blocked": row.Blocked}
	if len(row.Packet) > 0 {
		o.data["packet"] = row.Packet
	}
	if len(row.Observation) > 0 && !bytes.Equal(row.Observation, []byte("null")) {
		var obs struct {
			Stage       string `json:"stage"`
			Sender      *byte  `json:"sender"`
			Target      *byte  `json:"target"`
			Correlation *int64 `json:"correlation"`
		}
		if json.Unmarshal(row.Observation, &obs) != nil || obs.Sender == nil || obs.Target == nil || obs.Correlation == nil || (obs.Stage != "RECEIVED" && obs.Stage != "ENCODED") {
			return o, errors.New("invalid ProxyPass observation")
		}
		o.stage = obs.Stage
		o.channel += "." + strings.ToLower(o.stage)
		o.declared.SenderSubClient = *obs.Sender
		o.declared.TargetSubClient = *obs.Target
		o.data["observation"] = row.Observation
	}
	if row.Bytes != nil {
		decoded, err := base64.StdEncoding.Strict().DecodeString(*row.Bytes)
		if err != nil {
			return o, errors.New("invalid base64 packet bytes")
		}
		o.bytes = decoded
	}
	return o, nil
}

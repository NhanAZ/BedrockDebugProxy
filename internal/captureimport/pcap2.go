package captureimport

import (
	"bufio"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/klauspost/compress/s2"
)

// The ZIP prefix is opaque. Never interpret archive names or keys.
func readPCAP2(input io.Reader, meta *source, visit visitor) error {
	var header [16]byte
	if _, err := io.ReadFull(input, header[:]); err != nil {
		return fmt.Errorf("BTCP header: %w", err)
	}
	le := binary.LittleEndian
	if string(header[:4]) != "BTCP" {
		return errors.New("missing BTCP signature")
	}
	version := le.Uint32(header[4:])
	if version != 4 && version != 5 {
		return fmt.Errorf("unsupported BTCP version %d", version)
	}
	meta.version = int(version)
	n := le.Uint64(header[8:])
	if n > maxSource {
		return errors.New("cache exceeds 16 GiB")
	}
	meta.cacheSize = int64(n)
	if _, err := io.CopyN(io.Discard, input, meta.cacheSize); err != nil {
		return fmt.Errorf("cache: %w", err)
	}
	stream := bufio.NewReader(input)
	var packets io.Reader = stream
	if version == 4 {
		reader := flate.NewReader(stream)
		defer func() { _ = reader.Close() }()
		packets = reader
	}
	for index := 1; ; index++ {
		var prefix [17]byte
		if _, err := io.ReadFull(packets, prefix[:]); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("record %d header: %w", index, err)
		}
		length := le.Uint32(prefix[4:])
		if le.Uint32(prefix[:]) != 0xaaaaaaaa || prefix[8] > 1 {
			return fmt.Errorf("record %d has invalid framing or direction", index)
		}
		if length > maxRecord {
			return fmt.Errorf("record %d exceeds 16 MiB", index)
		}
		millis := le.Uint64(prefix[9:])
		if millis > uint64(1<<63-1)/1000000 {
			return fmt.Errorf("record %d timestamp outside nanosecond range", index)
		}
		block := make([]byte, length)
		if _, err := io.ReadFull(packets, block); err != nil {
			return fmt.Errorf("record %d payload: %w", index, err)
		}
		var end [4]byte
		if _, err := io.ReadFull(packets, end[:]); err != nil || le.Uint32(end[:]) != 0xbbbbbbbb {
			return fmt.Errorf("record %d has invalid trailer", index)
		}
		if version == 5 {
			size, err := s2.DecodedLen(block)
			if err != nil || size > maxRecord {
				return fmt.Errorf("record %d invalid S2 size or exceeds 16 MiB", index)
			}
			block, err = s2.Decode(nil, block)
			if err != nil {
				return fmt.Errorf("record %d S2: %w", index, err)
			}
			if block == nil {
				block = []byte{}
			}
		}
		direction := capture.DirectionServerToClient
		if prefix[8] == 1 {
			direction = capture.DirectionClientToServer
		}
		if err := visit(observation{
			time: time.UnixMilli(int64(millis)).UTC(), direction: direction, channel: "pcap2", bytes: block,
			data: map[string]any{"record": index, "stored_bytes": length},
		}); err != nil {
			return fmt.Errorf("record %d: %w", index, err)
		}
	}
	if version == 4 {
		if _, err := stream.ReadByte(); !errors.Is(err, io.EOF) {
			return errors.New("unexpected data after DEFLATE stream")
		}
	}
	return nil
}

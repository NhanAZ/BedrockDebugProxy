package analysis

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

// WritePcapngHeader declares one Wireshark Upper PDU interface with
// nanosecond timestamps. See docs/research/bedrock-tooling-2026-12.md.
func WritePcapngHeader(w io.Writer) error {
	return binary.Write(w, binary.LittleEndian, []uint32{
		0x0a0d0d0a, 28, 0x1a2b3c4d, 1, math.MaxUint32, math.MaxUint32, 28,
		// IDB, link type 252, snap length, if_tsresol (one byte), terminator.
		1, 32, 252, 262144, 1<<16 | 9, 9, 0, 32,
	})
}

// WritePcapngFrame carries a slice of an observation. The generic data
// dissector preserves the body without claiming to know a wire header.
func WritePcapngFrame(w io.Writer, e capture.Event, offset int64, chunk []byte) error {
	// Upper PDU tags use network byte order even inside a little-endian file.
	header := []byte{0, 12, 0, 4, 'd', 'a', 't', 'a', 0, 0, 0, 0}
	if e.Blob == nil || e.UnixNano < 0 || len(chunk) > 262144-len(header) || offset < 0 || offset > e.Blob.Size || int64(len(chunk)) > e.Blob.Size-offset {
		return errors.New("invalid Upper PDU size, offset or timestamp")
	}
	comment, err := json.Marshal(struct {
		CaptureID  string              `json:"capture_id"`
		Sequence   uint64              `json:"sequence"`
		Elapsed    int64               `json:"elapsed_nano,string"`
		Hop        int                 `json:"hop"`
		Connection string              `json:"connection_id"`
		Channel    string              `json:"channel"`
		Direction  capture.Direction   `json:"direction"`
		Kind       string              `json:"kind"`
		Stage      string              `json:"stage"`
		Packet     *capture.PacketInfo `json:"packet,omitempty"`
		SHA256     string              `json:"sha256"`
		Size       int64               `json:"size"`
		Offset     int64               `json:"offset"`
	}{e.CaptureID, e.Sequence, e.ElapsedNano, e.Hop, e.ConnectionID, e.Channel, e.Direction, e.Kind, e.Stage, e.Packet, e.Blob.SHA256, e.Blob.Size, offset})
	if err != nil {
		return err
	}
	commentSize := len(comment)
	if commentSize > math.MaxUint16 {
		return errors.New("packet provenance exceeds the PCAPNG comment limit")
	}
	le := binary.LittleEndian
	// Enhanced Packet Block, packet data, opt_comment and opt_endofopt.
	block := make([]byte, 28, 28+len(header)+len(chunk)+len(comment)+18)
	le.PutUint32(block, 6)
	stamp := uint64(e.UnixNano)
	le.PutUint32(block[12:], uint32(stamp>>32))
	le.PutUint32(block[16:], uint32(stamp&math.MaxUint32))
	// #nosec G115 -- the combined length was checked against the 262144 byte snap length.
	size := uint32(len(header) + len(chunk))
	le.PutUint32(block[20:], size)
	le.PutUint32(block[24:], size)
	block = append(block, header...)
	block = append(block, chunk...)
	block = append(block, make([]byte, (-len(block))&3)...)
	block = le.AppendUint16(block, 1)
	block = le.AppendUint16(block, uint16(commentSize))
	block = append(block, comment...)
	block = append(block, make([]byte, (-len(block))&3)...)
	block = le.AppendUint32(block, 0)
	// #nosec G115 -- at most 262144 payload bytes, 65535 comment bytes and 46 framing bytes.
	length := uint32(len(block) + 4)
	le.PutUint32(block[4:], length)
	block = le.AppendUint32(block, length)
	_, err = w.Write(block)
	return err
}

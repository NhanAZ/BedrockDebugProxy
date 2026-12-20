package bedrock

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

type wireFrame struct {
	Datagram     uint32 `json:"datagram_sequence"`
	Mode         uint32 `json:"reliability"`
	Split        bool   `json:"split"`
	OrderIndex   uint32 `json:"order_index,omitempty"`
	OrderChannel uint32 `json:"order_channel,omitempty"`
	MessageIndex uint32 `json:"message_index,omitempty"`
	SplitID      uint32 `json:"split_id,omitempty"`
	Count        uint32 `json:"count,omitempty"`
	Index        uint32 `json:"index"`
	Offset       int    `json:"offset"`
	Bytes        int    `json:"bytes"`
}

type framePart struct {
	wireFrame
	Sequence uint64 `json:"sequence"`
}

type splitKey struct {
	session, connection, channel, stage string
	direction                           capture.Direction
	hop                                 int
	src, dst                            capture.Endpoint
	order, stream, id                   uint32
}

type frameMessage struct {
	Parts  []framePart `json:"parts"`
	Issue  string      `json:"issue,omitempty"`
	single []byte
	pieces map[uint32][]byte
}

type frameIssue struct {
	Sequence uint64 `json:"sequence"`
	Reason   string `json:"reason"`
}

// FrameReport keeps message order separate from split index order. Retain
// completed groups until the selection ends to detect conflicting duplicates.
type FrameReport struct {
	seen, data, budget, frames int
	groups                     map[splitKey]*frameMessage
	messages                   []*frameMessage
	issues                     []frameIssue
}

func (r *FrameReport) reject(sequence uint64, reason string) {
	r.issues = append(r.issues, frameIssue{sequence, reason})
}

func (r *FrameReport) Add(e capture.Event, cursor *capture.Cursor) error {
	r.seen++
	if r.seen > 65536 {
		return errors.New("frame selection exceeds 65536 datagrams")
	}
	if e.Blob == nil || e.Blob.Representation != DatagramLayer || e.Blob.Size > 65535 {
		r.reject(e.Sequence, "missing UDP payload or size above 65535")
		return nil
	}
	if problem := socketIssue(e); problem != "" {
		r.reject(e.Sequence, problem)
		return nil
	}
	raw, err := cursor.Blob(*e.Blob, 65535)
	if err != nil {
		return fmt.Errorf("read datagram %d: %w", e.Sequence, err)
	}
	return r.observe(e, raw)
}

func socketIssue(e capture.Event) string {
	var meta struct {
		Bytes              *int `json:"bytes"`
		PossibleTruncation bool `json:"possible_truncation"`
	}
	if err := json.Unmarshal(e.Data, &meta); err != nil {
		return "invalid datagram metadata: " + err.Error()
	}
	if e.Error != nil || meta.Bytes == nil || int64(*meta.Bytes) != e.Blob.Size || meta.PossibleTruncation {
		return "failed, incomplete or unconfirmed socket observation"
	}
	return ""
}

func (r *FrameReport) observe(e capture.Event, raw []byte) error {
	if len(raw) == 0 || raw[0]&0xe0 == 0xe0 {
		r.reject(e.Sequence, "empty datagram or conflicting acknowledgement flags")
		return nil
	}
	if raw[0]&0xe0 != 0x80 {
		return nil
	}
	r.data++
	r.budget += len(raw)
	if r.budget > 64<<20 {
		return errors.New("frame selection exceeds 64 MiB of data datagrams")
	}
	var fields WireFields
	var frames []wireFrame
	fields.walkUDP(raw, func(f wireFrame) { frames = append(frames, f) })
	switch {
	case fields.Issue != "":
		r.reject(e.Sequence, fields.Issue)
	case fields.Limited:
		r.reject(e.Sequence, "datagram exceeds 256 wire spans")
	case len(frames) == 0:
		r.reject(e.Sequence, "data datagram without frames")
	default:
		for _, f := range frames {
			r.frames++
			if r.frames > 131072 {
				return errors.New("frame selection exceeds 131072 frames")
			}
			if err := r.addFrame(e, f, raw[f.Offset:f.Offset+f.Bytes]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *FrameReport) addFrame(e capture.Event, f wireFrame, body []byte) error {
	if !f.Split {
		r.messages = append(r.messages, &frameMessage{Parts: []framePart{{f, e.Sequence}}, single: body})
		return nil
	}
	var msg *frameMessage
	var key splitKey
	var problem string
	switch {
	case f.Mode != 3:
		problem = "split reliability is not reliable ordered"
	case e.ConnectionID == "" || e.SessionID == "" || e.Source == nil || e.Destination == nil || e.Source.Address == "" || e.Destination.Address == "" || (e.Direction != capture.DirectionServerToClient && e.Direction != capture.DirectionClientToServer):
		problem = "split lacks connection identity, endpoints or direction"
	default:
		if len(e.SessionID)+len(e.ConnectionID)+len(e.Channel)+len(e.Stage)+len(e.Source.Address)+len(e.Source.Network)+len(e.Destination.Address)+len(e.Destination.Network) > 1024 {
			return errors.New("frame identity exceeds 1024 bytes")
		}
		key = splitKey{e.SessionID, e.ConnectionID, e.Channel, e.Stage, e.Direction, e.Hop, *e.Source, *e.Destination, f.OrderIndex, f.OrderChannel, f.SplitID}
		if r.groups == nil {
			r.groups = make(map[splitKey]*frameMessage)
		}
		msg = r.groups[key]
	}
	if msg == nil {
		msg = &frameMessage{Issue: problem}
		r.messages = append(r.messages, msg)
		if problem == "" {
			r.groups[key] = msg
		}
	}
	msg.Parts = append(msg.Parts, framePart{f, e.Sequence})
	if msg.Issue != "" {
		return nil
	}
	switch {
	case f.Count > 512:
		msg.Issue = "split count exceeds 512"
	case f.Count != msg.Parts[0].Count:
		msg.Issue = "conflicting split counts"
	case msg.pieces[f.Index] != nil && !bytes.Equal(msg.pieces[f.Index], body):
		msg.Issue = "conflicting fragment bytes"
	default:
		if msg.pieces == nil {
			msg.pieces = make(map[uint32][]byte)
		}
		msg.pieces[f.Index] = body
	}
	return nil
}

func (r *FrameReport) IssueCount() int { return len(r.issues) }

func (r *FrameReport) Write(w io.Writer, captureID string) error {
	if r.issues == nil {
		r.issues = []frameIssue{}
	}
	for _, m := range r.messages {
		first := m.Parts[0]
		if first.Split && m.Issue == "" && len(m.pieces) != int(first.Count) {
			m.Issue = fmt.Sprintf("incomplete split, observed %d of %d indices", len(m.pieces), first.Count)
		}
		if m.Issue != "" {
			r.reject(first.Sequence, m.Issue)
		}
	}
	enc := json.NewEncoder(w)
	if err := enc.Encode(map[string]any{"kind": "frames.summary", "capture_id": captureID, "datagrams": r.seen, "data_datagrams": r.data, "frames": r.frames, "messages": len(r.messages), "issues": r.issues}); err != nil {
		return err
	}
	for _, m := range r.messages {
		row := struct {
			Kind string `json:"kind"`
			*frameMessage
			SHA256  string `json:"sha256,omitempty"`
			Payload []byte `json:"payload_base64,omitempty"`
		}{Kind: "frames.message", frameMessage: m}
		if m.Issue == "" {
			row.Payload = m.single
			for i := uint32(0); int(i) < len(m.pieces); i++ {
				row.Payload = append(row.Payload, m.pieces[i]...)
			}
			row.SHA256 = fmt.Sprintf("%x", sha256.Sum256(row.Payload))
		}
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return nil
}

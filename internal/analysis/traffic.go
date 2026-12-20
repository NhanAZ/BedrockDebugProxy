package analysis

import (
	"errors"
	"math"
	"math/bits"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

type Traffic struct {
	interval time.Duration
	groups   map[trafficKey]*TrafficGroup
	report   TrafficReport
}

type TrafficReport struct {
	CaptureID string          `json:"capture_id"`
	Interval  int64           `json:"interval_nano,string"`
	Events    uint64          `json:"events"`
	Groups    []*TrafficGroup `json:"groups"`
}

type trafficKey struct {
	bucket                    int64
	connection, channel, kind string
	hop                       int
	direction                 capture.Direction
	hasPacket                 bool
	id                        uint32
	name, status              string
}

type TrafficGroup struct {
	Start       int64             `json:"bucket_start_nano,string"`
	Connection  string            `json:"connection_id"`
	Channel     string            `json:"channel"`
	Hop         int               `json:"hop"`
	Direction   capture.Direction `json:"direction"`
	Kind        string            `json:"kind"`
	ID          *uint32           `json:"packet_id,omitempty"`
	Name        string            `json:"packet_name,omitempty"`
	Status      string            `json:"decode_status,omitempty"`
	First       uint64            `json:"first_sequence"`
	Last        uint64            `json:"last_sequence"`
	Events      uint64            `json:"events"`
	Errors      uint64            `json:"errors"`
	UnreadBytes int64             `json:"unread_bytes"`
	ByteDistribution
}

// ByteDistribution counts references to observed bytes. Missing blobs
// contribute no measurement and an empty blob has length zero.
type ByteDistribution struct {
	Blobs   uint64         `json:"blob_references"`
	Bytes   int64          `json:"bytes"`
	Min     *int64         `json:"min_bytes,omitempty"`
	Max     *int64         `json:"max_bytes,omitempty"`
	Lengths map[int]uint64 `json:"length_histogram,omitempty"`
}

func NewTraffic(interval time.Duration) *Traffic {
	return &Traffic{interval: interval, groups: make(map[trafficKey]*TrafficGroup), report: TrafficReport{Interval: int64(interval), Groups: []*TrafficGroup{}}}
}

// Add counts observations, including repeated references to the same bytes.
// Groups stay in first-observed order even when timestamps coincide.
func (t *Traffic) Add(e capture.Event) error {
	key := trafficKey{connection: e.ConnectionID, channel: e.Channel, kind: e.Kind, hop: e.Hop, direction: e.Direction}
	if t.interval > 0 {
		if e.ElapsedNano < 0 {
			return errors.New("negative elapsed time cannot be bucketed")
		}
		key.bucket = int64(time.Duration(e.ElapsedNano).Truncate(t.interval))
	}
	if p := e.Packet; p != nil {
		key.hasPacket, key.id, key.name, key.status = true, p.ID, p.Name, p.DecodeStatus
	}
	g := t.groups[key]
	if g == nil {
		if len(t.groups) >= 65536 {
			return errors.New("stats exceeds 65536 groups, narrow the selection or increase --interval")
		}
		g = &TrafficGroup{Start: key.bucket, Connection: key.connection, Channel: key.channel, Hop: key.hop, Direction: key.direction, Kind: key.kind, Name: key.name, Status: key.status, First: e.Sequence}
		if key.hasPacket {
			id := key.id
			g.ID = &id
		}
		t.groups[key] = g
		t.report.Groups = append(t.report.Groups, g)
	}
	t.report.Events++
	g.Events++
	g.Last = e.Sequence
	if e.Error != nil || e.Severity == capture.SeverityError {
		g.Errors++
	}
	if e.Packet != nil {
		n := int64(e.Packet.UnreadBytes)
		if n < 0 || n > math.MaxInt64-g.UnreadBytes {
			return errors.New("invalid unread byte count or overflow")
		}
		g.UnreadBytes += n
	}
	if e.Blob == nil {
		return nil
	}
	return g.AddSize(e.Blob.Size)
}

func (g *ByteDistribution) AddSize(size int64) error {
	if size < 0 || size > math.MaxInt64-g.Bytes {
		return errors.New("invalid blob size or byte count overflow")
	}
	if g.Blobs == 0 {
		g.Min, g.Max = new(size), new(size)
		g.Lengths = make(map[int]uint64)
	}
	g.Blobs++
	g.Bytes += size
	*g.Min = min(*g.Min, size)
	*g.Max = max(*g.Max, size)
	// Bin zero is empty. Bin n contains [2^(n-1), 2^n) bytes.
	g.Lengths[bits.Len64(uint64(size))]++
	return nil
}

func (t *Traffic) Report(captureID string) TrafficReport {
	r := t.report
	r.CaptureID = captureID
	return r
}

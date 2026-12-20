package viewer

import (
	"fmt"
	"net/http"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/analysis"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

const maxTrafficBuckets = 48

type trafficSnapshot struct {
	Matched      int              `json:"matched"`
	Observations int              `json:"observations"`
	Interval     int64            `json:"interval_nano,string"`
	Series       []*trafficSeries `json:"series"`
}

type trafficFlow struct {
	Kind       string            `json:"kind"`
	Channel    string            `json:"channel"`
	Direction  capture.Direction `json:"direction"`
	Hop        int               `json:"hop"`
	Connection string            `json:"connection_id"`
}

type trafficSeries struct {
	trafficFlow
	analysis.ByteDistribution
	Events  int              `json:"events"`
	Buckets []trafficBucket  `json:"buckets"`
	Packets []*trafficPacket `json:"packets,omitempty"`
}

type trafficPacket struct {
	ID     uint32 `json:"id"`
	Name   string `json:"name,omitempty"`
	Status string `json:"decode_status,omitempty"`
	trafficBucket
}

type trafficBucket struct {
	Events int    `json:"events"`
	Bytes  int64  `json:"bytes"`
	First  uint64 `json:"first_sequence,omitempty"`
	Last   uint64 `json:"last_sequence,omitempty"`
	Offset int    `json:"offset"`
}

func (b *trafficBucket) add(row *eventIndex, offset int) {
	if b.Events == 0 {
		b.First = row.Sequence
		b.Offset = offset
	}
	b.Events++
	b.Last = row.Sequence
	if row.Blob != nil {
		b.Bytes += row.Blob.Size
	}
}

// Compute a point-in-time snapshot on demand. No payloads are read and
// event pagination does not constrain the selection.
func (v *Viewer) serveTraffic(w http.ResponseWriter, r *http.Request) {
	filter, err := parseEventFilter(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err)
		return
	}
	if err := v.Refresh(); err != nil {
		writeAPIError(w, http.StatusInternalServerError, err)
		return
	}
	v.mu.RLock()
	rows := v.rows
	v.mu.RUnlock()
	// Indexed rows are immutable. Later appends are outside this slice.
	var elapsed int64
	for i := range rows {
		if i%4096 == 0 && r.Context().Err() != nil {
			return
		}
		elapsed = max(elapsed, rows[i].ElapsedNano)
	}
	width := int64(time.Millisecond)
	for elapsed/width >= maxTrafficBuckets {
		width *= 2
	}
	result := trafficSnapshot{Interval: width, Series: []*trafficSeries{}}
	flows := make(map[trafficFlow]*trafficSeries)
	type packetKey struct {
		series       *trafficSeries
		id           uint32
		name, status string
	}
	packets := make(map[packetKey]*trafficPacket)
	for i := range rows {
		if i%4096 == 0 && r.Context().Err() != nil {
			return
		}
		row := &rows[i]
		if !filter.matches(row) {
			continue
		}
		result.Matched++
		switch row.Kind {
		case "packet.raw", "transport.payload", "transport.datagram", "packet.decoded", "packet.decode_error", "packet.unknown":
		default:
			continue
		}
		if row.ElapsedNano < 0 {
			writeAPIError(w, http.StatusUnprocessableEntity, fmt.Errorf("negative elapsed time at sequence %d", row.Sequence))
			return
		}
		key := trafficFlow{Kind: row.Kind, Channel: row.Channel, Direction: row.Direction, Hop: row.Hop, Connection: row.connection}
		series := flows[key]
		if series == nil {
			if len(flows) >= 1024 {
				writeAPIError(w, http.StatusUnprocessableEntity, fmt.Errorf("more than 1024 traffic groups, narrow the event filters"))
				return
			}
			series = &trafficSeries{trafficFlow: key, Buckets: make([]trafficBucket, 1+elapsed/width)}
			flows[key] = series
			result.Series = append(result.Series, series)
		}
		result.Observations++
		series.Events++
		if row.Blob != nil {
			if err := series.AddSize(row.Blob.Size); err != nil {
				writeAPIError(w, http.StatusUnprocessableEntity, err)
				return
			}
		}
		// The offset indexes the entire filtered stream, including lifecycle
		// records. It stays valid when a live session appends new rows.
		series.Buckets[row.ElapsedNano/width].add(row, result.Matched-1)
		if p := row.Packet; p != nil {
			key := packetKey{series, p.ID, p.Name, p.DecodeStatus}
			packet := packets[key]
			if packet == nil {
				if len(packets) >= 65536 {
					writeAPIError(w, http.StatusUnprocessableEntity, fmt.Errorf("more than 65536 packet groups, narrow the event filters"))
					return
				}
				packet = &trafficPacket{ID: p.ID, Name: p.Name, Status: p.DecodeStatus}
				packets[key] = packet
				series.Packets = append(series.Packets, packet)
			}
			packet.add(row, result.Matched-1)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

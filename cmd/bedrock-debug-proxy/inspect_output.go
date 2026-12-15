package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/NhanAZ/BedrockDebugProxy/internal/analysis"
	"github.com/NhanAZ/BedrockDebugProxy/internal/bedrock"
	"github.com/NhanAZ/BedrockDebugProxy/internal/capture"
	"github.com/NhanAZ/BedrockDebugProxy/internal/terminal"
)

type inspectionOutput struct {
	console  terminal.Console
	manifest capture.Manifest
	format   string
	w        io.Writer
	cursor   *capture.Cursor
	buffer   []byte
	csv      *csv.Writer
	json     *json.Encoder
	stats    *analysis.Traffic
	maps     *bedrock.MapTextures
	world    *bedrock.World
	frames   *bedrock.FrameReport
}

func (o *inspectionOutput) start(interval time.Duration) error {
	switch o.format {
	case "text":
		o.console = terminal.New(o.w)
	case "csv":
		o.csv = csv.NewWriter(o.w)
		return o.csv.Write([]string{"capture_id", "sequence", "time", "elapsed_nano", "connection_id", "hop", "channel", "direction", "kind", "stage", "severity", "packet_id", "packet_name", "decode_status", "unread_bytes", "blob_bytes", "sha256", "parent_sequence"})
	case "frames":
		o.frames = new(bedrock.FrameReport)
	case "stats":
		o.stats = analysis.NewTraffic(interval)
	case "pcapng":
		return analysis.WritePcapngHeader(o.w)
	case "summary", "jsonl", "fields":
		o.json = json.NewEncoder(o.w)
	}
	return nil
}

type inspectionRow struct {
	packetRow
	CaptureID string           `json:"capture_id"`
	Severity  capture.Severity `json:"severity,omitempty"`
	Parent    *uint64          `json:"parent_sequence,omitempty"`
	SHA256    string           `json:"sha256,omitempty"`
}

func (o *inspectionOutput) event(e capture.Event) error {
	switch o.format {
	case "fields":
		var raw []byte
		if e.Blob != nil && e.Blob.Size <= bedrock.MaxTraceBytes {
			var err error
			raw, err = o.cursor.Blob(*e.Blob, bedrock.MaxTraceBytes)
			if err != nil {
				return err
			}
		}
		return o.json.Encode(bedrock.TraceFields(o.manifest, e, raw))
	case "jsonl":
		return o.json.Encode(e)
	case "stats":
		return o.stats.Add(e)
	case "frames":
		return o.frames.Add(e, o.cursor)
	case "world", "mcworld":
		return o.world.Add(e, o.cursor)
	case "maps":
		return o.maps.Add(e, o.cursor)
	case "raw", "pcapng":
		if e.Blob == nil {
			return errors.New("selected event has no blob")
		}
		return o.cursor.VisitBlob(*e.Blob, o.buffer[:128<<10], func(offset int64, chunk []byte) error {
			if o.format == "raw" {
				_, err := o.w.Write(chunk)
				return err
			}
			return analysis.WritePcapngFrame(o.w, e, offset, chunk)
		})
	}
	row := inspectionRow{packetRow: packetSummary(e), CaptureID: e.CaptureID, Severity: e.Severity, Parent: e.ParentSequence}
	if e.Blob != nil {
		row.SHA256 = e.Blob.SHA256
	}
	if o.format == "summary" {
		return o.json.Encode(row)
	}
	var id, name, status, unread, size, parent string
	if p := e.Packet; p != nil {
		id = strconv.FormatUint(uint64(p.ID), 10)
		name, status, unread = p.Name, p.DecodeStatus, strconv.Itoa(p.UnreadBytes)
	}
	if row.Size != nil {
		size = strconv.FormatInt(*row.Size, 10)
	}
	if row.Parent != nil {
		parent = strconv.FormatUint(*row.Parent, 10)
	}
	if o.format == "text" {
		if o.console.Interactive() {
			title := o.console.Highlight("#" + strconv.FormatUint(e.Sequence, 10))
			header := []string{title, time.Duration(e.ElapsedNano).String(), terminal.SingleLine(string(e.Direction)), terminal.SingleLine(e.Kind)}
			if name != "" {
				header = append(header, terminal.SingleLine(name))
			}
			fields := []string{"hop=" + strconv.Itoa(e.Hop)}
			for _, entry := range [][2]string{{"connection", e.ConnectionID}, {"channel", e.Channel}, {"stage", e.Stage}, {"id", id}, {"status", status}, {"bytes", size}} {
				if entry[1] != "" {
					fields = append(fields, entry[0]+"="+terminal.SingleLine(entry[1]))
				}
			}
			_, err := fmt.Fprintf(o.w, "%s\n    %s\n", strings.Join(header, "  |  "), strings.Join(fields, "  "))
			return err
		}
		_, err := fmt.Fprintf(o.w, "#%d %s hop=%d %q %q %q %q stage=%q id=%s name=%q status=%q bytes=%s\n", e.Sequence, time.Duration(e.ElapsedNano), e.Hop, e.ConnectionID, e.Channel, e.Direction, e.Kind, e.Stage, id, name, status, size)
		return err
	}
	fields := []string{e.CaptureID, strconv.FormatUint(e.Sequence, 10), e.Time, strconv.FormatInt(e.ElapsedNano, 10), e.ConnectionID, strconv.Itoa(e.Hop), e.Channel, string(e.Direction), e.Kind, e.Stage, string(e.Severity), id, name, status, unread, size, row.SHA256, parent}
	for i, value := range fields {
		// Quoting a CSV cell alone does not prevent formula execution.
		if trimmed := strings.TrimSpace(value); trimmed != "" && strings.ContainsAny(trimmed[:1], "=+-@") || strings.ContainsAny(value, "\r\n\t") {
			fields[i] = "'" + value
		}
	}
	return o.csv.Write(fields)
}

func (o *inspectionOutput) finish(captureID string, stderr io.Writer) error {
	switch o.format {
	case "csv":
		o.csv.Flush()
		return o.csv.Error()
	case "stats":
		return writeJSON(o.w, o.stats.Report(captureID))
	case "frames":
		return o.frames.Write(o.w, captureID)
	case "mcworld":
		return o.world.WriteMCWorld(o.w, stderr)
	case "world":
		return o.world.Write(o.w)
	case "maps":
		if err := o.maps.EncodeImages(); err != nil {
			return err
		}
		return writeJSON(o.w, o.maps)
	}
	return nil
}

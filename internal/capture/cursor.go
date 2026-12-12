package capture

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// Cursor reads a single append-only capture without holding its events file
// open between requests. The owner serializes scans and closes the root.
type Cursor struct {
	root                *os.Root
	id                  string
	position, highWater int64
	sequence            uint64
}

func OpenCursor(directory string) (*Cursor, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	c := &Cursor{root: root}
	m, err := c.Manifest()
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	c.id = m.CaptureID
	return c, nil
}

func (c *Cursor) Close() error { return c.root.Close() }

// VisitBlob streams a canonical blob through a reusable buffer and checks its
// digest. The visitor receives one empty slice for an empty blob. Discard
// any derived output if the read, callback or final integrity check fails.
func (c *Cursor) VisitBlob(ref BlobRef, buffer []byte, visit func(offset int64, chunk []byte) error) error {
	path, err := validateBlobRef(ref)
	if err != nil {
		return err
	}
	if len(buffer) == 0 {
		return errors.New("empty blob read buffer")
	}
	file, err := c.root.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != ref.Size {
		return errors.New("invalid blob file or size")
	}
	digest := sha256.New()
	for offset := int64(0); ; {
		chunk := buffer[:min(int64(len(buffer)), ref.Size-offset)]
		if _, err := io.ReadFull(file, chunk); err != nil {
			return err
		}
		_, _ = digest.Write(chunk)
		if err := visit(offset, chunk); err != nil {
			return err
		}
		offset += int64(len(chunk))
		if offset == ref.Size {
			break
		}
	}
	if n, err := file.Read(buffer[:1]); n != 0 || !errors.Is(err, io.EOF) || hex.EncodeToString(digest.Sum(nil)) != ref.SHA256 {
		return errors.New("blob size or SHA-256 mismatch")
	}
	return nil
}

func (c *Cursor) Manifest() (Manifest, error) {
	var m Manifest
	file, err := c.root.Open(manifestName)
	if err != nil {
		return m, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		return m, err
	}
	if len(data) > 1<<20 {
		return m, errors.New("manifest exceeds the 1 MiB query limit")
	}
	if err = json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("decode capture manifest: %w", err)
	}
	if m.Schema != SchemaVersion || m.CaptureID == "" || (c.id != "" && m.CaptureID != c.id) || m.EventsPath != eventsName {
		return m, errors.New("invalid or replaced capture manifest")
	}
	return m, nil
}

// Scan visits complete events after the exclusive sequence through the file
// size at entry. Returning false stops at that event. Polls and consecutive
// pages resume at the previous byte offset. Backward seeks replay the stream.
func (c *Cursor) Scan(ctx context.Context, after uint64, visit func(Event) bool) (Manifest, uint64, error) {
	m, err := c.Manifest()
	if err != nil {
		return m, 0, err
	}
	file, err := c.root.Open(eventsName)
	if err != nil {
		return m, 0, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return m, 0, err
	}
	if info.Size() < c.highWater {
		return m, 0, errors.New("capture event stream shrank")
	}
	c.highWater = info.Size()
	if after < c.sequence {
		c.position, c.sequence = 0, 0
	}
	if c.position < info.Size() {
		reader := io.NewSectionReader(file, c.position, info.Size()-c.position)
		scan := bufio.NewScanner(reader)
		scan.Buffer(make([]byte, 64<<10), 64<<20)
		scan.Split(func(data []byte, eof bool) (int, []byte, error) {
			if n := bytes.IndexByte(data, '\n'); n >= 0 {
				return n + 1, data[:n], nil
			}
			if eof && len(data) > 0 && m.Status != "open" {
				return 0, nil, errors.New("unterminated event in closed capture")
			}
			return 0, nil, nil
		})
		for scan.Scan() {
			if err := ctx.Err(); err != nil {
				return m, 0, err
			}
			var event Event
			if err := json.Unmarshal(scan.Bytes(), &event); err != nil {
				return m, 0, fmt.Errorf("decode event %d: %w", c.sequence+1, err)
			}
			if event.Sequence != c.sequence+1 || event.Schema != SchemaVersion || event.CaptureID != c.id {
				return m, 0, fmt.Errorf("invalid capture identity, schema or sequence at event %d", c.sequence+1)
			}
			c.position += int64(len(scan.Bytes()) + 1)
			c.sequence = event.Sequence
			if event.Sequence > after && !visit(event) {
				return m, c.sequence, nil
			}
		}
		if err := scan.Err(); err != nil {
			return m, 0, fmt.Errorf("scan events (64 MiB line limit): %w", err)
		}
	}
	if m.Status != "open" && c.sequence != m.Counts.Events {
		return m, 0, errors.New("closed capture event count mismatch")
	}
	return m, c.sequence, nil
}

// Blob reads only a canonical in-root file with the expected size and digest.
func (c *Cursor) Blob(ref BlobRef, limit int64) ([]byte, error) {
	path, err := validateBlobRef(ref)
	if err != nil {
		return nil, err
	}
	if ref.Size > limit {
		return nil, fmt.Errorf("blob exceeds the %d byte query limit", limit)
	}
	file, err := c.root.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, ref.Size+1))
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(data)
	if int64(len(data)) != ref.Size || hex.EncodeToString(digest[:]) != ref.SHA256 {
		return nil, errors.New("blob size or SHA-256 mismatch")
	}
	return data, nil
}

package bedrock

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/go-raknet"
)

func TestDatagramListener(t *testing.T) {
	root := t.TempDir()
	r, err := capture.New(root, capture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	sink := NewDatagramCapture(r, true)
	n := Network{Datagrams: sink, SessionID: "s", ConnectionID: "next", Channel: "downstream", Hop: 5}
	l, err := n.transport().Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	l.PongData([]byte("test"))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	pong, err := raknet.PingContext(ctx, l.Addr().String())
	if err != nil || !bytes.Equal(pong, []byte("test")) {
		t.Fatalf("pong %q %v", pong, err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := sink.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	var directions []capture.Direction
	if err := capture.ScanEvents(root, func(e capture.Event) error {
		if e.Kind != "transport.datagram" {
			return nil
		}
		if e.Source == nil || e.Destination == nil || e.ConnectionID != "" || e.Hop != 0 || e.Channel != "downstream" || e.Blob == nil || e.Blob.Representation != DatagramLayer {
			t.Errorf("invalid listener evidence %+v", e)
		}
		directions = append(directions, e.Direction)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(directions, []capture.Direction{capture.DirectionClientToServer, capture.DirectionServerToClient}) {
		t.Fatalf("directions %v", directions)
	}
}

func TestDatagramMetadata(t *testing.T) {
	for _, test := range []struct {
		raw  []byte
		want string
	}{
		{[]byte{0x84, 1, 2, 3}, `"datagram_sequence":197121`},
		{[]byte{0xc0, 0, 2, 1, 0, 0, 0, 0, 1, 0, 0, 255, 255, 255}, `"ranges":[[0,0],[1,16777215]]`},
		{[]byte{0xa0, 0, 1, 1, 1, 0, 0}, `"class":"nack"`},
		{[]byte{0xa0, 0, 1, 1, 1}, `"parse_error"`},
		{[]byte{0xc0, 0, 1, 0, 2, 0, 0, 1, 0, 0}, `"parse_error"`},
		{[]byte{0xe0}, `"parse_error"`},
		{[]byte{}, `"class":"empty"`},
	} {
		m := map[string]any{}
		describeDatagram(test.raw, m)
		actual, err := json.Marshal(m)
		if err != nil || !bytes.Contains(actual, []byte(test.want)) {
			t.Errorf("metadata %s error %v", actual, err)
		}
	}
}

func TestDatagramPartialWriteAndStop(t *testing.T) {
	root := t.TempDir()
	r, err := capture.New(root, capture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	d := NewDatagramCapture(r, true)
	tap := udpTap{network: observedRakNet{sink: d, channel: "upstream"}}
	raw := []byte{0x84, 1, 2, 3}
	tap.record(true, nil, nil, raw, 1, net.ErrClosed)
	raw[0] = 0
	if err := d.Stop(); err != nil {
		t.Fatal(err)
	}
	tap.record(true, nil, nil, raw, 4, nil)
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	v, err := capture.Verify(root)
	if err != nil || v.Events != 1 || len(v.Issues) != 0 {
		t.Fatal(err, v.Events, v.Issues)
	}
	if err := capture.ScanEvents(root, func(e capture.Event) error {
		if e.Error == nil || e.Blob == nil || e.Blob.Size != 4 || !bytes.Contains(e.Data, []byte(`"bytes":1`)) {
			t.Fatal("missing partial write evidence")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

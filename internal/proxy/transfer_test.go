package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/bedrock"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestTransferFromLoopsPreservesTransferAfterClientClose(t *testing.T) {
	transfer := &transferError{target: "127.0.0.1:19133", localAddr: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 19134}, clientGUID: 42}
	for _, test := range []struct {
		name          string
		first, second error
		want          *transferError
	}{
		{name: "transfer first", first: transfer, second: context.Canceled, want: transfer},
		{name: "client close first", first: fmt.Errorf("read packet: %w", context.Canceled), second: transfer, want: transfer},
		{name: "wrapped transfer second", first: context.Canceled, second: fmt.Errorf("forward: %w", transfer), want: transfer},
		{name: "unrelated failure first", first: errors.New("failed packet write"), second: transfer},
		{name: "client close without transfer", first: context.Canceled, second: net.ErrClosed},
		{name: "no transfer", first: nil, second: nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := transferFromLoops(test.first, test.second); got != test.want {
				t.Fatalf("selected transfer = %v, want %v with the original route and GUID", got, test.want)
			}
		})
	}
}

func TestFinishTransferRewriteErrorAtHopAllowsDecodedPacketWithoutRawRead(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{SyncEachEvent: true})
	if err != nil {
		t.Fatal(err)
	}
	runner := &Runner{config: Config{Recorder: recorder}}
	rewriteErr := errors.New("proxy listener address is not reachable")
	gotErr := runner.finishTransferRewriteErrorAtHop(nil, capture.DirectionServerToClient, "upstream", "upstream-1", 1, rewriteErr, nil)
	var typedErr *transferRewriteError
	if !errors.As(gotErr, &typedErr) || !errors.Is(gotErr, rewriteErr) {
		t.Fatalf("rewrite error = %v, want wrapped rewrite error %v", gotErr, rewriteErr)
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	var found bool
	if err := capture.ScanEvents(root, func(event capture.Event) error {
		if event.Kind != "bridge.transfer_rewrite_error" {
			return nil
		}
		found = true
		if event.Error == nil || event.Error.Operation != "rewrite Transfer" || !strings.Contains(event.Error.Message, rewriteErr.Error()) {
			t.Fatalf("rewrite error event = %#v", event.Error)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("transfer rewrite error event not found")
	}
}

func TestRecordTransferRewriteFailureAllowsTypedTransferWithoutRawRead(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	runner := &Runner{config: Config{Recorder: recorder}}
	err = runner.recordTransferRewriteForForward(nil,
		&packet.Transfer{Address: "next.example", Port: 19132},
		&packet.Transfer{Address: "127.0.0.1", Port: 19132},
		"next.example:19132", "upstream-1", 1)
	if err == nil {
		t.Fatal("recordTransferRewriteForForward() returned nil after recorder close")
	}
}

func TestTransferForProxyAddressPreservesSemantics(t *testing.T) {
	original := &packet.Transfer{Address: "[2001:db8::20]", Port: 19133, ReloadWorld: true}
	rewritten, target, err := transferForProxyAddress(original, "192.168.1.10:19132")
	if err != nil {
		t.Fatalf("transferForProxyAddress() error = %v", err)
	}
	if target != "[2001:db8::20]:19133" {
		t.Fatalf("target = %q", target)
	}
	if rewritten.Address != "192.168.1.10" || rewritten.Port != 19132 || !rewritten.ReloadWorld {
		t.Fatalf("rewritten = %#v", rewritten)
	}
	if !reflect.DeepEqual(rewritten.GatheringJoinInfo, original.GatheringJoinInfo) {
		t.Fatalf("GatheringJoinInfo was not preserved")
	}
}

func TestTransferForProxyAddressRejectsWildcardListener(t *testing.T) {
	_, _, err := transferForProxyAddress(&packet.Transfer{Address: "next.example", Port: 19132}, "0.0.0.0:19132")
	if err == nil {
		t.Fatal("transferForProxyAddress() accepted wildcard listener")
	}
}

func TestServiceNetherNetTransferIDClassification(t *testing.T) {
	const (
		initialID = "11111111-1111-4111-8111-111111111111"
		childID   = "22222222-2222-4222-8222-222222222222"
	)
	network := &pingDeadlineRecordingNetwork{}
	for _, test := range []struct {
		name            string
		network         minecraft.Network
		upstreamAddress string
		target          string
		want            bool
	}{
		{name: "service ID transfer", network: network, upstreamAddress: initialID, target: net.JoinHostPort(childID, "0"), want: true},
		{name: "no network", upstreamAddress: initialID, target: net.JoinHostPort(childID, "0")},
		{name: "HTTPS upstream address", network: network, upstreamAddress: "https://service.example:19132", target: net.JoinHostPort(childID, "0")},
		{name: "nonzero port", network: network, upstreamAddress: initialID, target: net.JoinHostPort(childID, "19132")},
		{name: "invalid destination ID", network: network, upstreamAddress: initialID, target: net.JoinHostPort("not-an-id", "0")},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotID, got := serviceNetherNetTransferID(test.network, test.upstreamAddress, test.target)
			if got != test.want || (got && gotID != childID) {
				t.Fatalf("serviceNetherNetTransferID() = %q, %t, want %q, %t", gotID, got, childID, test.want)
			}
		})
	}
}

func TestPrepareTransferHopReusesServiceNetherNetSignaling(t *testing.T) {
	const (
		initialID = "11111111-1111-4111-8111-111111111111"
		childID   = "22222222-2222-4222-8222-222222222222"
	)
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	network := &pingDeadlineRecordingNetwork{}
	runner := &Runner{config: Config{Recorder: recorder, UpstreamAddress: initialID, UpstreamNetwork: network}}
	state := &hopState{target: net.JoinHostPort(childID, "0")}
	failures := bedrock.NewFailureSink(nil)
	if err := runner.prepareTransferHop(context.Background(), state, 2, nil, failures, newLiveReporter(io.Discard)); err != nil {
		t.Fatal(err)
	}
	if state.transferNetwork != network || state.transferAddress != uuid.MustParse(childID).String() || !state.transferRouteProbed {
		t.Fatalf("transfer route state = network %T, address %q, selected %t", state.transferNetwork, state.transferAddress, state.transferRouteProbed)
	}
	if failures.Err() != nil {
		t.Fatalf("route selection recorded a capture failure: %v", failures.Err())
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	var selected bool
	if err := capture.ScanEvents(root, func(event capture.Event) error {
		if event.Kind != "transfer.route_selection" {
			return nil
		}
		selected = true
		var fields struct {
			Transport         string `json:"transport"`
			AddressType       string `json:"address_type"`
			ReusedSignaling   bool   `json:"reused_signaling"`
			SelectionEvidence string `json:"selection_evidence"`
		}
		if err := json.Unmarshal(event.Data, &fields); err != nil {
			return err
		}
		if fields.Transport != "nethernet-signaling" || fields.AddressType != "network_id" || !fields.ReusedSignaling || fields.SelectionEvidence != "upstream_network_id_and_zero_port_transfer" {
			t.Errorf("route selection data = %+v", fields)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !selected {
		t.Fatal("transfer route selection evidence was not recorded")
	}
}

func TestPrepareTransferHopRecordsHTTPSProbeFailureBeforeRakNetFallback(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "synthetic endpoint unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	originalClient := http.DefaultClient
	http.DefaultClient = server.Client()
	defer func() { http.DefaultClient = originalClient }()

	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	const configuredTimeout = 45 * time.Second
	runner := &Runner{config: Config{Recorder: recorder, UpstreamDialTimeout: configuredTimeout}}
	state := &hopState{target: strings.TrimPrefix(server.URL, "https://")}
	failures := bedrock.NewFailureSink(nil)
	if err := runner.prepareTransferHop(context.Background(), state, 2, nil, failures, newLiveReporter(io.Discard)); err != nil {
		t.Fatalf("prepareTransferHop() = %v, want best-effort fallback", err)
	}
	if state.transferNetwork != nil || state.transferAddress != "" {
		t.Fatalf("transfer route = network %T, address %q, want default RakNet fallback", state.transferNetwork, state.transferAddress)
	}
	if failures.Err() != nil {
		t.Fatalf("best-effort HTTPS probe recorded a capture failure: %v", failures.Err())
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}

	var found bool
	if err := capture.ScanEvents(root, func(event capture.Event) error {
		if event.Kind != "transfer.route_probe" || event.Hop != 2 {
			return nil
		}
		var fields struct {
			Address           string `json:"address"`
			Transport         string `json:"transport"`
			FallbackTransport string `json:"fallback_transport"`
			Timeout           string `json:"timeout"`
			BestEffort        bool   `json:"best_effort"`
			Error             string `json:"error"`
		}
		if err := json.Unmarshal(event.Data, &fields); err != nil {
			return err
		}
		if fields.Address != state.target || fields.Transport != "nethernet-https" || fields.FallbackTransport != "raknet" || fields.Timeout != configuredTimeout.String() || !fields.BestEffort || !strings.Contains(fields.Error, "503") || event.Severity != capture.SeverityWarn {
			t.Errorf("HTTPS transfer route event = %+v severity %s", fields, event.Severity)
		}
		found = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("failed HTTPS NetherNet probe was not recorded before RakNet fallback")
	}
}

func TestTransferNetherNetProbeTimeoutUsesConfiguredBudgetWithMaximum(t *testing.T) {
	for _, test := range []struct {
		name       string
		configured time.Duration
		want       time.Duration
	}{
		{name: "short configured budget", configured: 15 * time.Second, want: 15 * time.Second},
		{name: "maximum configured budget", configured: time.Minute, want: time.Minute},
		{name: "long configured budget is capped", configured: 15 * time.Minute, want: time.Minute},
		{name: "default budget is capped", want: time.Minute},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := transferNetherNetProbeTimeout(test.configured); got != test.want {
				t.Fatalf("transferNetherNetProbeTimeout(%s) = %s, want %s", test.configured, got, test.want)
			}
		})
	}
}

func TestTransferHTTPSAddress(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		want    string
		wantErr bool
	}{
		{name: "hostname", target: "child.example:19132", want: "https://child.example:19132"},
		{name: "ipv6", target: "[2001:db8::20]:19132", want: "https://[2001:db8::20]:19132"},
		{name: "zero port", target: "child.example:0", wantErr: true},
		{name: "missing port", target: "child.example", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := transferHTTPSAddress(test.target)
			if test.wantErr {
				if err == nil {
					t.Fatalf("transferHTTPSAddress(%q) returned nil error", test.target)
				}
				return
			}
			if err != nil {
				t.Fatalf("transferHTTPSAddress(%q): %v", test.target, err)
			}
			if got != test.want {
				t.Fatalf("transferHTTPSAddress(%q) = %q, want %q", test.target, got, test.want)
			}
		})
	}
}

func TestUDPAddressParsesNetherNetSourceDescription(t *testing.T) {
	got := udpAddress(descriptiveAddr("9495845429771839570 (6904723740436760513) (udp4 host 192.168.1.9:51255 (resolved: 192.168.1.9:51255))"))
	if got == nil || !got.IP.Equal(net.ParseIP("192.168.1.9")) || got.Port != 51255 {
		t.Fatalf("udpAddress() = %v, want 192.168.1.9:51255", got)
	}
}

type descriptiveAddr string

func (a descriptiveAddr) Network() string { return "nethernet" }
func (a descriptiveAddr) String() string  { return string(a) }

func TestTransferRakNetHandshakeMTUIsCapped(t *testing.T) {
	if transferRakNetMaxMTU != 1200 {
		t.Fatalf("transfer RakNet max MTU = %d, want 1200", transferRakNetMaxMTU)
	}
}

func TestRunnerFollowsTransferAndAcceptsNextHop(t *testing.T) {
	for _, overlap := range []bool{false, true} {
		t.Run(fmt.Sprintf("overlap_%t", overlap), func(t *testing.T) {
			testRunnerFollowsTransfer(t, overlap)
		})
	}
}

func testRunnerFollowsTransfer(t *testing.T, overlap bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	firstListener, err := (minecraft.ListenConfig{AuthenticationDisabled: true, AllowUnknownPackets: true, AllowInvalidPackets: true}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = firstListener.Close() }()
	secondListener, err := (minecraft.ListenConfig{AuthenticationDisabled: true, AllowUnknownPackets: true, AllowInvalidPackets: true}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = secondListener.Close() }()
	serverErrors := make(chan error, 2)
	go serveTransferHop(ctx, firstListener, secondListener.Addr().String(), serverErrors, true)
	go serveTransferHop(ctx, secondListener, "", serverErrors, false)

	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{SyncEachEvent: true})
	if err != nil {
		t.Fatal(err)
	}
	output := newListeningAddressWriter()
	runner, err := New(Config{
		ListenAddress: "127.0.0.1:0", UpstreamAddress: firstListener.Addr().String(),
		AllowUnauthenticatedClient: true, FollowTransfers: true, Recorder: recorder, Output: output,
	})
	if err != nil {
		t.Fatal(err)
	}
	runnerErrors := make(chan error, 1)
	go func() { runnerErrors <- runner.Run(ctx) }()
	var proxyAddress string
	select {
	case proxyAddress = <-output.address:
	case <-ctx.Done():
		t.Fatalf("wait for proxy listener: %v", ctx.Err())
	}
	var onDial func(*minecraft.Conn)
	dial := func() *minecraft.Conn {
		client, dialErr := (minecraft.Dialer{ConnectionFunc: onDial, IdentityData: login.IdentityData{Identity: "11111111-1111-1111-1111-111111111111", DisplayName: "TransferInt"}, ClientData: integrationClientData()}).DialContext(ctx, "raknet", proxyAddress)
		if dialErr != nil {
			t.Logf("proxy output: %s", output.String())
			t.Fatalf("dial proxy: %v", dialErr)
		}
		return client
	}
	client := dial()
	if err := client.DoSpawnContext(ctx); err != nil {
		_ = client.Close()
		t.Fatal(err)
	}
	var transfer *packet.Transfer
	for {
		value, readErr := client.ReadPacket()
		if readErr != nil {
			t.Logf("proxy output after transfer read: %s", output.String())
			_ = client.Close()
			t.Fatalf("read transfer: %v", readErr)
		}
		if typed, ok := value.(*packet.Transfer); ok {
			transfer = typed
			break
		}
	}
	if transfer.Address != "127.0.0.1" || transfer.Port == 0 {
		_ = client.Close()
		t.Fatalf("client received transfer = %#v", transfer)
	}
	if err := client.WritePacket(&packet.RequestChunkRadius{ChunkRadius: 5}); err != nil {
		_ = client.Close()
		t.Fatalf("write post-transfer request: %v", err)
	}
	if err := client.Flush(); err != nil {
		_ = client.Close()
		t.Fatalf("flush post-transfer request: %v", err)
	}
	previousClient := client
	if overlap {
		dialStarted := make(chan struct{})
		onDial = func(*minecraft.Conn) { close(dialStarted) }
		go func() {
			select {
			case <-dialStarted:
			case <-ctx.Done():
			}
			_ = previousClient.Close()
		}()
	} else {
		if err := previousClient.Close(); err != nil {
			t.Fatal(err)
		}
	}
	client = dial()
	_ = previousClient.Close()
	if err := client.DoSpawnContext(ctx); err != nil {
		_ = client.Close()
		t.Fatal(err)
	}
	// The client spawn notification can precede the upstream acknowledgement.
	// Wait for a child packet forwarded after the proxy completes both sides.
	deadline, _ := ctx.Deadline()
	if err := client.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	for {
		value, err := client.ReadPacket()
		if err != nil {
			_ = client.Close()
			t.Fatalf("wait for initialized child bridge: %v", err)
		}
		if value, ok := value.(*packet.SetTime); ok && value.Time == 42 {
			break
		}
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case runErr := <-runnerErrors:
		if runErr != nil {
			t.Fatalf("Run() error = %v", runErr)
		}
	case <-ctx.Done():
		t.Fatalf("wait for proxy shutdown: %v", ctx.Err())
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	verification, err := capture.Verify(root)
	if err != nil || len(verification.Issues) != 0 {
		t.Fatalf("capture verification = %+v, error = %v", verification, err)
	}
	var transferSeen, rewriteSeen, routeProbeSeen, routeProbeSucceeded, hopTwo, postTransferRequestSeen bool
	var transferSequence uint64
	var probeSequence, childDialSequence uint64
	var postTransferRequestConnectionID string
	upstreamGUIDs := make(map[int]int64)
	upstreamAddresses := make(map[int]string)
	if err := capture.ScanEvents(root, func(event capture.Event) error {
		if event.Channel == "upstream" && event.Kind == "transport.payload" {
			var data struct {
				GUID int64 `json:"raknet_client_guid"`
			}
			if err := json.Unmarshal(event.Data, &data); err != nil {
				return err
			}
			if data.GUID != 0 {
				upstreamGUIDs[event.Hop] = data.GUID
			}
		}
		if event.Kind == "upstream.connected" {
			var data struct {
				LocalAddress string `json:"local_address"`
			}
			if err := json.Unmarshal(event.Data, &data); err != nil {
				return err
			}
			upstreamAddresses[event.Hop] = data.LocalAddress
		}
		if event.Kind == "packet.decoded" && event.Packet != nil && event.Packet.Name == "Transfer" && event.Hop == 1 {
			transferSeen = true
			transferSequence = event.Sequence
		}
		if event.Kind == "packet.transfer_rewrite" {
			rewriteSeen = true
		}
		if event.Kind == "transfer.route_probe" && event.Hop == 2 {
			routeProbeSeen = true
			routeProbeSucceeded = event.Error == nil
			probeSequence = event.Sequence
		}
		if event.Kind == "transport.connection_open" && event.Channel == "upstream" && event.Hop == 2 {
			childDialSequence = event.Sequence
		}
		if event.Hop == 2 && event.Kind == "session.spawned" {
			hopTwo = true
		}
		if !postTransferRequestSeen && event.Kind == "packet.raw" && event.Packet != nil && event.Packet.ID == packet.IDRequestChunkRadius && event.Direction == capture.DirectionClientToServer && event.Channel == "downstream" && event.Sequence > transferSequence {
			postTransferRequestSeen = true
			postTransferRequestConnectionID = event.ConnectionID
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if upstreamGUIDs[1] == 0 || upstreamGUIDs[1] != upstreamGUIDs[2] {
		t.Fatalf("upstream GUID changed across transfer: %v", upstreamGUIDs)
	}
	if upstreamAddresses[1] == "" || upstreamAddresses[1] != upstreamAddresses[2] {
		t.Fatalf("upstream source address changed across transfer: %v", upstreamAddresses)
	}
	if probeSequence == 0 || childDialSequence <= probeSequence {
		t.Fatalf("child dial sequence %d must follow route probe %d", childDialSequence, probeSequence)
	}
	if !transferSeen || !rewriteSeen || !routeProbeSeen || !routeProbeSucceeded || !hopTwo || !postTransferRequestSeen || postTransferRequestConnectionID != "downstream-1" {
		t.Fatalf("transfer evidence = transfer %v, rewrite %v, route probe %v (success %v), hop2 %v, post-transfer request hop1 %v connection %q", transferSeen, rewriteSeen, routeProbeSeen, routeProbeSucceeded, hopTwo, postTransferRequestSeen, postTransferRequestConnectionID)
	}
	for i := 0; i < 2; i++ {
		select {
		case serverErr := <-serverErrors:
			if serverErr != nil {
				t.Fatal(serverErr)
			}
		case <-ctx.Done():
			t.Fatalf("wait for upstream servers: %v", ctx.Err())
		}
	}
}

func serveTransferHop(ctx context.Context, listener *minecraft.Listener, target string, errorsChannel chan<- error, sendTransfer bool) {
	accepted, err := listener.Accept()
	if err != nil {
		errorsChannel <- fmt.Errorf("accept transfer hop: %w", err)
		return
	}
	conn, ok := accepted.(*minecraft.Conn)
	if !ok {
		_ = accepted.Close()
		errorsChannel <- fmt.Errorf("unexpected transfer hop connection %T", accepted)
		return
	}
	defer func() { _ = conn.Close() }()
	if err := conn.StartGame(minecraft.GameData{WorldName: "Transfer integration", EntityUniqueID: 1, EntityRuntimeID: 1}); err != nil {
		errorsChannel <- fmt.Errorf("start transfer hop game: %w", err)
		return
	}
	if !sendTransfer {
		if err := conn.WritePacket(&packet.SetTime{Time: 42}); err != nil {
			errorsChannel <- fmt.Errorf("write child ready marker: %w", err)
			return
		}
		if err := conn.Flush(); err != nil {
			errorsChannel <- fmt.Errorf("flush child ready marker: %w", err)
			return
		}
		for {
			if _, err := conn.ReadPacket(); err != nil {
				errorsChannel <- nil
				return
			}
		}
	}
	host, portText, splitErr := net.SplitHostPort(target)
	if splitErr != nil {
		errorsChannel <- fmt.Errorf("split transfer target: %w", splitErr)
		return
	}
	port, parseErr := strconv.ParseUint(portText, 10, 16)
	if parseErr != nil {
		errorsChannel <- fmt.Errorf("parse transfer target port: %w", parseErr)
		return
	}
	if err := conn.WritePacket(&packet.Transfer{Address: host, Port: uint16(port)}); err != nil {
		errorsChannel <- fmt.Errorf("write transfer: %w", err)
		return
	}
	if err := conn.Flush(); err != nil {
		errorsChannel <- fmt.Errorf("flush transfer: %w", err)
		return
	}
	// Keep the upstream hop alive until the proxy closes it after forwarding
	// Transfer. Closing immediately after Flush races the transport flush on
	// slower Windows runners and can make the downstream client lose the
	// transfer packet before it is observed by the proxy.
	for {
		if _, err := conn.ReadPacket(); err != nil {
			errorsChannel <- nil
			return
		}
	}
}

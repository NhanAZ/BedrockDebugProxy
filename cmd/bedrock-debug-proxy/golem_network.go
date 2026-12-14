package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/NhanAZ/BedrockDebugProxy/internal/artifacts"
	"github.com/NhanAZ/BedrockDebugProxy/internal/authcache"
	"github.com/NhanAZ/BedrockDebugProxy/internal/bedrock"
	"github.com/NhanAZ/BedrockDebugProxy/internal/buildinfo"
	"github.com/NhanAZ/BedrockDebugProxy/internal/capture"
	"github.com/NhanAZ/BedrockDebugProxy/internal/experience"
	"github.com/NhanAZ/BedrockDebugProxy/internal/golemnet"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"golang.org/x/oauth2"
)

const maxNetworkScenarioLine = 1 << 20

type networkScenarioRequest struct {
	Op       string          `json:"op"`
	ID       string          `json:"id,omitempty"`
	Message  string          `json:"message,omitempty"`
	Index    *int            `json:"index,omitempty"`
	Slot     *int            `json:"slot,omitempty"`
	Response json.RawMessage `json:"response,omitempty"`
	Duration string          `json:"duration,omitempty"`
}

type networkScenarioResponse struct {
	Schema string `json:"schema"`
	ID     string `json:"id,omitempty"`
	OK     bool   `json:"ok"`
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

type networkScenarioState struct {
	stabilityDuration time.Duration
}

type stringListFlag []string

func (value *stringListFlag) String() string { return strings.Join(*value, ",") }

func (value *stringListFlag) Set(item string) error {
	if strings.TrimSpace(item) == "" {
		return errors.New("value must not be empty")
	}
	*value = append(*value, item)
	return nil
}

func runGolemNetwork(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("golem network", flag.ContinueOnError)
	flags.SetOutput(stderr)
	server := ""
	flags.StringVar(&server, "server", "", "destination HOST:PORT or experience:NAME")
	flags.StringVar(&server, "upstream", "", "alias for --server")
	authMode := flags.String("auth", "device", "upstream authentication mode - device (cached) or none")
	input := flags.String("input", "-", "JSON Lines scenario file, or - for stdin")
	report := flags.String("report", "", "write the private local session report to this new JSON file")
	requestTimeout := flags.Duration("timeout", 30*time.Second, "deadline per scenario request, maximum 10m")
	connectTimeout := flags.Duration("connect-timeout", 15*time.Minute, "deadline for login, packs, and spawn")
	followTransfers := flags.Bool("follow-transfers", true, "follow server Transfer packets and spawn at the next hop")
	maxHops := flags.Int("max-hops", 64, "maximum transfer hops in one session")
	name := flags.String("name", "BDPGolem", "offline identity name for unauthenticated direct servers")
	captureRoot := flags.String("capture", "", "write a canonical capture directory for analysis and release validation")
	datagrams := flags.Bool("raknet-datagrams", false, "retain private UDP socket traffic including pre-authentication bytes, requires --capture")
	decryptResourcePacks := flags.Bool("decrypt-resource-packs", false, "derive decrypted resource-pack archives in the canonical capture")
	validationReport := flags.String("validation-report", "", "write a bedrockdebugproxy.validation.v1 report after the capture closes")
	validationResult := flags.String("validation-result", "incomplete", "record pass, fail, or incomplete as the validation result")
	serverLabel := flags.String("server-label", "", "public release-report label, such as The Hive or Enchanted")
	var validationChecks stringListFlag
	flags.Var(&validationChecks, "validation-check", "additional release-report check in name=pass|fail|not_observed|not_applicable form")
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy golem network --server HOST:PORT|experience:NAME [options]")
		flags.PrintDefaults()
		_, _ = fmt.Fprintln(stderr, "Scenario operations - wait_form, current_form, select_form, submit_form, use_item, chat, wait, stability, observe, report, quit")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || strings.TrimSpace(server) == "" || *requestTimeout <= 0 || *requestTimeout > 10*time.Minute || *connectTimeout <= 0 || *connectTimeout > 30*time.Minute || *maxHops < 1 || *maxHops > 64 {
		flags.Usage()
		return 2
	}
	if *validationResult != "pass" && *validationResult != "fail" && *validationResult != "incomplete" {
		_, _ = fmt.Fprintln(stderr, "Unsupported --validation-result. Use pass, fail, or incomplete.")
		return 2
	}
	if strings.TrimSpace(*validationReport) != "" && (strings.TrimSpace(*captureRoot) == "" || strings.TrimSpace(*serverLabel) == "") {
		_, _ = fmt.Fprintln(stderr, "--validation-report requires both --capture and --server-label.")
		return 2
	}
	if *datagrams && strings.TrimSpace(*captureRoot) == "" {
		_, _ = fmt.Fprintln(stderr, "--raknet-datagrams requires --capture.")
		return 2
	}
	if *decryptResourcePacks && strings.TrimSpace(*captureRoot) == "" {
		_, _ = fmt.Fprintln(stderr, "--decrypt-resource-packs requires --capture.")
		return 2
	}
	if *authMode != "device" && *authMode != "none" {
		_, _ = fmt.Fprintln(stderr, "Unsupported --auth. Use device or none.")
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	session, code := startNetworkSession(ctx, networkOptions{
		server: server, authMode: *authMode, name: *name, captureRoot: *captureRoot,
		datagrams:       *datagrams,
		followTransfers: *followTransfers, maxHops: *maxHops, decryptResourcePacks: *decryptResourcePacks, connectTimeout: *connectTimeout,
	}, stderr)
	if code != 0 {
		return code
	}
	client, target, evidence, finishCapture := session.client, session.target, session.evidence, session.finishCapture
	defer func() { _ = target.Close() }()
	defer func() { _ = client.Close() }()
	if err := writeNetworkResponse(stdout, networkScenarioResponse{
		Schema: golemnet.Schema,
		ID:     "connect",
		OK:     true,
		Result: map[string]any{"transport": target.Transport, "name": target.Name, "authenticated": client.Snapshot().Authenticated},
	}); err != nil {
		_, _ = fmt.Fprintf(stderr, "Write connection response - %v\n", err)
		_ = client.Close()
		_ = finishCapture(err, client.Snapshot())
		return 1
	}

	reader, closeReader, err := openScenarioInput(*input)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Open scenario input - %v\n", err)
		_ = client.Close()
		if finishErr := finishCapture(err, client.Snapshot()); finishErr != nil {
			_, _ = fmt.Fprintf(stderr, "Close canonical Golem capture - %v\n", finishErr)
		}
		return 2
	}
	if closeReader != nil {
		defer func() { _ = closeReader.Close() }()
	}
	scenarioState := &networkScenarioState{}
	status := runNetworkScenario(ctx, client, reader, stdout, stderr, *requestTimeout, scenarioState)
	closeErr := client.Close()
	if status == 0 && closeErr != nil {
		_, _ = fmt.Fprintf(stderr, "Close network Golem - %v\n", closeErr)
		status = 1
	}
	if captureErr := finishCapture(closeErr, client.Snapshot()); captureErr != nil {
		_, _ = fmt.Fprintf(stderr, "Close canonical Golem capture - %v\n", captureErr)
		status = 1
	}
	if *report != "" {
		if err := writeNetworkReport(*report, client.Snapshot()); err != nil {
			_, _ = fmt.Fprintf(stderr, "Write network Golem report - %v\n", err)
			status = 1
		}
	}
	if strings.TrimSpace(*validationReport) != "" {
		checks := golemValidationChecks(client.Snapshot(), scenarioState, evidence, status)
		checks, err = appendValidationChecks(checks, validationChecks)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Prepare validation checks - %v\n", err)
			return 2
		}
		if err := createGolemValidationReport(ctx, *captureRoot, *validationReport, *serverLabel, *validationResult, checks, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "Create Golem validation report - %v\n", err)
			status = 1
		}
	}
	return status
}

type networkOptions struct {
	captureStarted                        func(string) error
	stdio                                 bool
	server, authMode, name, captureRoot   string
	followTransfers, decryptResourcePacks bool
	datagrams                             bool
	maxHops                               int
	connectTimeout                        time.Duration
}

type networkSession struct {
	client        *golemnet.Client
	target        *experience.Target
	evidence      *golemCapture
	finishCapture func(error, golemnet.Report) error
}

func startNetworkSession(ctx context.Context, opts networkOptions, stderr io.Writer) (session *networkSession, code int) {
	tokenSource, accountName, err := configureGolemNetworkAuth(opts.authMode, stderr, !opts.stdio)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Configure authentication - %v\n", err)
		return nil, 1
	}
	target, err := experience.Resolve(ctx, opts.server, tokenSource, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Resolve server - %v\n", err)
		return nil, 1
	}
	if accountName != "" {
		_, _ = fmt.Fprintf(stderr, "Using Microsoft account %q.\n", accountName)
	}
	identity := login.IdentityData{}
	if opts.authMode == "none" {
		identity = login.IdentityData{Identity: uuid.NewString(), DisplayName: opts.name}
	}
	var recorder *capture.Recorder
	var evidence *golemCapture
	var liveArtifacts *artifacts.Live
	if strings.TrimSpace(opts.captureRoot) != "" {
		capturePath, pathErr := filepath.Abs(opts.captureRoot)
		if pathErr != nil {
			_ = target.Close()
			_, _ = fmt.Fprintf(stderr, "Resolve capture path - %v\n", pathErr)
			return nil, 2
		}
		layers := []string{"bedrock_packet_payload"}
		limits := []string{"This capture proves direct protocol-client behavior and does not claim retail-client rendering or full gameplay coverage"}
		if opts.datagrams {
			layers = append(layers, bedrock.DatagramLayer)
			limits = append(limits, bedrock.DatagramBoundary)
		}
		recorder, err = capture.New(capturePath, capture.Options{
			GeneratorName: "bedrock-debug-proxy-golem",
			Version:       buildinfo.Version,
			Commit:        buildinfo.Commit,
			RawLayers:     layers,
			Values: map[string]string{
				"operation_mode":         "golem_network",
				"upstream_selector":      target.Selector,
				"upstream_name":          target.Name,
				"upstream_address":       target.Address,
				"upstream_transport":     target.Transport,
				"protocol_id":            strconv.FormatInt(int64(protocol.CurrentProtocol), 10),
				"game_version":           protocol.CurrentVersion,
				"decrypt_resource_packs": strconv.FormatBool(opts.decryptResourcePacks),
				"automatic_artifacts":    artifacts.Schema,
				"follow_transfers":       strconv.FormatBool(opts.followTransfers),
				"direct_client":          "true",
			},
			Limitations: limits,
		})
		if err != nil {
			_ = target.Close()
			_, _ = fmt.Fprintf(stderr, "Create canonical Golem capture - %v\n", err)
			return nil, 1
		}
		if opts.captureStarted != nil {
			if err := opts.captureStarted(capturePath); err != nil {
				_ = recorder.Close("failed", err)
				_ = target.Close()
				_, _ = fmt.Fprintf(stderr, "Open new Golem capture for inspection - %v\n", err)
				return nil, 1
			}
		}
		evidence = newGolemCapture(recorder, "golem-"+uuid.NewString(), opts.decryptResourcePacks)
		if err := evidence.onStart(); err != nil {
			_ = recorder.Close("failed", err)
			_ = target.Close()
			_, _ = fmt.Fprintf(stderr, "Start canonical Golem capture - %v\n", err)
			return nil, 1
		}
		liveArtifacts, err = artifacts.Start(capturePath, int32(protocol.CurrentProtocol), nil)
		if err != nil {
			_ = recorder.Close("failed", err)
			_ = target.Close()
			_, _ = fmt.Fprintf(stderr, "Start automatic capture artifacts - %v\n", err)
			return nil, 1
		}
	}
	tap := bedrock.NewDatagramCapture(recorder, opts.datagrams)
	var observe func(minecraft.Network, int) minecraft.Network
	if tap != nil {
		observe = func(network minecraft.Network, hop int) minecraft.Network {
			return tap.Wrap(network, nil, evidence.sessionID, golemConnectionID(hop), "upstream", hop)
		}
	}
	finishCapture := func(cause error, snapshot golemnet.Report) error {
		if evidence == nil || recorder == nil {
			return nil
		}
		tapErr := tap.Stop()
		cause = errors.Join(cause, tapErr)
		evidence.onClose(cause, snapshot, snapshot.Hops)
		status := "closed"
		if cause != nil || evidence.error() != nil {
			status = "failed"
			cause = errors.Join(cause, evidence.error())
		}
		closeErr := recorder.Close(status, cause)
		if liveArtifacts != nil {
			_, artifactErr := liveArtifacts.Finish()
			closeErr = errors.Join(closeErr, artifactErr)
		}
		return errors.Join(closeErr, tapErr)
	}
	defer func() {
		if session == nil {
			_ = target.Close()
		}
	}()
	client, err := golemnet.New(golemnet.Config{
		ObserveNetwork:  observe,
		Address:         target.Address,
		Transport:       target.Transport,
		Network:         target.Network,
		TokenSource:     target.TokenSource,
		Identity:        identity,
		ConnectTimeout:  opts.connectTimeout,
		FollowTransfers: opts.followTransfers,
		MaxHops:         opts.maxHops,
		ConnectionObserver: func(conn *minecraft.Conn, hop int) {
			if evidence != nil {
				evidence.onConnection(conn, hop)
			}
		},
		PacketObserver: func(conn *minecraft.Conn, hop int, header packet.Header, payload []byte, source, destination net.Addr) {
			if evidence != nil {
				evidence.onPacket(conn, hop, header, payload, source, destination)
			}
		},
		ResourcePackObserver: func(observerCtx context.Context, conn *minecraft.Conn, hop int) error {
			if evidence == nil {
				return nil
			}
			return evidence.onResourcePacks(observerCtx, conn, hop)
		},
		SpawnObserver: func(observerCtx context.Context, conn *minecraft.Conn, hop int) error {
			if evidence == nil {
				return nil
			}
			return evidence.onSpawn(observerCtx, conn, hop)
		},
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Configure network client - %v\n", err)
		if recorder != nil {
			_ = finishCapture(err, golemnet.Report{})
		}
		return nil, 2
	}
	err = client.Start(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Start network Golem - %v\n", err)
		_ = client.Close()
		if finishErr := finishCapture(err, client.Snapshot()); finishErr != nil {
			_, _ = fmt.Fprintf(stderr, "Close canonical Golem capture - %v\n", finishErr)
		}
		return nil, 1
	}
	return &networkSession{client: client, target: target, evidence: evidence, finishCapture: finishCapture}, 0
}

func configureGolemNetworkAuth(mode string, stderr io.Writer, allowPrompt bool) (oauth2.TokenSource, string, error) {
	if mode == "none" {
		return nil, "", nil
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		return nil, "", err
	}
	accounts, err := store.List()
	if err != nil {
		return nil, "", err
	}
	account, err := store.Default()
	firstLoginName := ""
	if err != nil {
		if len(accounts) != 0 {
			return nil, "", err
		}
		if !allowPrompt || !isInteractiveInput(os.Stdin) {
			return nil, "", errors.New("no authentication account is configured. Run login ACCOUNT_NAME in an interactive terminal first")
		}
		reader := bufio.NewReader(os.Stdin)
		firstLoginName, err = promptAccountName(reader, stderr, true)
		if err != nil {
			return nil, "", err
		}
		_, tokenPath, pathErr := store.TokenPath(firstLoginName)
		if pathErr != nil {
			return nil, "", pathErr
		}
		account = authcache.Account{Name: firstLoginName, TokenPath: tokenPath}
	}
	if account.TokenPath == "" {
		return nil, "", errors.New("selected authentication account has no token path")
	}
	source, err := authcache.New(account.TokenPath, stderr)
	if err != nil {
		return nil, "", err
	}
	if firstLoginName != "" {
		if _, err := source.Token(); err != nil {
			return nil, "", err
		}
		if err := store.Upsert(firstLoginName, 0, true); err != nil {
			return nil, "", err
		}
	}
	return source, account.Name, nil
}

func openScenarioInput(path string) (io.Reader, io.Closer, error) {
	if path == "-" {
		return os.Stdin, nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return file, file, nil
}

func runNetworkScenario(ctx context.Context, client *golemnet.Client, input io.Reader, stdout, stderr io.Writer, timeout time.Duration, state *networkScenarioState) int {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), maxNetworkScenarioLine)
	decoderOutput := json.NewEncoder(stdout)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var request networkScenarioRequest
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			_, _ = fmt.Fprintf(stderr, "Invalid network Golem request - %v\n", err)
			return 2
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			_, _ = fmt.Fprintln(stderr, "Invalid network Golem request - each line must contain exactly one JSON object")
			return 2
		}
		if err := validateNetworkScenarioRequest(request); err != nil {
			_, _ = fmt.Fprintf(stderr, "Invalid network Golem request - %v\n", err)
			return 2
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		result, quit, err := executeNetworkScenario(callCtx, client, request)
		cancel()
		response := networkScenarioResponse{Schema: golemnet.Schema, ID: request.ID, OK: err == nil, Result: result}
		if err != nil {
			response.Error = err.Error()
		}
		if encodeErr := decoderOutput.Encode(response); encodeErr != nil {
			_, _ = fmt.Fprintf(stderr, "Write network Golem response - %v\n", encodeErr)
			return 1
		}
		if err != nil {
			return 1
		}
		if state != nil && request.Op == "stability" {
			if duration, parseErr := parseScenarioDuration(request.Duration); parseErr == nil {
				state.stabilityDuration += duration
			}
		}
		if quit {
			return 0
		}
	}
	if err := scanner.Err(); err != nil {
		_, _ = fmt.Fprintf(stderr, "Read network Golem scenario - %v\n", err)
		return 1
	}
	return 0
}

func golemValidationChecks(snapshot golemnet.Report, state *networkScenarioState, evidence *golemCapture, scenarioStatus int) []string {
	checks := []string{
		"cli_session=not_observed",
		"authenticated_upstream=not_observed",
	}
	// Capture finalization has already frozen observer errors into the canonical
	// capture before this check runs. The report generator validates that closed
	// evidence, so do not re-read observer state that a late callback can mutate.
	if scenarioStatus == 0 && snapshot.Spawned && snapshot.Closed && golemValidationCloseErrorsAreExpected(snapshot.Errors) {
		checks[0] = "cli_session=pass"
	}
	if snapshot.Authenticated {
		checks[1] = "authenticated_upstream=pass"
	}
	if state != nil && state.stabilityDuration >= 30*time.Second && snapshot.ClientInputPackets > 0 && len(snapshot.Errors) == 0 {
		checks = append(checks, "post_spawn_stability=pass")
	}
	if evidence != nil && evidence.encryptedPackCount() > 0 {
		if evidence.decryptionErrorCount() == 0 && evidence.decrypt {
			checks = append(checks, "resource_pack_decryption=pass")
		} else {
			checks = append(checks, "resource_pack_decryption=not_observed")
		}
	}
	return checks
}

func golemValidationCloseErrorsAreExpected(sessionErrors []string) bool {
	const teleportAcknowledgementPrefix = "acknowledge server teleport: write teleport acknowledgement: "
	for _, sessionError := range sessionErrors {
		if !strings.HasPrefix(sessionError, teleportAcknowledgementPrefix) || !strings.HasSuffix(sessionError, ": "+net.ErrClosed.Error()) {
			return false
		}
	}
	return true
}

func appendValidationChecks(existing []string, additional []string) ([]string, error) {
	seen := make(map[string]struct{}, len(existing)+len(additional))
	for _, check := range existing {
		name, _, ok := strings.Cut(check, "=")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("invalid automatic check %q", check)
		}
		seen[name] = struct{}{}
	}
	result := append([]string(nil), existing...)
	for _, check := range additional {
		name, _, ok := strings.Cut(check, "=")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("invalid validation check %q", check)
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("validation check %q was supplied more than once", name)
		}
		seen[name] = struct{}{}
		result = append(result, check)
	}
	return result, nil
}

func createGolemValidationReport(ctx context.Context, captureRoot, output, server, result string, checks []string, stderr io.Writer) error {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("locate project directory: %w", err)
	}
	script := filepath.Join(workingDirectory, "tools", "create-validation-report.ps1")
	if _, err := os.Stat(script); err != nil {
		return fmt.Errorf("locate validation report script: %w", err)
	}
	binary, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate running binary: %w", err)
	}
	capturePath, err := filepath.Abs(captureRoot)
	if err != nil {
		return fmt.Errorf("resolve capture path: %w", err)
	}
	outputPath, err := filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolve report path: %w", err)
	}
	args := []string{
		"-NoProfile", "-File", script,
		"-Binary", binary,
		"-Capture", capturePath,
		"-Server", server,
		"-Result", result,
	}
	args = append(args, "-Check", strings.Join(checks, ","))
	args = append(args, "-Output", outputPath)
	// #nosec G204 -- the executable and script path are fixed by the repository. User values are separate validated argv entries.
	command := exec.CommandContext(ctx, "pwsh", args...)
	command.Stdout = stderr
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		return err
	}
	return nil
}

func validateNetworkScenarioRequest(request networkScenarioRequest) error {
	if strings.TrimSpace(request.Op) == "" {
		return errors.New("op is required")
	}
	if len(request.ID) > 256 || len(request.Message) > 64<<10 || len(request.Duration) > 64 || len(request.Response) > 1<<20 {
		return errors.New("request field exceeds size limit")
	}
	switch request.Op {
	case "wait_form", "current_form", "select_form", "submit_form", "use_item", "chat", "wait", "stability", "observe", "report", "quit":
		return nil
	default:
		return fmt.Errorf("unsupported op %q", request.Op)
	}
}

func executeNetworkScenario(ctx context.Context, client *golemnet.Client, request networkScenarioRequest) (any, bool, error) {
	switch request.Op {
	case "wait_form":
		form, err := client.WaitForForm(ctx)
		return form, false, err
	case "current_form":
		form, ok := client.CurrentForm()
		if !ok {
			return nil, false, golemnet.ErrNoCurrentForm
		}
		return form, false, nil
	case "select_form":
		if request.Index == nil {
			return nil, false, errors.New("select_form requires index")
		}
		return map[string]any{"selected": *request.Index}, false, client.SelectForm(ctx, *request.Index)
	case "submit_form":
		return map[string]any{"submitted": true}, false, client.SubmitForm(ctx, request.Response)
	case "use_item":
		if request.Slot == nil {
			return nil, false, errors.New("use_item requires slot")
		}
		return map[string]any{"used": true, "slot": *request.Slot}, false, client.UseItem(ctx, *request.Slot)
	case "chat":
		return map[string]any{"sent": true}, false, client.Chat(request.Message)
	case "wait":
		duration, err := parseScenarioDuration(request.Duration)
		if err != nil {
			return nil, false, err
		}
		return map[string]any{"waited": duration.String()}, false, client.Wait(ctx, duration)
	case "stability":
		duration, err := parseScenarioDuration(request.Duration)
		if err != nil {
			return nil, false, err
		}
		if err := client.Wait(ctx, duration); err != nil {
			return nil, false, err
		}
		report := client.Snapshot()
		if report.ClientInputPackets == 0 {
			return nil, false, errors.New("stability window completed without a client input packet")
		}
		return map[string]any{
			"observed":             duration.String(),
			"client_input_packets": report.ClientInputPackets,
			"report":               report,
		}, false, nil
	case "observe":
		duration, err := parseScenarioDuration(request.Duration)
		if err != nil {
			return nil, false, err
		}
		if err := client.Wait(ctx, duration); err != nil {
			return nil, false, err
		}
		return client.Snapshot(), false, nil
	case "report":
		return client.Snapshot(), false, nil
	case "quit":
		return map[string]any{"closed": true}, true, client.Close()
	default:
		return nil, false, fmt.Errorf("unsupported op %q", request.Op)
	}
}

func parseScenarioDuration(value string) (time.Duration, error) {
	if strings.TrimSpace(value) == "" {
		return 1 * time.Second, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 || duration > 10*time.Minute {
		return 0, errors.New("duration must be positive, valid, and at most 10m")
	}
	return duration, nil
}

func writeNetworkResponse(writer io.Writer, response networkScenarioResponse) error {
	return json.NewEncoder(writer).Encode(response)
}

func writeNetworkReport(path string, report golemnet.Report) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("report path is empty")
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create report file: %w", err)
	}
	defer func() { _ = file.Close() }()
	if err := json.NewEncoder(file).Encode(report); err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync report: %w", err)
	}
	return file.Close()
}

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/NhanAZ/BedrockDebugProxy/internal/analysis"
	"github.com/NhanAZ/BedrockDebugProxy/internal/artifacts"
	"github.com/NhanAZ/BedrockDebugProxy/internal/authcache"
	"github.com/NhanAZ/BedrockDebugProxy/internal/bedrock"
	"github.com/NhanAZ/BedrockDebugProxy/internal/buildinfo"
	"github.com/NhanAZ/BedrockDebugProxy/internal/capture"
	"github.com/NhanAZ/BedrockDebugProxy/internal/capturearchive"
	"github.com/NhanAZ/BedrockDebugProxy/internal/captureimport"
	"github.com/NhanAZ/BedrockDebugProxy/internal/experience"
	"github.com/NhanAZ/BedrockDebugProxy/internal/proxy"
	"github.com/NhanAZ/BedrockDebugProxy/internal/viewer"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"golang.org/x/oauth2"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "golem":
		return runGolem(args[1:], stdout, stderr)
	case "run":
		return runProxy(args[1:], stdout, stderr)
	case "login":
		return runLogin(args[1:], stdout, stderr)
	case "accounts":
		return runAccounts(args[1:], stdout, stderr)
	case "use":
		return runUseAccount(args[1:], stdout, stderr)
	case "rename":
		return runRenameAccount(args[1:], stdout, stderr)
	case "logout":
		return runLogout(args[1:], stdout, stderr)
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "import":
		return runImport(args[1:], stdout, stderr)
	case "inspect":
		return runInspect(args[1:], stdout, stderr)
	case "view":
		return runView(args[1:], stdout, stderr)
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "explain":
		return runExplain(args[1:], stdout, stderr)
	case "export":
		return runExport(args[1:], stdout, stderr)
	case "version":
		_, _ = fmt.Fprintf(stdout, "bedrock-debug-proxy %s", buildinfo.Version)
		if buildinfo.Commit != "" {
			_, _ = fmt.Fprintf(stdout, " (%s)", buildinfo.Commit)
		}
		_, _ = fmt.Fprintf(stdout, " - Bedrock %s protocol %d\n", protocol.CurrentVersion, protocol.CurrentProtocol)
		return 0
	case "help":
		return runHelp(args[1:], stdout, stderr)
	case "-h", "--help":
		return runHelp(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "Unknown command %q.\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	if len(args) == 2 && args[0] == "golem" {
		args = []string{strings.Join(args, " ")}
	}
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy help [COMMAND]")
		return 2
	}
	if !printCommandHelp(stdout, args[0]) {
		_, _ = fmt.Fprintf(stderr, "Unknown command %q.\n\n", args[0])
		printUsage(stderr)
		return 2
	}
	return 0
}

func runLogout(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("logout", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy logout")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		_, _ = fmt.Fprintf(stderr, "Unexpected positional arguments - %s\n", strings.Join(flags.Args(), " "))
		return 2
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Locate authentication accounts - %v\n", err)
		return 1
	}
	accounts, err := store.List()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "List authentication accounts - %v\n", err)
		return 1
	}
	if len(accounts) == 0 {
		_, _ = fmt.Fprintln(stdout, "No cached Microsoft authentication found.")
		return 0
	}
	name := flags.Arg(0)
	if name == "" {
		defaultAccount, defaultErr := store.Default()
		if defaultErr != nil {
			_, _ = fmt.Fprintf(stderr, "Select default account - %v\n", defaultErr)
			return 1
		}
		name = defaultAccount.Name
	}
	removed, replacement, err := store.Remove(name)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Logout - %v\n", err)
		return 1
	}
	if removed {
		_, _ = fmt.Fprintf(stdout, "Logged out of account %q.\n", name)
	} else {
		_, _ = fmt.Fprintf(stdout, "Account %q had no cached Microsoft authentication.\n", name)
	}
	if replacement != "" {
		_, _ = fmt.Fprintf(stdout, "Default account is now %q.\n", replacement)
	}
	return 0
}

func runLogin(args []string, stdout, stderr io.Writer) int {
	return runLoginWithInput(args, os.Stdin, stdout, stderr)
}

func runLoginWithInput(args []string, input io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("login", flag.ContinueOnError)
	flags.SetOutput(stderr)
	maxAgeText := flags.String("max-age", "", "optional local cache age in whole seconds, such as 7d or 168h")
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy login [--max-age 7d] [ACCOUNT_NAME]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(reorderLoginFlags(args)); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		_, _ = fmt.Fprintf(stderr, "Unexpected positional arguments - %s\n", strings.Join(flags.Args(), " "))
		return 2
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Locate authentication accounts - %v\n", err)
		return 1
	}
	accounts, err := store.List()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "List authentication accounts - %v\n", err)
		return 1
	}
	interactive := isInteractiveInput(input)
	var promptReader *bufio.Reader
	if interactive {
		promptReader = bufio.NewReader(input)
	}
	name := strings.TrimSpace(flags.Arg(0))
	if name == "" && promptReader != nil {
		name, err = promptAccountName(promptReader, stdout, len(accounts) == 0)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Read account name - %v\n", err)
			return 1
		}
	}
	if name == "" {
		if len(accounts) == 0 {
			_, _ = fmt.Fprintln(stderr, "An account name is required for the first login. Run login ACCOUNT_NAME.")
			return 2
		}
		defaultAccount, defaultErr := store.Default()
		if defaultErr != nil {
			_, _ = fmt.Fprintf(stderr, "Select default account - %v\n", defaultErr)
			return 1
		}
		name = defaultAccount.Name
	}
	_, tokenPath, err := store.TokenPath(name)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Validate account name - %v\n", err)
		return 2
	}
	var cacheInput io.Reader = input
	if promptReader != nil {
		cacheInput = promptReader
	}
	maxAge, setMaxAge, err := loginCachePolicy(*maxAgeText, cacheInput, stdout, interactive)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Parse local cache age - %v\n", err)
		return 2
	}
	tokenSource, err := authcache.NewWithOptions(tokenPath, stderr, authcache.Options{ForceDevice: true})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Configure authentication - %v\n", err)
		return 1
	}
	if _, err := tokenSource.Token(); err != nil {
		_, _ = fmt.Fprintf(stderr, "Authenticate account %q - %v\n", name, err)
		return 1
	}
	if err := store.Upsert(name, maxAge, setMaxAge); err != nil {
		_, _ = fmt.Fprintf(stderr, "Save account %q - %v\n", name, err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Account %q authenticated.\n", name)
	return 0
}

func promptAccountName(input *bufio.Reader, output io.Writer, required bool) (string, error) {
	prompt := "Microsoft account username or local label (Enter for default): "
	if required {
		prompt = "Microsoft account username or local label (required): "
	}
	if _, err := fmt.Fprint(output, prompt); err != nil {
		return "", err
	}
	line, err := input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	name := strings.TrimSpace(line)
	if required && name == "" {
		return "", errors.New("an account name is required for the first login")
	}
	return name, nil
}

func loginCachePolicy(flagText string, input io.Reader, output io.Writer, interactive bool) (time.Duration, bool, error) {
	if strings.TrimSpace(flagText) != "" {
		maxAge, err := authcache.ParseMaxCacheAge(flagText)
		return maxAge, true, err
	}
	if !interactive {
		return 0, true, nil
	}
	_, _ = fmt.Fprint(output, "Local cache age in whole seconds (Enter for no limit, for example 7d): ")
	line, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, false, err
	}
	maxAge, parseErr := authcache.ParseMaxCacheAge(strings.TrimSpace(line))
	return maxAge, true, parseErr
}

func isInteractiveInput(input io.Reader) bool {
	file, ok := input.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// reorderLoginFlags keeps the short login form convenient when an operator
// writes "login ACCOUNT --max-age 7d". The standard flag package stops at the
// first positional argument, so move the one supported option ahead of it.
func reorderLoginFlags(args []string) []string {
	options := make([]string, 0, len(args))
	positionals := make([]string, 0, 1)
	for index := 0; index < len(args); index++ {
		argument := args[index]
		if argument == "--max-age" && index+1 < len(args) {
			options = append(options, argument, args[index+1])
			index++
			continue
		}
		if strings.HasPrefix(argument, "--max-age=") {
			options = append(options, argument)
			continue
		}
		positionals = append(positionals, argument)
	}
	return append(options, positionals...)
}

func runAccounts(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("accounts", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy accounts")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintf(stderr, "Unexpected positional arguments - %s\n", strings.Join(flags.Args(), " "))
		return 2
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Locate authentication accounts - %v\n", err)
		return 1
	}
	accounts, err := store.List()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "List authentication accounts - %v\n", err)
		return 1
	}
	if len(accounts) == 0 {
		_, _ = fmt.Fprintln(stdout, "No accounts configured. Run bedrock-debug-proxy login.")
		return 0
	}
	_, _ = fmt.Fprintln(stdout, "Accounts:")
	for _, account := range accounts {
		marker := " "
		if account.Default {
			marker = "*"
		}
		line := fmt.Sprintf("%s %s - %s", marker, account.Name, account.CacheState)
		if account.MaxCacheAge > 0 {
			line += ", --max-age " + account.MaxCacheAge.String()
		}
		if !account.CacheExpires.IsZero() {
			line += ", local cache until " + account.CacheExpires.Local().Format(time.RFC3339)
		}
		if !account.AccessExpires.IsZero() {
			line += ", access token until " + account.AccessExpires.Local().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintln(stdout, line)
	}
	return 0
}

func runUseAccount(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("use", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy use ACCOUNT_NAME")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "An account name is required.")
		return 2
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Locate authentication accounts - %v\n", err)
		return 1
	}
	account, err := store.Use(flags.Arg(0))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Select account - %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Default account is now %q.\n", account.Name)
	return 0
}

func runRenameAccount(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("rename", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy rename OLD_ACCOUNT NEW_ACCOUNT")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 2 {
		_, _ = fmt.Fprintln(stderr, "Both old and new account names are required.")
		return 2
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Locate authentication accounts - %v\n", err)
		return 1
	}
	if err := store.Rename(flags.Arg(0), flags.Arg(1)); err != nil {
		_, _ = fmt.Fprintf(stderr, "Rename account - %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Renamed local account %q to %q.\n", flags.Arg(0), flags.Arg(1))
	return 0
}

// configureSessionAuth applies the selected account policy once per session.
// MCP owns stdin and must never send a device prompt to a host's logs.
func configureSessionAuth(mode string, stderr io.Writer, allowDevice bool) (oauth2.TokenSource, string, int) {
	switch mode {
	case "none":
		return nil, "", 0
	case "device":
	case "":
		_, _ = fmt.Fprintln(stderr, "--auth cannot be empty.")
		return nil, "", 2
	default:
		_, _ = fmt.Fprintf(stderr, "Unsupported authentication mode %q. Use device or none.\n", mode)
		return nil, "", 2
	}

	store, err := authcache.NewAccountStore()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Locate authentication accounts - %v\n", err)
		return nil, "", 1
	}
	account, err := store.Default()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Select default account - %v\n", err)
		return nil, "", 1
	}
	firstLogin := account.Name == ""
	if firstLogin {
		if !allowDevice || !isInteractiveInput(os.Stdin) {
			_, _ = fmt.Fprintln(stderr, "No authentication account is configured. Run login ACCOUNT_NAME in an interactive terminal first.")
			return nil, "", 1
		}
		account.Name, err = promptAccountName(bufio.NewReader(os.Stdin), stderr, true)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Read account name - %v\n", err)
			return nil, "", 2
		}
		_, account.TokenPath, err = store.TokenPath(account.Name)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Validate account name - %v\n", err)
			return nil, "", 2
		}
	}

	expired := account.CacheExpired(time.Now())
	if expired {
		if !allowDevice {
			_, _ = fmt.Fprintln(stderr, "Default account cache reached its local max-age. Run login in a terminal before connecting.")
			return nil, "", 1
		}
		_, _ = fmt.Fprintln(stderr, "Default account cache reached its local max-age. Starting device authentication.")
	}
	source, err := authcache.NewWithOptions(account.TokenPath, stderr, authcache.Options{
		ForceDevice: firstLogin || expired,
		CachedOnly:  !allowDevice,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Configure authentication - %v\n", err)
		return nil, "", 1
	}
	if firstLogin {
		if _, err := source.Token(); err != nil {
			_, _ = fmt.Fprintf(stderr, "Authenticate account %q - %v\n", account.Name, err)
			return nil, "", 1
		}
		if err := store.Upsert(account.Name, 0, true); err != nil {
			_, _ = fmt.Fprintf(stderr, "Save account %q - %v\n", account.Name, err)
			return nil, "", 1
		}
	}
	return source, account.Name, 0
}

func runProxy(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	listen := flags.String("listen", "127.0.0.1:19132", "local Bedrock address")
	upstream := flags.String("upstream", "", "destination HOST:PORT or experience:NAME")
	packsOnly := flags.Bool("packs-only", false, "download and capture upstream resource packs without starting a local listener or spawning into the world")
	datagrams := flags.Bool("raknet-datagrams", false, "retain private RakNet UDP socket traffic including pre-authentication datagrams")
	capturePath := flags.String("capture", "", "exact capture directory")
	captureRoot := flags.String("capture-root", "captures", "parent for generated capture directories")
	authMode := flags.String("auth", "device", "upstream authentication mode - device (cached) or none")
	allowUnauthenticated := flags.Bool("allow-unauthenticated-client", false, "disable Xbox authentication for the connecting client")
	followTransfers := flags.Bool("follow-transfers", false, "rewrite server transfers to the local listener and follow subsequent hops")
	syncEachEvent := flags.Bool("sync-each-event", false, "sync new blobs and events on the asynchronous writer")
	maxDecompressed := flags.Int("max-decompressed-bytes", 64<<20, "downstream decompressed batch limit")
	binaryPreview := flags.Int("decoded-binary-preview", 32, "decoded binary preview bytes")
	maxCollection := flags.Int("max-decoded-items", 0, "decoded items per collection - zero keeps all")
	decryptResourcePacks := flags.Bool("decrypt-resource-packs", false, "derive decrypted resource pack artifacts when a supported content key is available")
	connectTimeout := flags.Duration("connect-timeout", 15*time.Minute, "deadline for each upstream login and resource-pack exchange")
	webViewer := flags.Bool("web-viewer", false, "open a live read-only capture viewer in the default browser")
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy run --upstream HOST:PORT|experience:NAME [options]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintf(stderr, "Unexpected positional arguments - %s\n", strings.Join(flags.Args(), " "))
		return 2
	}
	if *upstream == "" {
		_, _ = fmt.Fprintln(stderr, "--upstream is required.")
		return 2
	}
	if *connectTimeout <= 0 || *connectTimeout > 30*time.Minute {
		_, _ = fmt.Fprintln(stderr, "--connect-timeout must be positive and at most 30m.")
		return 2
	}
	if *packsOnly {
		listenSpecified := false
		flags.Visit(func(parsed *flag.Flag) {
			if parsed.Name == "listen" {
				listenSpecified = true
			}
		})
		if listenSpecified || *followTransfers || *allowUnauthenticated {
			_, _ = fmt.Fprintln(stderr, "--packs-only cannot be combined with --listen, --follow-transfers, or --allow-unauthenticated-client.")
			return 2
		}
	}
	tokenSource, accountName, code := configureSessionAuth(*authMode, stderr, true)
	if code != 0 {
		return code
	}
	if experience.IsSelector(*upstream) && tokenSource == nil {
		_, _ = fmt.Fprintln(stderr, "Experience targets require --auth device.")
		return 2
	}
	if accountName != "" {
		_, _ = fmt.Fprintf(stdout, "Using Microsoft account %q.\n", accountName)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	target, err := experience.Resolve(ctx, *upstream, tokenSource, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Resolve upstream - %v\n", err)
		return 1
	}
	if experience.IsSelector(*upstream) {
		_, _ = fmt.Fprintf(stdout, "Resolved experience %q using %s.\n", target.Name, target.Transport)
	}

	exactCapturePath := *capturePath
	if exactCapturePath == "" {
		var err error
		exactCapturePath, err = nextCapturePath(*captureRoot, time.Now())
		if err != nil {
			_ = target.Close()
			_, _ = fmt.Fprintf(stderr, "Choose capture path - %v\n", err)
			return 1
		}
	}
	limitations := captureLimitations(*followTransfers, *decryptResourcePacks)
	layers := []string{"bedrock_transport_payload", "bedrock_packet_payload"}
	if *datagrams {
		layers = append(layers, bedrock.DatagramLayer)
		limitations = append(limitations, bedrock.DatagramBoundary)
	} else {
		limitations = append(limitations, "Raw UDP datagrams and RakNet acknowledgement or retransmission frames are not captured")
	}
	if *packsOnly {
		limitations = append(limitations, "Packs-only mode closes after the upstream resource-pack exchange and does not request world spawn or capture gameplay and world state")
		limitations = append(limitations, "Packs-only login uses gophertunnel default client metadata and may receive a different resource-pack offer than a specific Minecraft client")
	}
	captureValues := map[string]string{
		"operation_mode":               "proxy",
		"account_name":                 accountName,
		"upstream_selector":            target.Selector,
		"upstream_address":             target.Address,
		"upstream_transport":           target.Transport,
		"upstream_name":                target.Name,
		"upstream_experience_id":       target.ExperienceID,
		"auth_mode":                    *authMode,
		"allow_unauthenticated_client": strconv.FormatBool(*allowUnauthenticated),
		"follow_transfers":             strconv.FormatBool(*followTransfers),
		"upstream_dial_timeout":        connectTimeout.String(),
		"protocol_id":                  strconv.FormatInt(int64(protocol.CurrentProtocol), 10),
		"game_version":                 protocol.CurrentVersion,
		"decrypt_resource_packs":       strconv.FormatBool(*decryptResourcePacks),
		"web_viewer":                   strconv.FormatBool(*webViewer),
		"automatic_artifacts":          artifacts.Schema,
	}
	if *packsOnly {
		captureValues["operation_mode"] = "packs_only"
		captureValues["client_metadata_source"] = "gophertunnel_default"
	} else {
		captureValues["listen_address"] = *listen
	}
	recorder, err := capture.New(exactCapturePath, capture.Options{
		GeneratorName: "bedrock-debug-proxy",
		Version:       buildinfo.Version,
		Commit:        buildinfo.Commit,
		SyncEachEvent: *syncEachEvent,
		RawLayers:     layers,
		Values:        captureValues,
		Limitations:   limitations,
	})
	if err != nil {
		_ = target.Close()
		_, _ = fmt.Fprintf(stderr, "Create capture - %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Capture directory %s\n", recorder.Root())
	var liveCaptureViewer *viewer.Viewer
	var liveViewerServer *viewer.LocalServer
	if *webViewer {
		liveCaptureViewer, err = viewer.OpenLive(recorder.Root(), viewer.Options{ExternalVerification: true})
		if err != nil {
			_ = target.Close()
			_ = recorder.Close("failed", err)
			_, _ = fmt.Fprintf(stderr, "Open live capture viewer - %v\n", err)
			return 1
		}
		liveViewerServer, err = viewer.StartLocal(liveCaptureViewer)
		if err != nil {
			_ = target.Close()
			_ = recorder.Close("failed", err)
			_, _ = fmt.Fprintf(stderr, "Start live capture viewer - %v\n", err)
			return 1
		}
		defer func() {
			shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := liveViewerServer.Close(shutdownContext); err != nil {
				_, _ = fmt.Fprintf(stderr, "Stop live capture viewer - %v\n", err)
			}
		}()
		_, _ = fmt.Fprintf(stdout, "Live capture viewer %s\n", liveViewerServer.URL)
		_, _ = fmt.Fprintln(stdout, "The viewer follows complete capture events and does not run on the packet forwarding path.")
		if err := viewer.OpenBrowser(liveViewerServer.URL); err != nil {
			_, _ = fmt.Fprintf(stderr, "Open browser - %v. Open the printed URL manually.\n", err)
		}
	}

	tap := bedrock.NewDatagramCapture(recorder, *datagrams)
	runner, err := proxy.New(proxy.Config{
		Datagrams:                  tap,
		ListenAddress:              *listen,
		PacksOnly:                  *packsOnly,
		UpstreamAddress:            target.Address,
		UpstreamNetwork:            target.Network,
		AllowUnauthenticatedClient: *allowUnauthenticated,
		FollowTransfers:            *followTransfers,
		TokenSource:                target.TokenSource,
		Recorder:                   recorder,
		Output:                     stdout,
		MaxDecompressedBytes:       *maxDecompressed,
		DecodedBinaryPreviewBytes:  *binaryPreview,
		MaxDecodedCollectionItems:  *maxCollection,
		DecryptResourcePacks:       *decryptResourcePacks,
		UpstreamDialTimeout:        *connectTimeout,
	})
	if err != nil {
		err = errors.Join(err, target.Close())
		_ = recorder.Close("failed", err)
		_, _ = fmt.Fprintf(stderr, "Configure proxy - %v\n", err)
		return 2
	}
	views, err := artifacts.Start(recorder.Root(), protocol.CurrentProtocol, func() {
		_, _ = fmt.Fprintln(stderr, "Automatic artifact output encountered an error. The original capture is unchanged. See artifacts/status.json and artifacts/errors.jsonl.")
		_ = recorder.AddLimitation("Automatic artifact output encountered an error. Inspect artifacts/status.json and artifacts/errors.jsonl. Original capture evidence is retained.")
	})
	if err != nil {
		_ = target.Close()
		_ = recorder.Close("failed", err)
		_, _ = fmt.Fprintf(stderr, "Create automatic artifact folders - %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Automatic artifact folders %s\n", filepath.Join(recorder.Root(), "artifacts"))
	var runErr error
	if *packsOnly {
		runErr = runner.RunPacksOnly(ctx)
		_, _ = fmt.Fprintln(stdout, "Pack-only session stopped. Closing network connections...")
	} else {
		runErr = runner.Run(ctx)
		_, _ = fmt.Fprintln(stdout, "Proxy forwarding stopped. Closing network connections...")
	}
	runErr = errors.Join(runErr, target.Close(), tap.Stop())
	status := "closed"
	if runErr != nil {
		status = "failed"
	}
	_, _ = fmt.Fprintln(stdout, "Closing capture recorder...")
	closeErr := recorder.Close(status, runErr)
	if closeErr != nil {
		runErr = errors.Join(runErr, closeErr)
	}
	_, _ = fmt.Fprintln(stdout, "Capture recorder closed. Finishing automatic artifact folders...")
	artifactStatus, artifactErr := views.Finish()
	runErr = errors.Join(runErr, artifactErr)
	if liveCaptureViewer != nil {
		liveCaptureViewer.BeginVerification()
	}
	_, _ = fmt.Fprintf(stdout, "Automatic artifacts %s through event %d. Verifying capture...\n", artifactStatus.State, artifactStatus.LastSequence)
	verification, verifyErr := capture.VerifyWithProgress(recorder.Root(), func(progress capture.VerificationProgress) {
		writeVerificationProgress(stdout, progress)
		if liveCaptureViewer != nil {
			liveCaptureViewer.UpdateVerificationProgress(progress)
		}
	})
	if liveCaptureViewer != nil {
		liveCaptureViewer.CompleteVerification(verification, verifyErr)
	}
	if verifyErr != nil {
		runErr = errors.Join(runErr, verifyErr)
	} else if len(verification.Issues) != 0 {
		runErr = errors.Join(runErr, fmt.Errorf("capture verification found %d issue(s)", len(verification.Issues)))
		for _, issue := range verification.Issues {
			_, _ = fmt.Fprintf(stderr, "Capture issue - %s\n", issue)
		}
	}
	_, _ = fmt.Fprintln(stdout, "Capture verification complete.")
	if runErr != nil {
		if *packsOnly {
			_, _ = fmt.Fprintf(stderr, "Pack-only session stopped with an error - %v\n", runErr)
		} else {
			_, _ = fmt.Fprintf(stderr, "Proxy stopped with an error - %v\n", runErr)
		}
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Capture verified with %d events and %d blobs.\n", verification.Events, verification.Blobs)
	return 0
}

func captureLimitations(followTransfers, decryptResourcePacks bool) []string {
	limitations := []string{
		"Upstream resource-pack offer metadata is preserved. The proxy replaces URL entries with locally served archives and records retrieval failures.",
		"Early transport payloads may not expose compression or encryption state before the connection object is available.",
	}
	if followTransfers {
		limitations = append(limitations, "Transfer following is enabled. The proxy rewrites server Transfer packets to the local listener and captures each subsequent hop in the same session.")
	} else {
		limitations = append(limitations, "Transfer packets are recorded but automatic hop following is disabled.")
	}
	if decryptResourcePacks {
		limitations = append(limitations, "Resource pack decryption supports only the documented AES-256-CFB8 contents format. The capture retains unsupported variants and records the decryption error.")
	} else {
		limitations = append(limitations, "Encrypted resource pack archives and content keys are stored. Decryption was not requested.")
	}
	return limitations
}

func runVerify(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy verify CAPTURE_DIRECTORY")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	result, err := capture.VerifyWithProgress(flags.Arg(0), func(progress capture.VerificationProgress) {
		writeVerificationProgress(stderr, progress)
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Verify capture - %v\n", err)
		return 1
	}
	output := struct {
		CaptureID string   `json:"capture_id"`
		Status    string   `json:"status"`
		Events    uint64   `json:"events"`
		Blobs     uint64   `json:"blobs"`
		Issues    []string `json:"issues"`
	}{
		CaptureID: result.Manifest.CaptureID,
		Status:    result.Manifest.Status,
		Events:    result.Events,
		Blobs:     result.Blobs,
		Issues:    result.Issues,
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(output); err != nil {
		_, _ = fmt.Fprintf(stderr, "Write verification result - %v\n", err)
		return 1
	}
	if len(result.Issues) != 0 {
		return 1
	}
	return 0
}

func writeVerificationProgress(writer io.Writer, progress capture.VerificationProgress) {
	if progress.Phase == "events" {
		_, _ = fmt.Fprintf(writer, "Verification progress - scanned %d events, verified %d blobs, last sequence %d.\n", progress.Events, progress.Blobs, progress.LastSequence)
		return
	}
	_, _ = fmt.Fprintf(writer, "Verification progress - phase %s, scanned %d events, verified %d blobs.\n", progress.Phase, progress.Events, progress.Blobs)
}

func runView(args []string, stdout, stderr io.Writer) int {
	if slices.Equal(args, []string{"--help"}) || slices.Equal(args, []string{"-h"}) {
		printCommandHelp(stdout, "view")
		return 0
	}
	flags := flag.NewFlagSet("view", flag.ContinueOnError)
	flags.SetOutput(stderr)
	noOpen := flags.Bool("no-open", false, "do not open the viewer in the default browser")
	live := flags.Bool("live", false, "follow a capture that may still be open")
	flags.Usage = func() {
		printCommandHelp(stderr, "view")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	var captureViewer *viewer.Viewer
	var err error
	if *live {
		_, _ = fmt.Fprintln(stdout, "Indexing complete events and following the capture...")
		captureViewer, err = viewer.OpenLive(flags.Arg(0), viewer.Options{})
	} else {
		_, _ = fmt.Fprintln(stdout, "Verifying and indexing the closed capture...")
		captureViewer, err = viewer.Open(flags.Arg(0), viewer.Options{})
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Open capture viewer - %v\n", err)
		return 1
	}
	server, err := viewer.StartLocal(captureViewer)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Start capture viewer - %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Capture viewer %s\n", server.URL)
	_, _ = fmt.Fprintln(stdout, "The viewer is read-only and bound to this computer. Press Ctrl+C to stop it.")
	if !*noOpen {
		if err := viewer.OpenBrowser(server.URL); err != nil {
			_, _ = fmt.Fprintf(stderr, "Open browser - %v. Open the printed URL manually.\n", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case <-server.Done():
		err := server.Err()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Capture viewer stopped with an error - %v\n", err)
			return 1
		}
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := server.Close(shutdownContext)
		cancel()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Stop capture viewer - %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintln(stdout, "Capture viewer stopped.")
	return 0
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy analyze CAPTURE_DIRECTORY")
		return 2
	}
	summary, err := analysis.Analyze(args[0])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Analyze capture - %v\n", err)
		return 1
	}
	if err := writeJSON(stdout, summary); err != nil {
		_, _ = fmt.Fprintf(stderr, "Write analysis - %v\n", err)
		return 1
	}
	if len(summary.VerificationIssues) != 0 {
		return 1
	}
	return 0
}

func runExplain(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy explain CAPTURE_DIRECTORY")
		return 2
	}
	summary, err := analysis.Analyze(args[0])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Explain capture - %v\n", err)
		return 1
	}
	if _, err := io.WriteString(stdout, analysis.Explain(summary)); err != nil {
		_, _ = fmt.Fprintf(stderr, "Write explanation - %v\n", err)
		return 1
	}
	if len(summary.VerificationIssues) != 0 {
		return 1
	}
	return 0
}

func runImport(args []string, stdout, stderr io.Writer) int {
	if slices.Equal(args, []string{"--help"}) || slices.Equal(args, []string{"-h"}) {
		printCommandHelp(stdout, "import")
		return 0
	}
	if len(args) != 3 || (args[0] != "proxypass" && args[0] != "pcap2") {
		printCommandHelp(stderr, "import")
		return 2
	}
	_, _ = fmt.Fprintln(stderr, "The new capture retains the full private input, including any identifiers, keys and embedded assets.")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result, err := captureimport.Import(ctx, args[0], args[1], args[2])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Import capture - %v\n", err)
		return 1
	}
	if err := writeJSON(stdout, result); err != nil {
		_, _ = fmt.Fprintf(stderr, "Write import result - %v\n", err)
		return 1
	}
	return 0
}

func runExport(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		_, _ = fmt.Fprintln(stderr, "Usage - bedrock-debug-proxy export CAPTURE_DIRECTORY OUTPUT.bdpcap")
		return 2
	}
	result, err := capturearchive.Export(args[0], args[1])
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Export capture - %v\n", err)
		return 1
	}
	if result.ContainsImportedSource {
		_, _ = fmt.Fprintln(stderr, "Warning - this export includes the entire imported file, which may contain private identifiers, keys and third-party assets.")
	}
	if result.ContainsDecryptedResourcePacks {
		_, _ = fmt.Fprintln(stderr, "Warning - this local export contains decrypted resource-pack assets and keys whose ownership and redistribution rights are not granted by the BedrockDebugProxy license.")
	}
	if err := writeJSON(stdout, result); err != nil {
		_, _ = fmt.Fprintf(stderr, "Write export result - %v\n", err)
		return 1
	}
	return 0
}

func writeJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func validDirectionFilter(value string) bool {
	switch capture.Direction(value) {
	case "", capture.DirectionClientToServer, capture.DirectionServerToClient, capture.DirectionInternal, capture.DirectionUnknown:
		return true
	default:
		return false
	}
}

func nextCapturePath(root string, now time.Time) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("capture root is empty")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", fmt.Errorf("create capture root: %w", err)
	}
	base := "session-" + now.UTC().Format("20060102T150405Z")
	for attempt := 0; attempt < 1000; attempt++ {
		name := base
		if attempt != 0 {
			name += "-" + strconv.Itoa(attempt)
		}
		candidate := filepath.Join(root, name)
		_, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", fmt.Errorf("inspect candidate %s: %w", candidate, err)
		}
	}
	return "", errors.New("capture path attempts exhausted")
}

func printUsage(writer io.Writer) {
	_, _ = fmt.Fprintln(writer, "BedrockDebugProxy")
	_, _ = fmt.Fprintln(writer)
	_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy <command> [arguments]")
	_, _ = fmt.Fprintln(writer)
	_, _ = fmt.Fprintln(writer, "Proxy")
	_, _ = fmt.Fprintln(writer, "  run --upstream HOST:PORT|experience:NAME [options]  Start the observation proxy or capture packs only")
	_, _ = fmt.Fprintln(writer, "  golem --data DIRECTORY [--request JSON | --input FILE]  Simulate players and automate server-side tests")
	_, _ = fmt.Fprintln(writer, "  golem mcp --capture DIRECTORY | --server TARGET | --data DIRECTORY  Inspect packets or control Golem over MCP stdio")
	_, _ = fmt.Fprintln(writer, "  golem network --server HOST:PORT|experience:NAME [options]  Control a Bedrock client interactively or from a scenario file")
	_, _ = fmt.Fprintln(writer, "    --raknet-datagrams                                  Capture private UDP payloads with run or golem network --capture")
	_, _ = fmt.Fprintln(writer, "    --sync-each-event                                   Sync new blobs and events on the asynchronous writer during run")
	_, _ = fmt.Fprintln(writer)
	_, _ = fmt.Fprintln(writer, "Authentication accounts")
	_, _ = fmt.Fprintln(writer, "  login [--max-age 7d] [ACCOUNT_NAME]                 Add or reauthenticate an account")
	_, _ = fmt.Fprintln(writer, "  accounts                                             Show accounts, cache age limits and default")
	_, _ = fmt.Fprintln(writer, "  use ACCOUNT_NAME                                     Select the default account for proxy and Golem connections")
	_, _ = fmt.Fprintln(writer, "  rename OLD_ACCOUNT NEW_ACCOUNT                       Rename a local cache")
	_, _ = fmt.Fprintln(writer, "  logout [ACCOUNT_NAME]                                Remove a local cache")
	_, _ = fmt.Fprintln(writer, "  login --max-age sets the local limit for run, golem network and golem mcp --server. Use whole seconds, such as 7d or 168h, or 0 for no limit.")
	_, _ = fmt.Fprintln(writer)
	_, _ = fmt.Fprintln(writer, "Capture inspection")
	_, _ = fmt.Fprintln(writer, "  import (proxypass|pcap2) INPUT NEW_DIRECTORY         Preserve a local packet file as a new private capture")
	_, _ = fmt.Fprintln(writer, "  view [--live] [--no-open] CAPTURE_DIRECTORY         Open the web viewer")
	_, _ = fmt.Fprintln(writer, "  verify CAPTURE_DIRECTORY                              Check file integrity independently of session success")
	_, _ = fmt.Fprintln(writer, "  inspect [filters] CAPTURE_DIRECTORY [MORE_CAPTURES...]  Filter events, search blobs, export csv, raw, pcapng, stats, fields (including nested offsets), frames, world (blocks, entities, inventory, equipment, attributes, effects, links, transactions, custom blocks, biomes and NBT, optional --block-palette), mcworld (overlay captures in argument order) or maps. Check summary issues for frames and world.")
	_, _ = fmt.Fprintln(writer, "    --display-filter EXPR                               Combine comparisons with and, or, not and parentheses")
	_, _ = fmt.Fprintln(writer, "                                                        Select --sequences or hide --exclude-ids and --exclude-connection")
	_, _ = fmt.Fprintln(writer, "  analyze CAPTURE_DIRECTORY                             Summarize captured behavior")
	_, _ = fmt.Fprintln(writer, "  explain CAPTURE_DIRECTORY                             Explain capture findings")
	_, _ = fmt.Fprintln(writer, "  export CAPTURE_DIRECTORY OUTPUT.bdpcap               Export a portable capture")
	_, _ = fmt.Fprintln(writer)
	_, _ = fmt.Fprintln(writer, "Information")
	_, _ = fmt.Fprintln(writer, "  help [COMMAND]                                       Show command help")
	_, _ = fmt.Fprintln(writer, "  version                                              Show build and protocol version")
	_, _ = fmt.Fprintln(writer)
	_, _ = fmt.Fprintln(writer, "Run 'bedrock-debug-proxy help COMMAND' for details.")
}

func printCommandHelp(writer io.Writer, command string) bool {
	switch command {
	case "golem":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy golem --data DIRECTORY [--request JSON | --input FILE] [--timeout 30s]")
		_, _ = fmt.Fprintln(writer, "Simulate players and test server behavior on a disposable server that supports both Golem and GolemAgent. Set DIRECTORY to GolemAgent's plugin data folder.")
		_, _ = fmt.Fprintln(writer, "Input defaults to JSON Lines on stdin. Output is one JSON response per request. Execution stops on the first failure. Exit codes are 0 success, 1 runtime/assertion failure, 2 invalid input.")
		_, _ = fmt.Fprintln(writer, "Send {\"op\":\"capabilities\"} to discover actions. The timeout applies to each request and must be positive and at most 10m.")
		_, _ = fmt.Fprintln(writer, "Keep stdin open to choose each next request after reading a response. move returns immediately, state observes progress, and stop cancels movement. Direct actions pause autonomy. personality and autonomy configure seeded behaviour.")
		_, _ = fmt.Fprintln(writer, "Players persist until reset or server shutdown. These are server-side simulations, not network captures or retail-client validation. See docs/golem.md for installation, actions, events, assertions, and trusted PHP scripts.")
		_, _ = fmt.Fprintln(writer, "For MCP over stdio see help golem mcp. For direct connections see help golem network.")
	case "golem mcp", "golem-mcp":
		printGolemMCPHelp(writer)
	case "golem network", "golem-network":
		_, _ = fmt.Fprintln(writer, "--raknet-datagrams requires --capture and retains private UDP socket traffic including pre-authentication bytes.")
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy golem network --server HOST:PORT|experience:NAME [options]")
		_, _ = fmt.Fprintln(writer, "Join a Bedrock server through the Go protocol client, complete resource packs and spawn, then read JSON Lines interactively from stdin or from a scenario file.")
		_, _ = fmt.Fprintln(writer, "The network client records forms, text, transfers, packet counts, and bounded errors. --follow-transfers is enabled by default and preserves RakNet source identity when possible.")
		_, _ = fmt.Fprintln(writer, "Device authentication honors the selected account's --max-age. Use --capture to record raw and decoded packets. Add --decrypt-resource-packs for supported plaintext pack artifacts. Add --validation-report and --server-label to generate a bedrockdebugproxy.validation.v1 report after the session.")
		_, _ = fmt.Fprintln(writer, "For release validation, quit immediately after spawn. The network report is supplemental. The closed capture must pass all automatic and review checks.")
		_, _ = fmt.Fprintln(writer, "Scenario operations are wait_form, current_form, select_form, submit_form, use_item, chat, wait, stability, observe, report, and quit. See docs/golem-network.md.")
	case "run":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy run --upstream HOST:PORT|experience:NAME [options]")
		_, _ = fmt.Fprintln(writer, "--raknet-datagrams retains private UDP socket traffic including pre-authentication bytes.")
		_, _ = fmt.Fprintln(writer, "Run the observation proxy or capture upstream resource packs into a canonical capture. Device authentication honors the selected account's --max-age.")
		_, _ = fmt.Fprintln(writer, "--sync-each-event syncs new blobs and events on the asynchronous writer. Forwarding does not wait for each disk sync.")
		_, _ = fmt.Fprintln(writer, "Common options - --listen ADDRESS, --auth device|none, --web-viewer, --follow-transfers, --packs-only")
		_, _ = fmt.Fprintln(writer, "--packs-only completes the upstream resource-pack exchange, records the archives, and closes without a local listener or world spawn.")
		_, _ = fmt.Fprintln(writer, "Do not combine --packs-only with --listen, --follow-transfers, or --allow-unauthenticated-client.")
		_, _ = fmt.Fprintln(writer, "Use --help on this command's flag set for the complete option list.")
	case "login":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy login [--max-age 7d] [ACCOUNT_NAME]")
		_, _ = fmt.Fprintln(writer, "Add or reauthenticate a local Microsoft account cache. The age limit applies to run, golem network and golem mcp --server.")
		_, _ = fmt.Fprintln(writer, "The first interactive login requires a non-empty account name. Enter selects the default only after an account exists.")
		_, _ = fmt.Fprintln(writer, "--max-age accepts a positive duration in whole seconds, such as 7d or 168h. Use 0 or none for no local limit.")
	case "accounts":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy accounts")
		_, _ = fmt.Fprintln(writer, "Show local account labels, cache state, configured --max-age limits, expiry times and the selected default.")
	case "use":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy use ACCOUNT_NAME")
		_, _ = fmt.Fprintln(writer, "Select the default account for --auth device in run, golem network and golem mcp --server.")
	case "rename":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy rename OLD_ACCOUNT NEW_ACCOUNT")
		_, _ = fmt.Fprintln(writer, "Move a local cache to a new label without reauthenticating or overwriting another cache.")
	case "logout":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy logout [ACCOUNT_NAME]")
		_, _ = fmt.Fprintln(writer, "Remove one local authentication cache. This does not sign out Microsoft elsewhere.")
	case "view":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy view [--live] [--no-open] CAPTURE_DIRECTORY")
		_, _ = fmt.Fprintln(writer, "Verify and inspect a closed capture in the local read-only viewer.")
		_, _ = fmt.Fprintln(writer, "Use --live to follow an open capture and verify it when it closes.")
		_, _ = fmt.Fprintln(writer, "Use --no-open to print the private local URL without opening a browser.")
		_, _ = fmt.Fprintln(writer, "Open Session for diagnostics or Keyboard shortcuts for navigation help.")
	case "verify":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy verify CAPTURE_DIRECTORY")
		_, _ = fmt.Fprintln(writer, "Check capture files, hashes, and event ordering. A failed session can pass verification.")
	case "inspect":
		inspectFlags(writer, &inspectOptions{}).Usage()
	case "import":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy import (proxypass|pcap2) INPUT NEW_DIRECTORY")
		_, _ = fmt.Fprintln(writer, "Read ProxyPass v1 JSON Lines or bedrocktool BTCP v4/v5. The parent directory must exist.")
		_, _ = fmt.Fprintln(writer, "Preserves the entire sensitive input and packet bodies. Does not unpack caches or replay packets.")
		_, _ = fmt.Fprintln(writer, "Limits are 16 GiB per file and expanded packet total, 16 MiB per record and 2000000 packets.")
	case "analyze":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy analyze CAPTURE_DIRECTORY")
		_, _ = fmt.Fprintln(writer, "Summarize packets, flows, errors, timing, and observed limitations.")
	case "explain":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy explain CAPTURE_DIRECTORY")
		_, _ = fmt.Fprintln(writer, "Explain capture findings with confirmed, inferred, and unknown evidence.")
	case "export":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy export CAPTURE_DIRECTORY OUTPUT.bdpcap")
		_, _ = fmt.Fprintln(writer, "Archive a verified capture after recording ends. Failed sessions are eligible.")
		_, _ = fmt.Fprintln(writer, "An imported capture includes the complete private source file.")
	case "version":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy version")
		_, _ = fmt.Fprintln(writer, "Show the build revision and Bedrock protocol version.")
	case "help":
		_, _ = fmt.Fprintln(writer, "Usage - bedrock-debug-proxy help [COMMAND]")
		_, _ = fmt.Fprintln(writer, "Show the grouped command list or details for one command.")
	default:
		return false
	}
	return true
}

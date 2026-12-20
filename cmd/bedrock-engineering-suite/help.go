package main

import (
	"errors"
	"flag"
	"io"
	"strings"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/terminal"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

func printUsage(w io.Writer) {
	c := terminal.New(w)
	c.Title("Bedrock Engineering Suite", "Minecraft Bedrock "+protocol.CurrentVersion+" traffic capture and analysis")
	c.Usage("bedrock-engineering-suite COMMAND [arguments]")
	c.Section("Proxy and automation")
	c.Row("run", "Start the observation proxy or capture packs only")
	c.Row("golem", "Simulate players on a disposable server")
	c.Row("golem network", "Connect a Bedrock client and run JSON Lines scenarios")
	c.Row("golem mcp", "Query packets or control Golem over MCP stdio")
	c.Section("Authentication accounts")
	c.Row("login", "Add or refresh an account. Set --max-age in whole seconds")
	c.Row("accounts", "Show the default account, cache state and expiry")
	c.Row("use", "Select the default account for the proxy and Golem")
	c.Row("rename", "Change a local account label")
	c.Row("logout", "Remove a local authentication cache")
	c.Section("Capture inspection")
	c.Row("view", "Open a read-only browser viewer for a closed or live capture")
	c.Row("verify", "Check event order, counts and blob hashes")
	c.Row("inspect", "Filter events, trace fields and export observations")
	c.Row("analyze", "Summarize traffic and findings as JSON")
	c.Row("explain", "Read the evidence and limitations in Markdown")
	c.Row("import", "Convert ProxyPass or BTCP packet files into a new capture")
	c.Row("export", "Package a verified capture as a private .bdpcap archive")
	c.Section("Information")
	c.Row("version", "Show the build and Bedrock protocol")
	c.Row("help [COMMAND]", "Show command options. COMMAND --help works too")
	c.Section("Command syntax")
	c.Text("bedrock-engineering-suite run --upstream HOST:PORT --web-viewer")
	c.Text("bedrock-engineering-suite view CAPTURE_DIRECTORY")
	c.Text("bedrock-engineering-suite import (proxypass|pcap2) INPUT NEW_DIRECTORY")
	c.Text("bedrock-engineering-suite help inspect")
	c.Section("Capture options")
	c.Text("Use --sync-each-event for disk sync on the asynchronous writer.")
	c.Text("Use --raknet-datagrams to keep private UDP traffic in a capture.")
	c.Section("Inspection")
	c.Row("Select", "Use --display-filter or --sequences. Hide traffic with --exclude-ids or --exclude-connection.")
	c.Row("Inspect", "Read stats, fields with nested offsets, frames and maps. Export pcapng for packet analysis.")
	c.Row("Reconstruct", "Use world for blocks and biomes. Use mcworld with --block-palette and optional MORE_CAPTURES to overlay in order.")
	c.Text("Check summary issues before using reconstructed world data.")
	c.Text("Review entities, inventory, equipment, attributes, effects, links, transactions and custom block states.")
}

func runHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	if len(args) > 1 && (len(args) != 2 || args[0] != "golem") {
		terminal.Log(stderr, "ERROR", "Use bedrock-engineering-suite help [COMMAND].")
		return 2
	}
	name := strings.Join(args, " ")
	switch name {
	case "golem-network":
		name = "golem network"
	case "golem-mcp":
		name = "golem mcp"
	}
	// Only dispatch known help paths. Never interpret a help argument as a flag.
	switch name {
	case "run", "login", "accounts", "use", "rename", "logout", "golem", "golem network", "golem mcp", "view", "inspect", "verify", "import", "export", "analyze", "explain", "version", "help":
		return run(append(strings.Fields(name), "--help"), stdout, stderr)
	default:
		terminal.Log(stderr, "ERROR", "Unknown command %q.", name)
		printUsage(stderr)
		return 2
	}
}

func parseOptions(flags *flag.FlagSet, args []string, stdout, stderr io.Writer) (code int, done bool) {
	err := terminal.Parse(flags, args)
	if errors.Is(err, flag.ErrHelp) {
		commandGuide(stdout, flags.Name(), flags)
		return 0, true
	}
	if err != nil {
		return usageError(stderr, flags.Name(), err.Error()), true
	}
	return 0, false
}

func usageError(w io.Writer, name, reason string) int {
	terminal.Log(w, "ERROR", "%s", reason)
	terminal.Log(w, "HELP", "Run bedrock-engineering-suite help %s", name)
	return 2
}

func commandGuide(w io.Writer, name string, flags *flag.FlagSet) {
	c := terminal.New(w)
	usage := func(args string) {
		c.Usage("bedrock-engineering-suite " + name + " " + args)
	}
	switch name {
	case "run":
		usage("--upstream HOST:PORT|experience:NAME [options]")
		c.Text("Capture Bedrock traffic through the proxy. Device login uses the default account and honors --max-age.")
		c.Text("Press Ctrl+C once to stop forwarding. Wait for verification before closing the terminal.")
		c.Section("Capture modes")
		c.Text("Use --packs-only without a local listener or world spawn.")
		c.Text("Omit --listen, --follow-transfers and --allow-unauthenticated-client in this mode.")
		c.Text("The asynchronous writer handles --sync-each-event without blocking on each disk sync.")
	case "golem":
		usage("--data DIRECTORY [--request JSON | --input FILE] [options]")
		c.Text("Simulate players and test server behavior on a disposable server.")
		c.Text("Install Golem and GolemAgent. Use the GolemAgent plugin data directory.")
		c.Section("Requests")
		c.Text(`Send {"op":"capabilities"} to discover actions. Use one JSON request per line and read one response per request.`)
		c.Text("Use move to start, state to check progress and stop to cancel movement. Direct actions pause autonomy. Set personality and autonomy for seeded simulation.")
		c.Text("Keep stdin open for interactive use. Players persist until reset or server shutdown. See docs/golem.md for actions and trusted PHP scripts.")
		c.Text("The first failure stops execution. Exit codes are 0 for success, 1 for runtime or assertion failure and 2 for invalid input.")
		c.Text("See help golem network for connections or help golem mcp for MCP stdio.")
	case "golem network":
		usage("--server HOST:PORT|experience:NAME [options]")
		c.Text("Connect the Go client, exchange packs and spawn. Device login honors --max-age. Read JSON Lines from stdin or a scenario file.")
		c.Section("Scenarios")
		c.Text("Use wait_form, current_form, select_form, submit_form, use_item, chat, wait, stability, observe, report or quit. See docs/golem-network.md.")
		c.Text("For release validation, quit immediately after spawn. Use --capture and --server-label with --validation-report. The network report is supplemental. The closed capture must pass all automatic and review checks.")
	case "golem mcp":
		usage("MODE [options]")
		c.Text("Serve MCP over stdio. Choose one mode. See docs/golem-mcp.md for setup and privacy.")
		c.Section("Modes")
		c.Row("--capture DIR", "Read an existing capture. Use packet_info, packet_find, packet_get, packet_failures and packet_wait.")
		c.Row("--server TARGET", "Allow connect_server for one new session. TARGET accepts HOST:PORT or experience:NAME. Choose --capture or --capture-root.")
		c.Row("--data DIR", "Simulate players through a trusted GolemAgent mailbox.")
		c.Section("Access")
		c.Text("Packet queries return metadata by default. Only enable --packet-data for a trusted host.")
		c.Text("Device mode requires a cached account within its local --max-age. Run login in a terminal if needed. Use --auth none for offline servers.")
		c.Text("The maximum tool timeout is 10m. The connection timeout allows up to 30m.")
	case "inspect":
		usage("[filters] CAPTURE_DIRECTORY [MORE_CAPTURES...]")
		c.Text("Combine filters with AND. Only mcworld accepts multiple captures and overlays them in argument order.")
		c.Section("Formats")
		c.Row("jsonl, summary", "Full events or compact metadata as JSON Lines")
		c.Row("text, csv", "Readable rows or tabular data")
		c.Row("stats, fields", "Traffic counts or wire fields with nested offsets")
		c.Row("frames, maps", "Reassembled RakNet messages or map updates with PNG coverage")
		c.Row("world, mcworld", "Observed blocks, biomes, NBT and custom states or a Bedrock ZIP save. Use --block-palette for mcworld.")
		c.Row("raw", "Blob bytes for one --sequence")
		c.Row("pcapng", "Set --kind to packet.raw, transport.payload or transport.datagram")
		c.Section("Reconstruction")
		c.Text("Check summary issues for frames and world.")
		c.Text("Review entities, inventory, equipment, attributes, effects, links, transactions and custom block states where captured.")
		c.Section("Binary output")
		c.Text("Use a verified capture with status closed or failed. Redirect to a binary-safe destination and discard output on failure.")
	case "login":
		usage("[--max-age 7d] [ACCOUNT_NAME]")
		c.Text("Add or refresh a Microsoft account. Enter a label on first login. Press Enter to use an existing default.")
		c.Text("Set --max-age in whole seconds. The cache limit applies to run, golem network and golem mcp --server. Use 0 or none for no local limit.")
	case "accounts":
		usage("")
		c.Text("Show the selected account, cache state, configured --max-age and expiry times.")
	case "use":
		usage("ACCOUNT_NAME")
		c.Text("Set the default for --auth device.")
		c.Text("Used by run, golem network and golem mcp --server.")
	case "rename":
		usage("OLD_ACCOUNT NEW_ACCOUNT")
		c.Text("Move the local cache to a new label without overwriting an existing account.")
	case "logout":
		usage("[ACCOUNT_NAME]")
		c.Text("Remove the local cache for the named or default account. Other Microsoft sessions stay signed in.")
	case "view":
		usage("[--live] [--no-open] CAPTURE_DIRECTORY")
		c.Text("Verify and inspect a closed capture in the local read-only viewer. Open Session for diagnostics or Keyboard shortcuts for navigation help.")
	case "verify":
		usage("CAPTURE_DIRECTORY")
		c.Text("Check capture files, hashes and event ordering.")
		c.Text("A failed session can pass verification. Results go to stdout as JSON and progress goes to stderr.")
	case "import":
		usage("(proxypass|pcap2) INPUT NEW_DIRECTORY")
		c.Text("Read ProxyPass v1 JSON Lines or bedrocktool BTCP v4/v5. The parent directory must exist.")
		c.Text("The new capture preserves the entire private input and packet bodies. Limits are 16 GiB per file and expanded packet total, 16 MiB per record and 2000000 packets.")
	case "analyze":
		usage("CAPTURE_DIRECTORY")
		c.Text("Write a JSON summary of packets, flows, errors, timing and limitations.")
	case "explain":
		usage("CAPTURE_DIRECTORY")
		c.Text("Explain confirmed, inferred and unknown findings in Markdown.")
	case "export":
		usage("CAPTURE_DIRECTORY OUTPUT.bdpcap")
		c.Text("Archive a verified capture after recording ends. Failed sessions are eligible. Imported captures include the complete private source file.")
	case "version":
		usage("")
		c.Text("Show the build revision and Bedrock protocol version.")
	case "help":
		usage("[COMMAND]")
		c.Text("Show the command list or details for one command. Try help golem network.")
	}
	switch name {
	case "run":
		c.Options(flags,
			terminal.Group{Title: "Connection", Flags: "upstream listen auth connect-timeout follow-transfers allow-unauthenticated-client"},
			terminal.Group{Title: "Capture", Flags: "capture capture-root web-viewer packs-only decrypt-resource-packs raknet-datagrams sync-each-event"},
			terminal.Group{Title: "Decoding limits", Flags: "max-decompressed-bytes max-decoded-items decoded-binary-preview"})
	case "inspect":
		c.Options(flags,
			terminal.Group{Title: "Output", Flags: "format limit interval block-palette"},
			terminal.Group{Title: "Event filters", Flags: "display-filter kind packet packet-id direction channel stage decode-status connection hop"},
			terminal.Group{Title: "Sequence and time", Flags: "sequence sequences parent-sequence from-sequence to-sequence since until"},
			terminal.Group{Title: "Payload and fields", Flags: "field contains-text contains-hex min-bytes max-bytes"},
			terminal.Group{Title: "Exclusions", Flags: "exclude-ids exclude-packet exclude-connection"})
	case "golem network":
		c.Options(flags,
			terminal.Group{Title: "Connection", Flags: "server upstream auth name connect-timeout follow-transfers max-hops"},
			terminal.Group{Title: "Scenario and capture", Flags: "input timeout capture decrypt-resource-packs raknet-datagrams report"},
			terminal.Group{Title: "Validation", Flags: "validation-report server-label validation-result validation-check"})
	case "golem mcp":
		c.Options(flags,
			terminal.Group{Title: "Mode and storage", Flags: "capture server data capture-root"},
			terminal.Group{Title: "Access and timeouts", Flags: "packet-data timeout"},
			terminal.Group{Title: "Server connection", Flags: "auth name connect-timeout follow-transfers"})
	default:
		if flags != nil {
			c.Options(flags)
		}
	}
}

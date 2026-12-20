# Bedrock Engineering Suite command reference

Run `bedrock-engineering-suite version` to identify the build and protocol. Use `help` for the command list, `help COMMAND` for a specific command and `help golem network` or `help golem mcp` for the nested clients. Put flags before positional paths. Quote selectors and paths containing spaces.

For an interactive Windows application, see the [desktop guide](desktop.md). The CLI, structured output and MCP stdio transport work independently.

## Terminal output

`help COMMAND`, `COMMAND --help` and `COMMAND -h` print the same guide to stdout and exit successfully. Nested commands accept both `help golem mcp` and `golem mcp --help`. If the CLI rejects an option, check the error and the suggested help command on stderr.

The terminal adapts help and progress to the available width. On narrow terminals, descriptions move below option names. Counters wrap between items so their labels and values stay together. Uppercase words such as `DIR`, `FILE` and `TARGET` describe the value to supply. Color is optional. Setting `NO_COLOR` or `TERM=dumb` turns it off. Files and pipes receive plain output.

| Label | What to check |
| --- | --- |
| `CAPTURE`, `OUTPUT`, `VIEWER` | Locate session files, derived artifacts or a private loopback URL. |
| `CONNECT`, `READY` | Check which stage the client or viewer has reached. |
| `CLOSE`, `VERIFY` | Wait for the recorder and artifact writer to finish, then follow the scan and manifest checks. |
| `OK`, `SESSION` | Read the integrity result separately from session status, completeness and recorded limitations. |
| `WARN`, `ERROR`, `HELP` | Review the diagnostic, check the exit code and consult the named command guide. |

For automation, read structured stdout and leave stderr separate. `verify` returns JSON even when the manifest describes a failed session. `golem` and `golem network` write scenario responses as JSON Lines. `golem mcp` reserves stdout for the MCP transport. Keep terminal transcripts private because paths, account labels and server details can appear in diagnostics.

```powershell
.\bedrock-engineering-suite.exe verify $capture > verification.json
if ($LASTEXITCODE -ne 0) { throw "Capture verification failed" }
Get-Content -Raw verification.json | ConvertFrom-Json
```

### Stopping the proxy on Windows

In a regular terminal, press Ctrl+C once while `run` is listening. Leave the window open while the recorder flushes, artifacts finish and verification runs. `Proxy stopped cleanly.` confirms an orderly stop. Read `SESSION` separately. A stop before a client connects leaves an incomplete capture.

When launching from automation, prefer starting the executable directly and reading its process exit code. In a Windows test with PowerShell 7.7, Ctrl+C stopped the surrounding `pwsh -Command` invocation with code `1` even though the proxy returned `0`. PowerShell skipped the statement after the native command.

If a launcher requires PowerShell, use a dedicated script. The following example assumes the executable is beside the script. Save it as `capture.ps1` and pass it the usual CLI arguments. The `finally` block forwards the native exit code even on interruption.

```powershell
$proxy = Get-Command "$PSScriptRoot\bedrock-engineering-suite.exe" -CommandType Application -ErrorAction Stop
try {
    & $proxy.Source @args
} finally {
    if ($null -ne $LASTEXITCODE) { exit $LASTEXITCODE }
}
```

Run `pwsh -NoProfile -File .\capture.ps1 run --upstream "HOST:PORT"` with your own upstream. Keep `exit` inside the script to avoid closing an interactive shell. A runtime failure can still return `1` and invalid arguments can return `2`. If a stop is unclear, check stderr and run `bedrock-engineering-suite verify CAPTURE_DIRECTORY` on the closed session.

## Choose a connection or input

| Command | Connection and input | Capture | Server transfers |
| --- | --- | --- | --- |
| `run --upstream TARGET` | A Bedrock client connects to the local listener. The proxy opens its own upstream connection. | Automatic | Off by default. `--follow-transfers` rewrites the destination to the reachable listener. |
| `run --upstream TARGET --packs-only` | Direct login and pack exchange. Stops before spawn. | Automatic | Unsupported |
| [`golem network --server TARGET`](golem-network.md) | Direct protocol client. Enter requests on stdin or use `--input FILE` after preparing a scenario. | Only with `--capture DIR` | On by default. Use `--follow-transfers=false` to stay on the initial server. |
| [`golem mcp --server TARGET`](golem-mcp.md) | Direct client after the host calls `connect_server`. | Automatic | Off by default. `--follow-transfers` opts in. |
| [`golem --data DIR`](golem.md) | Control simulated players on a disposable server with Golem and GolemAgent. Use stdin, `--request JSON` or `--input FILE`. | Simulation journal | No network client |
| [`import proxypass INPUT NEW_DIR` or `import pcap2 INPUT NEW_DIR`](analysis-and-export.md#offline-import) | Reads ProxyPass v1 JSON Lines or bedrocktool BTCP v4/v5 locally. The parent must exist. | New session including the entire source file | No connection |

`TARGET` accepts `HOST:PORT` or `experience:<exact name>`. A followed transfer lets the server select a later destination. Check the server rules and keep captures private.

For a read-only MCP host, use `golem mcp --capture DIR` without `--server`. With both flags, `DIR` is a **new output**. With `golem mcp --data DIR`, the host can control simulated players and inspect server state through `simulate`. Trusted PHP scripts require the local simulation CLI. See [MCP permissions](golem-mcp.md#query-tools-and-privacy) before granting access.

## Proxy options

`run` requires `--upstream TARGET`. The following defaults apply to `run`. The Golem clients have their own options.

| Option | Default and behavior |
| --- | --- |
| `--listen ADDRESS` | `127.0.0.1:19132`. Use a specific reachable address for transfers. |
| `--follow-transfers` | Off. When enabled, the client reconnects through the listener on the next hop. |
| `--auth device` | Uses the selected Microsoft account upstream. Reserve `--auth none` for a controlled offline server. |
| `--allow-unauthenticated-client` | Off. Disables downstream Xbox authentication independently of upstream authentication. |
| `--connect-timeout DURATION` | `15m` per upstream login and pack exchange. Use a positive duration up to `30m`. |
| `--packs-only` | Off. Omit `--listen` and leave `--follow-transfers` and `--allow-unauthenticated-client` disabled in this mode. |
| `--capture-root DIR` | Creates a timestamped session under `captures` by default. |
| `--capture DIR` | Uses this exact missing or empty directory instead of generating a name under the root. |
| `--web-viewer` | Off. Opens the [live loopback viewer](analysis-and-export.md#local-capture-viewer). Keep its URL private. |
| `--raknet-datagrams` | Off. Adds [socket bytes](capture-format.md#raknet-socket-observations), including pre-authentication traffic, on supported RakNet connections. |
| `--decrypt-resource-packs` | Off. Keeps original archives and derives supported [pack artifacts](resource-packs.md) using keys supplied on this connection. |
| `--sync-each-event` | Off. Requests [disk syncs](capture-format.md#durability) on the ordered writer. A full queue can slow forwarding. |
| `--max-decompressed-bytes N` | Downstream batch limit in bytes. Zero restores the default of 67108864 (64 MiB). |
| `--decoded-binary-preview N` | Preview length in bytes. Zero restores the default of 32. |
| `--max-decoded-items N` | Zero keeps all items in each decoded collection. A positive limit bounds the structured view. Raw blobs remain separate. |

### Accounts

Use `login [--max-age 7d] [NAME]` to add or refresh a local account. Run `accounts` to check the selected account and its cache limit. Use `use NAME` to switch accounts. With `--auth device`, `run`, `golem network` and `golem mcp --server` all check the stored age limit before using the cache. For MCP, complete any required device login in a terminal. `rename OLD NEW` preserves the cache and its policy. `logout [NAME]` removes a local cache. Labels are operator supplied. See [authentication](authentication.md#local-cache-age) for the scope of the local cache age policy.

## Read a session

Pass the directory containing `manifest.json` as `DIR`. Keep diagnostics on stderr separate from structured output. Check the exit code before consuming output, even when a command produced records.

| Command | What to check |
| --- | --- |
| `verify DIR` | JSON integrity report covering event order, counts and referenced blobs. A failed session can pass. |
| [`analyze DIR`](analysis-and-export.md#analysis-contract) | JSON summary of session milestones, traffic, errors and limitations. Check whether the expected flow occurred. |
| [`explain DIR`](analysis-and-export.md#human-explanation) | Human-readable findings, including inferences and unknowns. |
| [`view [--live] [--no-open] DIR`](analysis-and-export.md#local-capture-viewer) | Local browser viewer. Use `--live` while recording and `--no-open` to print the URL without launching a browser. |
| `inspect [filters] [--format FORMAT] DIR` | Selected observations or a derived report. Use `help inspect` for the complete flag list. |
| [`export DIR OUTPUT.bdpcap`](analysis-and-export.md#portable-export) | Reproducible private ZIP of a verified, finalized session. Choose a new file outside the capture. |

### Inspect formats

[Filters](analysis-and-export.md#event-inspection) select evidence before reconstruction. A narrow filter can remove prerequisites such as `StartGame` or split fragments. Use one layer and channel when counting traffic.

| Format | Output and requirements |
| --- | --- |
| `jsonl` | Full event JSON Lines by default. May include sensitive data. |
| [`summary`](analysis-and-export.md#selected-views) | Metadata JSON Lines without the event data object. |
| `text` | The terminal shows the event and its metadata on separate lines. Redirection preserves a single compact line per selected event. |
| `csv` | Metadata table including a header. |
| `stats` | One JSON report grouped by flow and packet. Add `--interval 1s` for time buckets. |
| [`fields`](analysis-and-export.md#wire-fields) | JSON Lines of measured byte spans and issues for `packet.raw` or `transport.datagram`. |
| [`frames`](analysis-and-export.md#raknet-message-reassembly) | RakNet summary and message records as JSON Lines. Requires captured datagrams. Check `issues`. |
| [`maps`](analysis-and-export.md#observed-map-textures) | JSON report with encoded PNG data and coverage for observed map updates. |
| [`world`](analysis-and-export.md#observed-block-layers) | JSON Lines of observed world state and issues. Add `--block-palette FILE` to resolve runtime IDs. |
| [`mcworld`](analysis-and-export.md#bedrock-world-save) | Binary Bedrock save. Supply a matching palette and one flow per source. Only this format accepts up to 32 capture directories in argument order. |
| [`raw`](analysis-and-export.md#binary-output) | One blob selected by `--sequence N`. |
| [`pcapng`](analysis-and-export.md#binary-output) | Wireshark Upper PDUs. Choose one `--kind` from `packet.raw`, `transport.payload` and `transport.datagram`. |

Blob searches, byte spans, reconstruction and binary output require verified, finalized captures. Maps and world reconstruction require native protocol 2259 evidence. Redirect binary output to a fresh private file with a byte-preserving shell such as PowerShell 7.4 or later. Discard partial output on failure.

## Resource pack companion

The separate [BedrockPackArchive executable](../cmd/bedrock-pack-archive/README.md) supports two workflows. Use `bedrock-pack-archive help archive` or `bedrock-pack-archive help fetch` for syntax.

- `archive --capture DIR --output ROOT` extracts and indexes packs from an existing closed proxy or Golem session. Encrypted packs need the plaintext archive and contents manifest captured during the original connection.
- `fetch --bedrock-engineering-suite PATH --output ROOT --target "experience:NAME"` starts new authenticated sessions. Repeat `--target` for additional Experiences. Review [navigation and retention](../cmd/bedrock-pack-archive/NAVIGATION.md) before connecting.

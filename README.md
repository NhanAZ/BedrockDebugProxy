# Bedrock Engineering Suite

Bedrock Engineering Suite is a **Go toolkit for Minecraft Bedrock protocol engineering**. Capture and analyze traffic, reconstruct observed world state, control protocol clients, and simulate server-side players through Golem.

Capture through a proxy, connect directly with the Golem network client, or import a packet file. Inspect sessions in the local viewer, query them over MCP, or process ordered JSON Lines in a script. The optional [GolemAgent integration](#simulate-players-on-a-test-server) controls simulated players on supported test servers.

[![Quality gate](https://github.com/NhanAZ/BedrockEngineeringSuite/actions/workflows/quality.yml/badge.svg?branch=main)](https://github.com/NhanAZ/BedrockEngineeringSuite/actions/workflows/quality.yml) [![Latest release](https://img.shields.io/github/v/release/NhanAZ/BedrockEngineeringSuite?display_name=tag&label=latest%20release)](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/latest) [![Go version](https://img.shields.io/github/go-mod/go-version/NhanAZ/BedrockEngineeringSuite?label=Go)](go.mod) [![License: GPL-3.0-or-later](https://img.shields.io/badge/license-GPL--3.0--or--later-blue)](LICENSE)

**Bedrock 1.26.70** · **Protocol 2259** · [Windows x64 downloads](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/latest) · [Changelog](CHANGELOG.md) · [Build from source](#build-from-source)

<picture>
  <source srcset="docs/images/desktop-preview-dark.png" media="(prefers-color-scheme: dark)">
  <img src="docs/images/desktop-preview-light.png" alt="Bedrock Engineering Suite desktop dashboard with a synthetic capture" loading="eager">
</picture>

*The dashboard shows a synthetic capture. Open Packet viewer to inspect captured events.*

[Windows desktop](docs/desktop.md) · [Quick start](#quick-start) · [Command reference](docs/cli.md) · [Packet analysis](#inspect-a-capture) · [AI agents](#query-a-capture-with-an-ai-agent) · [World export](#reconstruct-a-bedrock-world) · [Imports](#import-an-existing-packet-file) · [Project references](#project-references)

## Choose a workflow

| Goal | Start here |
| --- | --- |
| Work in a desktop window | [Open the Windows app](docs/desktop.md) to manage captures, inspect packets and run tools without a terminal. |
| Compare what a client and server exchange | [Run the proxy](#capture-traffic) and select a channel in the viewer. |
| Check login and the offered resource packs | Use `run --packs-only`. It stops before spawn. |
| Join a server without a game client | [Golem network](#connect-without-a-game-client) accepts interactive requests and scripted scenarios after spawn. |
| Give an agent access over MCP | [Golem MCP](docs/golem-mcp.md) can [read a capture](#query-a-capture-with-an-ai-agent), control a network client or drive a server-side simulation. Choose one mode per process. |
| Simulate players and automate server-side tests | [GolemAgent](#simulate-players-on-a-test-server) lets you test gameplay, permissions, inventories and plugin behavior on a compatible server. |
| Work with files you already have | [Import ProxyPass or BTCP](#import-an-existing-packet-file), [inspect a session](#inspect-a-capture) or [index resource packs](#keep-or-extract-session-data). |

## Windows desktop

[Download and open the desktop workspace](docs/desktop.md#download-and-open) to use the packet viewer in the same window as the proxy, world exporter, pack tools, Golem and MCP settings. The portable Windows x64 ZIP includes the desktop app and both CLI programs. Scripts and AI agents can keep using the command line without installing the GUI.

## Quick start

Download `bedrock-engineering-suite.exe` and its `.sha256` file from the [same release](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/latest). The executable includes the proxy, viewer, Golem CLI and MCP server. Server-side simulation also needs the Golem runtime and in-tree GolemAgent plugin. Build both with [`tools/build-golemagent.ps1`](tools/build-golemagent.ps1) and follow the [server setup guide](docs/golem.md#installation). You only need `bedrock-pack-archive.exe` for the [pack archive workflows](cmd/bedrock-pack-archive/README.md).

Open PowerShell in the download directory. Compare the hash with the first value in the checksum file before running the binary. For a source build, open `bin` and run the version command only.

```powershell
Get-FileHash .\bedrock-engineering-suite.exe -Algorithm SHA256
Get-Content .\bedrock-engineering-suite.exe.sha256
.\bedrock-engineering-suite.exe version
```

Use `help` to list commands. Run `help run`, `inspect --help` or `golem network --help` to see the options and defaults for a workflow. The [terminal guide](docs/cli.md#terminal-output) explains status labels, color and output redirection.

### Capture traffic

Use a server you have permission to inspect. The proxy terminates the client connection and opens its own authenticated upstream connection. **Keep the capture directory and viewer URL private.** Sessions can contain account identifiers, chat, authentication material, keys and third-party assets.

The example listens on the local computer. Replace `<UPSTREAM>` with `HOST:PORT` or `experience:<exact name shown in Minecraft>`.

```powershell
.\bedrock-engineering-suite.exe run --listen 127.0.0.1:19133 --upstream "<UPSTREAM>" --auth device --web-viewer
```

1. Complete Microsoft device authentication if prompted. Wait for `Listening on`.
2. Connect the client to the proxy on port `19133`. For another device, bind to the computer's specific LAN address and restrict the firewall to trusted clients. Downstream Xbox authentication is required by default.
3. Reproduce the behavior. Press Ctrl+C once and wait for verification to finish. Keep the directory printed beside `CAPTURE`. See [Windows exit codes](docs/cli.md#stopping-the-proxy-on-windows) if a PowerShell wrapper reports an error.

Run `accounts` to check the selected Microsoft account and `use NAME` to switch it. The [`login --max-age` setting](docs/authentication.md#local-cache-age) applies to the proxy, Golem network client and MCP network mode. If MCP reports that login is required, sign in from a terminal and retry `connect_server`. The [command reference](docs/cli.md#proxy-options) covers capture paths, timeouts and memory limits.

| When you need to | Add to `run` |
| --- | --- |
| Observe RakNet UDP traffic, including pre-authentication bytes | [`--raknet-datagrams`](docs/capture-format.md#raknet-socket-observations). Allow extra disk space and write bandwidth. |
| Continue across server transfers | `--follow-transfers` with a concrete listener address the client can reach. The proxy rewrites the transfer destination to that listener. |
| Derive plaintext archives from supported encrypted packs | [`--decrypt-resource-packs`](docs/resource-packs.md). The proxy uses keys supplied on that connection and retains the originals. |

For login and resource packs alone, run `run --upstream "<UPSTREAM>" --auth device --packs-only` without a listener. This mode closes before spawn.

### Connect without a game client

[Golem network](docs/golem-network.md) completes login, pack exchange and spawn before reading a scenario. Run `login NAME` first so authentication prompts do not share the scenario input. Replace `<UPSTREAM>` and choose a new capture directory.

```powershell
'{"op":"quit"}' | .\bedrock-engineering-suite.exe golem network --server "<UPSTREAM>" --capture .\captures\join-test --follow-transfers=false
```

This scenario closes immediately after spawn. For [interactive control](docs/golem-network.md#command), start the command without piping in `quit` and enter one JSON request per line. For a saved scenario, use `--input FILE`.

The network CLI normally follows transfers. The example keeps the session on the initial server. The proxy and MCP client both require explicit opt-in to follow transfers. Without `--capture`, the network CLI still returns JSON responses but saves no packet capture.

### Simulate players on a test server

Install [Golem and GolemAgent](docs/golem.md#installation) on a disposable server. Set `$data` to the private GolemAgent data directory and ask the running server which actions it supports.

```powershell
$data = "<GOLEMAGENT_DATA_DIRECTORY>"
.\bedrock-engineering-suite.exe golem --data $data --request '{"op":"capabilities"}'
```

[Control players interactively](docs/golem.md#interactive-agent-control), configure [autonomous behavior](docs/golem.md#personalities-and-autonomy) or [run scenarios with assertions](docs/golem.md#scenarios-and-assertions). For example, you can compare what two players with different permissions can do and inspect the resulting events. The server records a simulation journal. Use the proxy or Golem network client when you need packet evidence.

## Inspect a capture

Set `$capture` to the printed session directory. These commands work offline.

```powershell
$capture = "<CAPTURE_DIRECTORY>"
.\bedrock-engineering-suite.exe verify $capture
.\bedrock-engineering-suite.exe explain $capture
.\bedrock-engineering-suite.exe view $capture
```

`verify` checks the stored evidence. **A failed connection can produce a valid capture.** Read `explain` for session milestones and limitations or use `analyze` for JSON. Check the exit code before processing results.

In the [viewer](docs/analysis-and-export.md#local-capture-viewer), Tab to the event stream and use the arrow keys to move between rows. Press Enter to inspect a row and Escape to return. Open **Session** to check integrity, completeness and recorded limitations.

Open **Exact filters** to narrow the stream by packet, direction, connection, hop or sequence. Use **Traffic** to jump from a peak to its first event. Bookmark two rows and open **Marked** to compare them. In **Blob Bytes**, select a supported field to highlight the bytes that encoded it. Use `view --live` to follow a proxy or Golem capture while it is being written.

### Which blocks changed?

In a second terminal, set `$capture` again. To find events like the one in the screenshot, select the first five decoded `UpdateBlock` packets. The position locates the block. A runtime ID needs the matching [block palette](docs/analysis-and-export.md#block-states-and-block-entities) to identify its state.

```powershell
.\bedrock-engineering-suite.exe inspect --kind packet.decoded --packet UpdateBlock --limit 5 $capture
```

### Which packets account for a traffic spike?

Count raw upstream packets in one-second intervals. Use the same [display filter](docs/analysis-and-export.md#display-filters) in the CLI and viewer to investigate large observations or failures.

```powershell
.\bedrock-engineering-suite.exe inspect --kind packet.raw --channel upstream --format stats --interval 1s $capture
.\bedrock-engineering-suite.exe inspect --display-filter 'failed or (received and frame.len >= 1024)' --format summary $capture
```

| Question | Command or reference |
| --- | --- |
| Did the session reach spawn or encounter decode errors? | `explain` for a human summary or [`analyze` for JSON](docs/analysis-and-export.md#analysis-contract) |
| Which bytes encode a field? | [`inspect --format fields`](docs/analysis-and-export.md#wire-fields) reports measured offsets for supported fields. |
| Can I reassemble split RakNet messages? | [`inspect --format frames`](docs/analysis-and-export.md#raknet-message-reassembly) traces captured fragments and reports missing or conflicting pieces. Enable datagram capture first. |
| Can I open the traffic in Wireshark? | [`inspect --format pcapng`](docs/analysis-and-export.md#binary-output) exports selected payloads as Upper PDUs without inventing network headers. |
| Which map pixels did the server send? | [`inspect --format maps`](docs/analysis-and-export.md#observed-map-textures) includes PNG tiles, coverage masks and source sequences. |

See the [12 output formats](docs/cli.md#inspect-formats) or run `help inspect` for byte searches, JSON field filters, CSV and exact sequence selections. Keep binary output separate from diagnostics and discard partial output on failure.

## Keep or extract session data

Keep `manifest.json`, `events.jsonl` and `blobs/` together. The [automatic folders](docs/session-artifacts.md) under `artifacts/` contain pack ZIPs, skin and cape images and categorized observations when available. Read `artifacts/status.json` for extraction errors and limits.

| Goal | PowerShell command |
| --- | --- |
| Preserve the verified session in a [portable archive](docs/analysis-and-export.md#portable-export) | `.\bedrock-engineering-suite.exe export $capture .\session.bdpcap` |
| Extract and index resource packs from a closed native session | `.\bedrock-pack-archive.exe archive --capture $capture --output .\out` |

Choose private destinations outside the capture. The portable archive includes the original source of an imported session and excludes the convenience folders. Extract a trusted archive into a new directory and run `verify` there.

For encrypted packs, [BedrockPackArchive](cmd/bedrock-pack-archive/README.md) needs the plaintext ZIP and contents manifest derived during the connection. Its separate `fetch` command starts new sessions for explicitly selected Experiences.

## Query a capture with an AI agent

[Golem MCP](docs/golem-mcp.md) exposes a local Model Context Protocol server over stdio. For an existing capture, configure your trusted MCP host with the following executable and arguments. Replace both paths with absolute paths on your computer.

```json
{
  "mcpServers": {
    "bedrock-capture": {
      "command": "C:/tools/bedrock-engineering-suite.exe",
      "args": ["golem", "mcp", "--capture", "C:/private/session"]
    }
  }
}
```

This mode reads one capture and cannot start network sessions. Packet data requires explicit opt-in. Review the [tool permissions and privacy limits](docs/golem-mcp.md#query-tools-and-privacy) before granting a host access.

1. Call `packet_info` and record `last_sequence` to bound the investigation.
2. Use `packet_find` with a packet name and `through` set to that sequence. While `limit_reached` is true and `next_after` is below `through`, pass `next_after` as `after` for the next page. Check `packet_failures` for gaps in decoding.
3. Use `packet_get` for an exact sequence. In private findings, include the session, sequence, direction and hop. Follow explicit parent references. Adjacent raw and decoded events can belong to different packets.

For scripts, `inspect` emits JSON Lines by default. Start with the [capture schema](docs/capture-format.md) and [Go event types](internal/capture/schema.go). Check the manifest's completion status and limitations even when integrity verification succeeds. Preserve unknown packets and distinguish observed bytes from derived interpretations.

## Reconstruct a Bedrock world

Bedrock Engineering Suite can export a **partial Bedrock world snapshot** from a verified native protocol 2259 capture. The result covers observed terrain and updates. Missing sections are unknown. A runtime ID of zero alone does not establish air.

Start with the [world report](docs/analysis-and-export.md#observed-block-layers). Select one flow with decoded `StartGame`, an observed Overworld column and a matching local network NBT palette. Review the reported issues before exporting.

```powershell
$palette = "<BLOCK_PALETTE_FILE>"
.\bedrock-engineering-suite.exe inspect --format world --channel upstream --hop 1 --block-palette $palette $capture
```

For binary redirection, use PowerShell 7.4 or later and a new private file outside the capture. Redirection can overwrite an existing file even if the command fails.

```powershell
.\bedrock-engineering-suite.exe inspect --format mcworld --channel upstream --hop 1 --block-palette $palette $capture > observed.mcworld
if ($LASTEXITCODE -ne 0) { throw "Discard the incomplete world export." }
```

The [world save guide](docs/analysis-and-export.md#bedrock-world-save) explains how to overlay up to 32 compatible captures in argument order. Terrain uses private temporary disk storage. Review `bedrock-engineering-suite.json` inside the archive for gaps. The exporter does not install the world.

- [Block states and NBT](docs/analysis-and-export.md#block-states-and-block-entities) cover observed block layers, biomes and positioned block entities.
- [Actor reconstruction](docs/analysis-and-export.md#actor-relationships-and-transactions) tracks supported inventories, equipment, item drops, owners, passengers, effects, attributes and server-confirmed transactions. The report can describe more than the save can persist.
- [Custom blocks](docs/analysis-and-export.md#resolving-custom-blocks) require compatible definitions. Matching game packs are still needed. The archive excludes player profiles, scripts, packs and the original seed.

## Import an existing packet file

The [offline importer](docs/analysis-and-export.md#offline-import) accepts Cloudburst ProxyPass v1 JSON Lines and bedrocktool BTCP v4/v5 files. Choose a new destination under an existing private directory.

```powershell
New-Item -ItemType Directory -Force .\captures | Out-Null
.\bedrock-engineering-suite.exe import proxypass input.jsonl .\captures\converted-proxy
.\bedrock-engineering-suite.exe import pcap2 input.pcap2 .\captures\converted-btcp
.\bedrock-engineering-suite.exe view .\captures\converted-btcp
```

The new session embeds the complete original file. Import does not replay traffic. Imported sessions lack the native evidence required for world and map reconstruction.

## Build from source

Use the Go toolchain declared in [go.mod](go.mod) and PowerShell from a clean checkout. The build script stamps the Git revision into the proxy.

```powershell
.\tools\build.ps1 -Version dev
go build -trimpath -o bin/bedrock-pack-archive.exe ./cmd/bedrock-pack-archive
.\bin\bedrock-engineering-suite.exe version
```

Run `tools/format.ps1` and `tools/quality.ps1` before contributing. See [Contributing](CONTRIBUTING.md), the [agent guide](AGENTS.md) and [viewer checks](docs/web-validation.md).

## Project references

| Topic | Primary source |
| --- | --- |
| Release compatibility | [Published builds and validation reports](https://github.com/NhanAZ/BedrockEngineeringSuite/releases), [validation scope](docs/validation.md) and [release workflow](docs/releasing.md) |
| Protocol definitions | [Bedrock 1.26.70 evidence and known differences](docs/research/protocol-1.26.70.md) and [protocol update process](docs/protocol-updates.md) |
| Capture storage and export | [Manifest, events and blobs](docs/capture-format.md), [analysis and export](docs/analysis-and-export.md) and [BedrockPackArchive](cmd/bedrock-pack-archive/README.md) |
| Automation and testing | [Network client](docs/golem-network.md), [Golem MCP](docs/golem-mcp.md) and [server-side player simulation](docs/golem.md) |
| Product direction | [Roadmap and implementation queue](docs/roadmap.md), [current feature parity audit](docs/research/parity-audit-2026-12-20.md) and [roadmap feasibility evidence](docs/research/roadmap-feasibility-2026-12-20.md) |

To cite Bedrock Engineering Suite, use the [software citation](CITATION.cff) and link the release or commit you examined. For a claim about a field or command, link the relevant source file or guide at that revision. Protocol-client validation covers the tested connection and spawn flow. It does not establish retail rendering or gameplay.

## Responsible use and license

Servers may prohibit proxies and may reject, kick or ban connections. Check the server rules and [responsible use guide](docs/legal-and-responsible-use.md). Do not publish captures, extracted assets or unredacted exports. Third-party content retains its owners' rights.

Bedrock Engineering Suite is independent software and is not approved by Mojang or Microsoft.

Copyright (C) 2026 NhanAZ. Licensed under [GPL-3.0-or-later](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for dependency licenses and source provenance.

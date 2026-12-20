# Bedrock Engineering Suite for Windows

Use the desktop workspace to start a proxy, inspect packets, export evidence and run Golem. The command-line programs remain independently usable by agents and scripts.

![Desktop dashboard with a synthetic two-event capture](images/desktop.png)

## Download and open

Download `BedrockEngineeringSuite-desktop-windows-x64.zip` and the matching `.sha256` from the [same release](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/latest). Check the archive before extracting it to a new trusted directory. Windows needs the Microsoft Edge WebView2 Runtime.

```powershell
$zip = "BedrockEngineeringSuite-desktop-windows-x64.zip"
$expected = ((Get-Content "$zip.sha256" -Raw) -split " ")[0]
if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $expected) { throw "Checksum mismatch" }
Expand-Archive -LiteralPath $zip -DestinationPath BedrockEngineeringSuite
.\BedrockEngineeringSuite\BedrockEngineeringSuite.exe
```

The upper-right buttons minimize, maximize or restore, and close the window in both the workspace and packet viewer. Drag an empty part of the header to move the window. Double-click it to toggle maximization. A running task prevents closing until the task finishes or you stop it.

## Build and open

Use PowerShell 7.4 or later, the Go toolchain from [desktop/go.mod](../desktop/go.mod), Node.js 24 with npm and the installed Microsoft Edge WebView2 Runtime. Run these commands at the repository root.

```powershell
npm ci --prefix internal/viewer/web
./tools/build-desktop.ps1
.\bin\desktop\BedrockEngineeringSuite.exe
```

The build runs the desktop checks, builds the current CLI and pack archive programs, embeds the React interface and collects the dependency notices. A clean checkout stamps the CLI with the Git revision. A modified checkout produces a development build without that stamp. Use `-Race` with a Go-compatible C compiler for race detection. On x64 the build embeds the project icon when GNU windres is available.

Keep `BedrockEngineeringSuite.exe`, `bedrock-engineering-suite.exe`, `bedrock-pack-archive.exe`, the tools directory, the license files and the notices together in a trusted directory. The GUI executes the two adjacent programs. Never unpack captures or untrusted binaries into that directory. CLI-only installations do not require Node.js, Wails or WebView2. Golem validation reports require PowerShell 7 (`pwsh`) and the included `tools/create-validation-report.ps1` file. For a standalone CLI, run that workflow from the matching source checkout.

## Record and inspect

1. In **Accounts**, sign in with a local label or choose a cached default. The same account store and [cache lifetime](cli.md) apply to the CLI. Keep device codes private. Use offline mode only for a compatible server you control.
2. In **Dashboard**, enter an upstream address or an `experience:NAME` selector. **Configure** opens the full **Proxy** form. Review the listener, authentication, recording options and decode limits before starting. The listener defaults to `127.0.0.1:19132`.
3. Choose **Start proxy**. Wait for listener readiness in **Task output**, then connect your Bedrock client to the listener. **Live viewer** follows complete recorded events. The dashboard reads up to 2,048 additional events per poll with a soft 25 ms processing budget. Counters can lag behind the writer.
4. Choose **Stop** once and wait for the CLI to close the capture and report the verification result. A successful shutdown can leave an incomplete session. Read the capture status separately.
5. Open the session in **Captures**. Select a row in the [packet viewer](analysis-and-export.md#local-capture-viewer) to compare decoded fields, JSON and bytes. **Back to workspace** returns to the desktop tools. The **In a browser** tab runs the separate loopback viewer. Keep its URL private.

The default library is `%APPDATA%\BedrockEngineeringSuite\captures`. The application moves the previous `%APPDATA%\BedrockDebugProxy` directory on first launch when no new data directory exists. Use **Change folder** for this window or supply an existing library when launching the application.

```powershell
.\bin\desktop\BedrockEngineeringSuite.exe --library "D:\Bedrock sessions"
```

The list reads manifests one directory below the library. It counts skipped unreadable, unsupported or oversized manifests (over 4 MiB). The list is an index. Open or verify a session before relying on its contents. **Open capture** selects a single directory containing a manifest. Pick a parent folder for a new recording or type an unused absolute directory. Relative CLI arguments resolve from the program directory.

## Tools

| Section | Workflow |
| --- | --- |
| Analysis & export | Inspect with packet, timing, payload and field filters. Verify integrity, analyze findings, explain a session or save a private `.bdpcap`. Choose a new file for raw bytes or pcapng. |
| World export | Choose world data or a Minecraft save. Supply a network NBT palette for `.mcworld`. Add overlay folders in order, one per line. Review reconstruction limits in the [export guide](analysis-and-export.md). |
| Resource packs | Archive a closed capture with the built-in verifier or the adjacent CLI. Fetch authorized experience targets or record a packs-only session. Review [storage and privacy](../cmd/bedrock-pack-archive/README.md) before sharing anything. |
| Import capture | Select ProxyPass JSON Lines or BedrockTool BTCP and a new capture directory. |
| Golem | Use a trusted [GolemAgent mailbox](golem.md) on a disposable server or configure a [network client](golem-network.md). Use a scenario file or send JSON Lines in the task panel. Wait for each reply before sending the next request. |
| MCP | Select a capture, server or simulation mailbox. Copy the generated [stdio host configuration](golem-mcp.md) into a trusted host. For manual testing, start MCP here, insert and send **Initialize**, wait for the reply, then send **Ready** and **List tools**. |
| Servers and accounts | Save server shortcuts, manage the default account, rename a label or remove a cached sign-in. |
| Settings | Switch appearance, change the library, check the CLI build and browse command help. |

Use **Ctrl+K** to find a tool and **Ctrl+Enter** to send interactive input. The packet viewer has its own keyboard shortcuts. Only one CLI task runs at a time. The embedded viewer can be used while it runs. Stop the task or wait for it to finish before closing the window.

## Data boundaries

- The [desktop bridge](decisions/0026-windows-workspace.md) uses a fixed set of operations. Opening a capture in the window does not start an HTTP listener. Browser mode and the proxy listener are explicit network operations.
- The WebView profile retains the theme and saved server shortcuts locally. The accounts list displays labels, cache state and expiry. Task output, process arguments, capture paths and MCP configurations may contain sensitive data. Do not put secrets in a single command-line request. Prefer an input file or interactive input.
- The task preview retains the last 96 KiB and indicates clipping. **Save full output** directs stdout to a temporary file in the destination directory and publishes it under a new name only after success. Diagnostics remain in the panel. This limit does not sample or truncate the original capture.
- The desktop app preserves the existing [CLI behavior](cli.md) and [capture privacy guidance](../README.md). Keep raw data, decrypted assets, private reports and account state out of source control.

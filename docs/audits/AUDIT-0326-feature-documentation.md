# AUDIT-0326 - Align the command reference with capture behavior

## Intent and scope

Make producer selection, observation limits and recovery of failed sessions explicit. The README links to a new [command reference](../cli.md) and the existing task guides. Updated authentication, session artifacts, capture format, analysis and export, Golem, MCP, resource packs and BedrockPackArchive documentation. Recorded the user-facing changes in the changelog.

The only executable changes are help and diagnostic text in `cmd/bedrock-debug-proxy/main.go` and `inspect.go`. Added help assertions in `main_test.go`. Command syntax, defaults, exit codes, verification logic, packet handling, schema, archive importer and viewer are unchanged.

## Evidence and provenance

Reviewed the local v0.8.0 baseline at `cf90c6273c35eff34315e4632cec94c2d2d1d042`. The findings concern documentation drift. No new protocol assumptions, dependencies or external sources were needed.

| Area | Evidence and conclusion |
| --- | --- |
| Proxy, accounts and storage | [CLI options](../../cmd/bedrock-debug-proxy/main.go), [proxy defaults](../../internal/proxy/config.go) and [ordered writer](../../internal/capture/recorder.go). FIX-0016 introduced asynchronous writes. A full queue can stall submission even though forwarding does not wait for each individual sync. |
| Golem and automation | [Network client](../../cmd/bedrock-debug-proxy/golem_network.go), [packet recording](../../cmd/bedrock-debug-proxy/golem_capture.go) and [MCP setup](../../cmd/bedrock-debug-proxy/golem_mcp.go). The network CLI follows transfers by default and records packets only on request. MCP network mode records automatically and starts with transfers disabled. Simulation operates through a plugin mailbox. |
| Integrity, import and export | [Verifier](../../internal/capture/verify.go), [portable exporter](../../internal/capturearchive/export.go) and [pack importer](../../cmd/bedrock-pack-archive/main.go). Integrity alone cannot establish spawn. Portable export can preserve failed sessions. The companion archive command requires closed native input. |
| Analysis and viewer | [Selection and output](../../cmd/bedrock-debug-proxy/inspect.go), [viewer](../../internal/viewer/viewer.go), `TestInspectFrames`, `TestInspectMapTextures`, `TestInspectWorldTransactions` and `TestInspectMCWorld` distinguish event filters, byte views, RakNet reassembly, maps, world reports and partial saves. |
| Resource packs and artifacts | The direct client observes only its own upstream. Downstream delivery requires separate proxy evidence. The automatic folders are separate from canonical export. No producer or consumer contract changed. |

## Validation

- Ran `tools/format.ps1`, focused CLI help tests and `tools/quality.ps1 -Race`. The gate passed tests, builds, viewer checks, license checks, static analysis, vulnerability scanning and whitespace checks.
- Compared 18 proxy CLI help topics and both companion commands with the guides. Checked 16 proxy, 17 network and 29 inspection flag names and relative Markdown links.
- Used the synthetic ProxyPass sample from `import_test.go` with a local build. Exercised import, verify, analyze, explain, field and display filters, JSON Lines, summary, text, CSV, stats, fields, raw and PCAPNG. Two exports had identical SHA-256 digests. ZIP integrity, embedded source bytes and verification after extraction passed.
- Used disposable copies of the synthetic manifest to test status handling. Both `failed` and `open` passed integrity checks with matching counters. Only `failed` allowed raw output and portable export in this comparison.
- Queried MCP over stdio. The existing capture exposed five tools, network mode exposed fifteen and simulation exposed one. Paged the imported events one at a time and retrieved an event by sequence. No network connection or plugin action was requested by this check.

## Limitations and follow-up

The audit covers documented capabilities, implementation paths and automated fixtures. No public server, retail client, external PHP server or interactive browser session was used. The viewer and network behavior are unchanged. A future release still requires its own [validation](../validation.md). Recheck the reference when flags, defaults or supported producers change.

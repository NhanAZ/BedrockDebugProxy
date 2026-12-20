# Real-world validation workflow

Automated tests establish that the implementation matches local expectations. They do not establish that those expectations match live Minecraft Bedrock servers. Runtime, networking, protocol, authentication, session, resource-pack, capture, encoding, and decoding changes need the scoped development evidence below. Official releases use authenticated sessions driven by the Go Golem network client. A release session completes offered packs, reaches lobby spawn, and closes immediately. Verify bidirectional decoded traffic and capture integrity after closure. A retail Minecraft client is not required, and CLI evidence does not establish rendering or visible gameplay.

Changes that can affect the local web viewer have an additional same-change requirement. The commit must include the viewer asset and HTTP integration tests and the embedded JavaScript syntax check. Presentation or interaction changes must also be smoke-tested in a browser from a clean committed build. Use [`web-validation.md`](web-validation.md) for the exact scope and checklist.

For the end-to-end pull request checklist, use [`../CONTRIBUTING.md`](../CONTRIBUTING.md). For the ordered six-server release checklist, use [`releasing.md`](releasing.md). See [`server-targets.md`](server-targets.md) for endpoint references and the server-policy disclaimer. This document defines how to create and judge the validation evidence used by both workflows.

The automated suite includes a loopback integration session over RakNet. It exercises offline login, resource-pack negotiation with no packs, StartGame and spawn, typed packet forwarding in both directions, clean shutdown, raw packet capture, decoded events, connection metadata, and GameData snapshots. This catches local forwarding and capture regressions without accounts or public infrastructure. It does not exercise Microsoft authentication, the retail Minecraft client, public-server routing, transfers, live resource packs, or server-specific behavior and therefore does not replace the gates below.

## Development and pull requests

The Hive minimum baseline does not override server policy. As of 2026-09-20, Hive's [VPN and proxy policy](https://support.playhive.com/vpn/) says proxy use is not allowed, most proxy logins are rejected, and blocklists are updated continually. The maintainer's direct request to run an owner-controlled validation session is sufficient authorization for this internal workflow. Do not request or copy private messages into project artifacts. Do not use a punished account or a substitute account to investigate enforcement. Keep the report focused on observed technical evidence.

For a routine pull request with one focused runtime commit, `run --packs-only` is an acceptable live smoke check when the changed behavior occurs during upstream login or resource-pack exchange. Use The Hive as the general baseline, but choose a target that actually exercises the affected transport and flow for protocol-specific changes. The mode authenticates and connects directly upstream, records the resource-pack exchange, and closes without a local listener or retail client. Use a stamped binary for the exact revision and inspect the closed capture. This check does not request world spawn, test gameplay, or guarantee the pack offer a particular Minecraft client would receive.

A packs-only report is expected to have `result=incomplete` and `normal_session=not_observed`. It is scoped evidence for development pull requests and is never a release pass. Mark `packs_exchange=pass` only when the capture shows that the offered packs completed the supported exchange. If no pack is offered or the connection stops before exchange completes, record the relevant check as `not_observed` or `fail`. A general successful connection is not proof of a flow that the capture did not observe.

Changes outside the packs-only boundary still need focused automated, fixture, or loopback coverage for the affected flow. For example, a transfer-following change must test the `Transfer` path and next-hop behavior without treating a first-hop packs-only login as coverage. Resource-pack decryption changes require evidence of the supported decryption path. Use `golem network --capture DIRECTORY` for direct protocol sessions and report generation. To test server behavior, [simulate players](golem.md) on a disposable local server with Golem and GolemAgent. Neither workflow establishes retail rendering or gameplay. Record remaining live behavior as unobserved and complete the minimal six-server spawn gate for a release.

For transfer-following changes, focused automated or loopback coverage must exercise the `Transfer` rewrite, a successful next-hop transport and upstream connection, and the next hop's resource-pack exchange when offered. When the route probe exposes it, inspect `client_guid_preserved: true` as evidence that the RakNet identity was carried into the next-hop handshake. A first-hop packs-only connection alone is not sufficient evidence for a transfer fix. The authenticated Go `golem network` session provides the direct-client capture and report for the live route. Dynamic Enchanted child-route inspection belongs to pack acquisition, not the minimal release gate.

The pre-reconnect route probe is a best-effort route hint. Its ping response or failure remains in the raw capture and analysis, and a failure marked `best_effort=true` is non-blocking only when the normal next-hop session still connects and reaches the required flow. The optional upstream address-discovery ping is bounded to five seconds for an initial dial and 750 ms for a transfer hop so a lost UDP ping cannot consume the full login and resource-pack deadline. Status-ping errors without the `best_effort` marker remain blocking.

For Enchanted release validation, capture the automatically sent Hub form as part of the session, complete the offered packs, reach Hub spawn, and close immediately. Do not submit the form or enter a child. When collecting packs, inspect the current form and follow the separate route-acquisition workflow. Historical route reports remain unchanged and are not release requirements.

CubeCraft remains subject to its public proxy rules and may reject, kick, or ban a diagnostic connection. The release workflow does not add a separate repeated acknowledgement gate for that risk. This does not grant server permission, change the public rules, or permit bypass, mutation, replay, or anti-cheat evasion. The session must use the normal read-only proxy path.

Do not approve or merge a runtime-affecting pull request without exact-revision automated checks and applicable focused flow evidence. A packs-only report may be incomplete only because it ends before spawn. It does not waive a missing check for the changed flow. Documentation, comments, formatting, and changes proven not to affect runtime may be exempt. When impact is uncertain, require validation.

## Stamped test build

Commit the revision, ensure the working tree is clean, run the quality gate, and create a binary whose capture manifest records the exact Git commit.

```powershell
.\tools\quality.ps1
.\tools\build.ps1 -Version dev
.\bin\bedrock-engineering-suite.exe version
```

`tools/build.ps1` refuses a dirty tree. Do not use an unstamped `go build` binary for validation evidence because its capture cannot prove which revision was tested.

## Capture and report

For a development pull request, run the stamped binary in packs-only mode and generate the sanitized, scoped report with project tooling. There is no local listener, so no Minecraft client connection is needed.

```powershell
.\bin\bedrock-engineering-suite.exe `
    run `
    --upstream "experience:The Hive" `
    --auth device `
    --packs-only
.\tools\create-validation-report.ps1 `
    -Binary .\bin\bedrock-engineering-suite.exe `
    -Capture .\captures\<SESSION> `
    -Server "The Hive" `
    -Result incomplete `
    -Check @("normal_session=not_observed", "packs_exchange=pass") `
    -Output .\validation\local\<REVISION>\the-hive.json
```

Device authentication is cached in the selected default account after the first successful login. Use the account workflow in [`authentication.md`](authentication.md) when validation needs a different local account. Replace the target when the changed flow requires another server or transport, and name that target in the report. Do not combine `--packs-only` with `--listen` or `--follow-transfers`.

Use public server labels rather than addresses in `-Server`. A manual check uses `lowercase_name=pass`, `lowercase_name=fail`, `lowercase_name=not_observed`, or `lowercase_name=not_applicable`. Use `not_observed` when a required observation is missing. Use `not_applicable` only when the reviewed server behavior makes that conditional flow inapplicable. Optional Enchanted form and route checks may be added to a separate acquisition report, but they are not release requirements.

A passing report requires exactly one accepted client mode. Retail reports use `normal_session=pass`. CLI reports use `cli_session=pass` and `authenticated_upstream=pass`. A supplied optional review check must pass, and capture-derived evidence must prove all of the following facts.

- The capture is closed and free of verifier issues, write errors, dropped events, and truncated events.
- The upstream connected and the session negotiated, spawned, and closed.
- Client-to-server and server-to-client events were observed.
- Decoded packet events were observed.
- No packet decode, structured snapshot, resource-pack decryption, or other blocking error event was recorded.
- Sessions declaring automatic artifact folders have an error-free completed `artifacts/status.json` matching the capture ID, build revision, and final event sequence. See [session artifacts](session-artifacts.md) for the output and its limits.

The manifest `complete` flag remains in the report but is not by itself a pass gate. The current capture schema sets it to `false` whenever a known observation boundary is declared, including the default absence of raw UDP or the limited socket scope with opt-in datagram recording. The stricter pass gate uses the verifier plus explicit write, dropped, and truncated counters so a documented scope boundary is not confused with data loss inside the supported boundary.

Normal connection termination produces read-side `transport.payload` and `bridge.read_error` evidence when a read loop ends. The first forwarding loop to terminate claims coordinated shutdown before its error is classified, so the peer loop cannot race the shutdown marker. A peer loop that is awakened by that close may return `context.Canceled`, `net.ErrClosed`, or gophertunnel's typed `minecraft.DisconnectError` for a received Bedrock `Disconnect`. Those expected bridge errors remain in the `session.close` diagnostics but are not emitted as `bridge.*_error` events. A first write-side close error can be the loop that observes the disconnect, so `bridge.write_error` and `bridge.flush_error` with those termination errors are treated as the shutdown signal and omitted as well. The downstream `RequestChunkRadius` callback also omits a write error caused by that typed remote disconnect. The raw `Disconnect` packet remains in the capture. Other writes before a close, library errors, resource-pack derivation errors, and all other error kinds remain recorded and block an automatic pass. The report preserves termination counts without automatically treating them as protocol failures. The developer must still inspect them and may mark the session `fail` when their timing or cause is abnormal.

The report derives revision, timestamps, client and upstream versions, protocol IDs, traffic counts, resource-pack counts, and safe error-kind counts from the capture. It omits addresses, packet payloads, error messages, player identifiers, content keys, resource-pack metadata, decrypted assets, and the text of capture limitations because a dynamic limitation may contain a pack identifier. It retains only the limitation count. Review the JSON before uploading it. Keep the working capture local and sensitive by default. If a project document needs to cite a raw capture, archive that capture unchanged in its own private repository in [BedrockDebugProxy-Captures](https://github.com/BedrockDebugProxy-Captures), attach it to the `capture-archive` release, verify the repository privacy and archive SHA-256, then cite the release URL. Never use a local capture path as an evidence citation. Retain the local copy until the archive has been verified. Follow the full [capture citation workflow](../AGENTS.md#capture-evidence-citations).

If an anomaly exists, use `-Result fail`. If a server or required flow could not be tested, use `-Result incomplete` and the applicable `not_observed` check. Never omit a failed or unavailable baseline silently. A report is evidence of one observed session, not a guarantee for other servers or later revisions.

Generate candidate reports under the ignored `validation/local/<REVISION>/` directory. Upload the per-server sanitized JSON files as pull request evidence without adding them to the candidate commit. For an official release, package every report into the single `validation.json` release asset described below. Committing a report would change the pull request head or release revision after the tested binary was stamped. Keep any long-term archive as a release asset or in a deliberate later documentation-only record that preserves the original `tested_revision`.

Do not commit `.bdpcap`, raw captures, authentication state, resource-pack keys, or third-party assets.

Release validation always uses `--decrypt-resource-packs`. When an offered pack is encrypted, the capture must contain one successful decrypted archive for that pack, zero decryption errors, and the report must include `resource_pack_decryption=pass`. A missing key, unsupported format, or partial decryption makes the report incomplete or failing. For routine development smoke tests, decryption remains opt-in unless the change specifically covers that path.

## Release gate

Every official release requires one authenticated Go `golem network` session and a passing report tied to the validated runtime revision for each baseline server. Complete the offered packs, reach spawn, and quit immediately. Do not move, interact with lobby entities or forms, or enter minigames. The release process does not require a retail Minecraft client. Keep local player simulation journals separate from public-server reports. Decrypt every encrypted offered pack. CubeCraft has no separate repeated risk-acknowledgement gate. See [the current maintainer decision](decisions/0018-minimal-spawn-release-validation.md).

- The Hive
- Galaxite
- Lifeboat
- Mineville Zeqa (`experience:Mineville Zeqa`)
- Enchanted (`experience:Enchanted [Skyblock]`)
- CubeCraft (`experience:CubeCraft`)

For each server, check connection, authentication, offered resource packs, spawn, both traffic directions, packet decoding, clean closure, and unexplained protocol or decode errors. Do not assume the six servers use the same packet order, timing, optional packets, software, or infrastructure.

For CubeCraft, use the normal read-only session and do not require `risk_acknowledged=pass`. The public policy warning remains in force and the workflow does not imply that CubeCraft has granted an exception.

A baseline failure starts an investigation. The agent must determine whether the cause is a proxy bug, protocol misunderstanding, valid server behavior, or an external outage, then fix an in-scope bug, run focused checks, rebuild the stamped binary, and rerun every affected report. Do not add a server-specific workaround merely to make the release matrix green. If an external condition prevents testing after safe fixes and retries, retain an `incomplete` report and ask the maintainer only when a human decision or unavailable authority is required.

After generating all six reports for one runtime revision, run
`tools/check-release-readiness.ps1 -Revision <40-character-commit>`. It checks that every required label has a passing report with automatic and manual gates for that exact revision, including encrypted-pack decryption. It does not replace review of the local captures by the agent.

### CLI session workflow

Use the stamped Go network client with device authentication and `--decrypt-resource-packs`. It completes the initial login, offered packs, and spawn before reading the scenario. For release validation, provide just `quit`. Follow server-initiated Transfers needed to finish joining the selected Experience. Do not select lobby forms or items. Use a single approved account session at a time.

```powershell
.\bin\bedrock-engineering-suite.exe golem network `
    --server "experience:The Hive" `
    --auth device `
    --capture .local\validation\the-hive `
    --decrypt-resource-packs `
    --validation-report validation\local\<REVISION>\the-hive.json `
    --server-label "The Hive" `
    --validation-result pass `
    --input .local\validation\the-hive.jsonl
```

Create `.local\validation\the-hive.jsonl` with this content:

```jsonl
{"op":"quit"}
```

The client reaches lobby spawn before reading the `quit` line. Its passing report is still limited to the packets observed in that capture. Do not open a retail client unless a separate visual or gameplay claim is explicitly in scope.

The client automatically supplies `cli_session=pass` and `authenticated_upstream=pass` only when the session spawned and closed cleanly. Release validation does not claim post-spawn stability. A passing report also requires capture integrity, both traffic directions, decoded packets, completed artifact output when enabled, and successful decryption of every encrypted offered pack. Enchanted form review and child-route coverage remain part of pack acquisition, not the six-server release report. CLI reports establish the observed protocol flow, not retail rendering, input handling, or gameplay. Release notes must identify this evidence type.

### Documentation-only release delta

If a candidate is created after the live matrix, the existing reports may be reused without changing their
`tested_revision` when the committed diff from the validated runtime revision contains only Markdown documentation
and changes to the two allowlisted release tools. This is an explicit evidence-preserving exception, not permission
to edit report facts. The validated revision must be an ancestor of the candidate, and the checker verifies that the diff contains only
Markdown files in the root release documents or `docs/`, plus `tools/check-release-readiness.ps1` and
`tools/create-validation-bundle.ps1`.

Run the gate with both revisions:

```powershell
.\tools\check-release-readiness.ps1 `
    -Revision <candidate-40-character-commit> `
    -ValidatedRevision <runtime-40-character-commit>
```

The release notes and audit record must identify the candidate and validated runtime revisions. Any change to
product code, tools outside the allowlist, workflows, configuration, generated files, or another non-approved path
requires a fresh exact-revision matrix. The exception still requires a clean tree, quality gate, build, CI,
documentation review and the normal release and backup checks.

## Release validation bundle

Keep one sanitized JSON report per observed server or route in the ignored local validation directory. The GitHub release publishes those reports together in one `validation.json` asset. Generate the bundle after the release readiness gate passes with `tools/create-validation-bundle.ps1`.

The bundle uses the `bedrockdebugproxy.validation-bundle.v1` schema.

| Field | Meaning |
| --- | --- |
| `schema` | The fixed bundle schema identifier. |
| `release_tag` | The release tag that owns the asset. |
| `report_count` | The number of report entries. |
| `reports` | An array of entries with `file` and `report` fields. |

Each `report` field contains the complete original report object with the existing `bedrockdebugproxy.validation.v1` schema. The generator preserves each report's result, evidence and `tested_revision`. It does not combine separate routes or change report facts. The filename distinguishes multiple reports that share a `target_server`, such as the normal and Prison sessions in v0.2.1.

Older releases retain the number of reports that were actually attached at publication. Do not create a missing report to make the count uniform. The bundle count must match its report array and the source reports included in the release.

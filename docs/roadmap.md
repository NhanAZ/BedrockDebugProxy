# Bedrock Engineering Suite roadmap

## Product objective

Build one toolkit that can replace the Minecraft Bedrock workflows users currently need from the eleven reference projects below. The target covers protocol and transport work, proxying, capture, analysis, import and export, world reconstruction, server testing and AI-agent automation. General-purpose Wireshark features outside Minecraft Bedrock are not part of the target.

| Area | Reference projects |
| --- | --- |
| Proxy and routing | bedrock-crustaceans/gateway, CloudburstMC/ProxyPass, Kas-tle/ProxyPass, SculkCatalystMC/ProxyPass |
| Protocol implementation and clients | Sandertv/gophertunnel, PrismarineJS/bedrock-protocol |
| Capture and server tools | bedrock-tool/bedrocktool |
| Packet inspection and debugging | EndstoneMC/spyglass, trippleawap/gophertunnel-debug, JackNoordhuis/MinecraftPacketDebugger |
| Bedrock packet analysis | Wireshark |

The project already has a proxy, canonical captures, a packet viewer, CLI analysis and export, MCP, Golem network mode, a Windows desktop app and initial GolemAgent integration. Treat these as the baseline. Add work for verified gaps and new capabilities.

## How to use this roadmap

- Each unchecked leaf item is one commit. Its commit includes the smallest coherent code, tests, documentation and audit evidence needed for that item.
- Parent checkboxes are epics. Check a parent only when all of its child items are complete. Parent items do not represent commits.
- Keep the suggested commit subject with each leaf item. Split a leaf before implementation if it cannot be reviewed as one focused commit.
- P0 items establish scope and evidence. P1 items deliver core product capabilities. P2 items expand parity, server coverage and scale. P3 items cover platform expansion and polish.
- The completed competitor crosswalk records each exact revision, license, source behavior, Bedrock scope and BES coverage. Add a new review only when a concrete change needs fresh evidence. Keep each accepted implementation gap as its own commit-sized TODO.
- Do not mark a server, protocol or feature supported because an adapter compiles. Require an exercised workflow and a versioned support entry.
- This roadmap has no calendar estimates. Complete tasks in listed order unless a dependency or security issue changes the priority.
- Before a maintainer authorizes roadmap execution, identify the first unchecked leaf whose dependencies are complete and send its model handoff. Wait for the maintainer to select that model and reasoning effort in Codex and confirm readiness. Complete one TODO per authorization. After it is done, recommend the next eligible TODO and wait again. See the [roadmap execution handoff](../AGENTS.md#roadmap-execution-handoff).

## Codex model recommendations

Each unchecked leaf TODO ends with a suggested Codex model and reasoning effort. These settings are starting points for completing that one commit. They do not replace source review, project quality gates or evidence requirements.

- `gpt-6.2-sol` at `medium` is recommended for focused documentation, examples and bounded regression work.
- `gpt-6.2-sol` at `high` is recommended for contained implementation work with several affected call sites or tests.
- `gpt-6.3-astra` at `high` is recommended for protocol research, cross-package changes, server integrations and broad compatibility work.
- `gpt-6.3-astra` at `xhigh` is recommended for architecture decisions, authentication, untrusted file formats, runtime installation, transport state or other work where a mistaken assumption could affect security or evidence integrity.

Use the exact model identifier shown in the Codex selector. If an identifier is unavailable later, choose the closest current model with the same reasoning effort. Raise the effort when implementation reveals unresolved protocol, security or compatibility uncertainty. Keep the TODO's scope to one commit.

## P0. Establish the target and verify the gaps

### P0-A. Complete the eleven-project parity review

- [x] **P0-A01. Compare all eleven reference projects with the current suite.** Commit `docs: record current Bedrock feature parity audit`. The completed source review is in [parity-audit-2026-12-20.md](research/parity-audit-2026-12-20.md). It records each upstream HEAD and license, current BES coverage, confirmed gaps, implementation decisions and deliberate exclusions. The audit found no reason to create a separate implementation task for SculkCatalyst packet mutation, retail-client decoder hooks, a lossy replacement ring buffer, Xbox session broadcasting, arbitrary packet replay or general Wireshark protocols.

The old P0-A02 through P0-A13 audit queue has been removed. Do not create a new competitor-audit task unless a concrete code or workflow change makes a fresh comparison necessary. Every accepted gap from the review now has an implementation task below. Golem server adapter compatibility remains a separate concern because each server exposes different hooks, versions and test surfaces.

### P0-B. Keep one verified Golem target ledger

The Bedrock Wiki active-software page reviewed on 2026-12-20 lists Allay, Altay, Amber, BasaltBE, BetterAltay, Chorus, Cloudburst, Cloudburst Nukkit, Dragonfly, Endstone, JSPrismarine, LeviLamina, Lumi, Nukkit PetteriM1 Edition, Nukkit-MOT, PowerNukkitX, PumpkinMC, Serenity and Vedrock. Its status for PocketMine-MP conflicts with this repository's existing integration. Treat the [wiki list](https://wiki.bedrock.dev/servers/server-software#active-software) as discovery input. Verify current status from each upstream before implementing an adapter. The existing PocketMine-MP and Axolotl-PM companion is inventoried and consolidated through P0-E and P1-E, not duplicated as a new P2-A adapter.

- [ ] **P0-B01. Verify one server support ledger.** Commit `research: verify Bedrock server adapter targets`. Put all candidates in one table with upstream URL, immutable revision, license, maintenance status, Bedrock protocol, extension surface, local test route and Golem integration status. Mark unsupported or unverified facts explicitly. Do not make a no-op adapter for a project without a supported extension point. [Codex `gpt-6.3-astra` / high]
- [ ] **P0-B02. Order adapter implementation by usable test evidence.** Commit `docs: prioritize Golem server adapters`. Rank confirmed active targets by user impact, supported extension surface, protocol compatibility and repeatable disposable test setup. Keep every confirmed active target in the ledger. [Codex `gpt-6.3-astra` / high]

This ledger replaces separate research-only tickets for every server. The first implementation commit for each adapter still records its exact upstream revision, license, server version and exercised test path as part of that change.

### P0-C. Pin the current protocol and agent baseline

The current source review in [parity-audit-2026-12-20.md](research/parity-audit-2026-12-20.md) confirms the current protocol implementation and the absence of a supported public Go session API or TypeScript agent SDK. Keep those facts in the implementation tasks instead of leaving generic audit tickets open.

- [ ] **P0-C01. Record current runtime and agent contracts.** Commit `docs: record protocol and agent baseline`. Name the exact Bedrock version and protocol, CLI/MCP schemas, authentication rules, platform support and public package surfaces. Link existing tests and docs. This is a baseline record, not another competitor audit. [Codex `gpt-6.2-sol` / medium]
- [ ] **P0-C02. Choose the versioned protocol runtime model.** Commit `research: choose Bedrock version runtime model`. Compare codecs embedded in the main build with separately installed, signed suite runtimes. Build a small proof of concept for the current protocol and one candidate older protocol. Measure build size, startup behavior, update and rollback safety, desktop packaging, and consistent use from CLI, proxy, Golem, MCP and public APIs. Record the selected model and its security and maintenance costs before defining the manifest. [Codex `gpt-6.3-astra` / xhigh]

### P0-D. Verify account-backed target routes

These are feasibility decisions. Do not describe Realm or friend-session APIs as supported until their source, authentication, permissions and current behavior are verified. Keep credentials and private target data out of research fixtures.

- [ ] **P0-D01. Verify the Bedrock Realm discovery and join route.** Commit `research: verify Bedrock Realm target support`. Inspect current first-party references and the client behavior needed to list and join one explicitly selected Realm. Record endpoint provenance, token audience and scopes, version requirements, error cases, policy constraints and whether the route is stable enough to support. If the evidence does not establish a supported route, mark Realm selection blocked and keep it out of implementation promises. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P0-D02. Verify the Xbox friend-session join route.** Commit `research: verify friend-session target support`. Determine what identifier the operator must supply, where it comes from, which authenticated service route resolves it, and whether an explicit join is supported. Do not enumerate friends, persist session tokens or capture private service responses. If the route cannot be verified, mark it blocked and retain direct server targets and any independently verified routes as the supported scope. [Codex `gpt-6.3-astra` / xhigh]

### P0-E. Plan the GolemAgent repository consolidation

GolemAgent remains a PocketMine-MP and Axolotl-PM companion adapter. Consolidating its repository does not make its PHP plugin a universal adapter for other server software. Keep this work separate from the multi-server adapter ledger in P0-B.

- [x] **P0-E01. Inventory GolemAgent at its current upstream revision.** Commit `research: audit GolemAgent consolidation scope`. Review every source, build file, fixture, example, action, scenario, data contract, dependency, license and workflow at the exact revision. Map each capability to existing BES code and tests. Classify it as migrate, retain as a PMMP/Axolotl adapter, replace with a shared Golem capability, or exclude with a reason. Record mailbox authority and trusted-script boundaries. The pinned file and commit audit is in [the GolemAgent research note](research/roadmap-feasibility-2026-12-20.md#golemagent-repository-consolidation).
- [x] **P0-E02. Define the monorepo migration and compatibility plan.** Commit `docs: plan GolemAgent consolidation`. Use `integrations/golemagent`, preserve the historical subtree and retain the existing plugin namespace, data directory and `bedrockdebugproxy.golem.v1` contract. Keep the MIT runtime source external and pinned. Reuse the existing CLI, MCP and desktop mailbox workflows. Replace standalone DevTools automation with suite-owned checks. Keep the PMMP/Axolotl adapter separate from adapters for other server software. See [the migration decisions](research/roadmap-feasibility-2026-12-20.md#golemagent-repository-consolidation).

## P1. Deliver versioned Bedrock profiles and stable agent contracts

### P1-A. Manage Bedrock version profiles

- [ ] **P1-A01. Define the Bedrock version profile schema.** Commit `feat: define Bedrock version profiles`. Model the exact game version, release channel, protocol number, compatible suite runtime, supported features, platform artifacts and support state. Allow multiple game versions to map to one runtime where verified. Do not use a raw protocol number as the primary user selection. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-A02. Generate the version catalog from verified builds.** Commit `build: generate Bedrock version catalog`. Include only suite runtimes whose provenance, checksums and signatures pass the selected runtime policy. Fail catalog generation when metadata is incomplete or contradictory. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-A03. Resolve an exact pinned version profile.** Commit `feat: resolve pinned Bedrock version profile`. Resolve an installed compatible runtime or return an unsupported-version error before network activity. Never silently fall forward to another profile. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-A04. Add CLI version-profile selection.** Commit `feat: add CLI Bedrock version profiles`. Accept a supported Bedrock game version or profile ID. Show the protocol number as related metadata and test defaults, pinning and invalid values. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-A05. Add the desktop version selector.** Commit `feat(desktop): select Bedrock version profile`. Show exact game versions, release channel, protocol number, support state and installed status. Let the user select an installed profile or start a verified download. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-A06. Install and verify the selected suite runtime.** Commit `feat: install selected Bedrock runtime`. Resolve only the selected profile's suite artifact. Verify its signature and checksum before atomic installation and leave active profiles untouched on failure. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P1-A07. Add profile update, removal and rollback.** Commit `feat: manage Bedrock runtime profiles`. Keep existing profiles until the operator removes them. Validate new downloads before activation and allow returning to a previously installed supported profile. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P1-A08. Add desktop runtime profile controls.** Commit `feat(desktop): manage Bedrock runtime profiles`. Use the shared profile manager to list, install, update, remove and roll back runtimes. Show download and verification failures without changing the active profile. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-A09. Record the selected profile in session and capture provenance.** Commit `feat(capture): record Bedrock version profile`. Store the game version, protocol number, suite runtime identity and decoder revision. Preserve raw bytes when the profile is missing or unsupported. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-A10. Test profile consistency across current interfaces.** Commit `test: cover Bedrock version profile consistency`. Verify that CLI, desktop, Golem network and MCP resolve the same pinned profile and reject unsupported profiles without changing capture evidence. Add public API checks with the API conformance suite in P2-E03. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-A11. Document the profile lifecycle and support states.** Commit `docs: document Bedrock version profiles`. Explain installed, downloadable, supported, security-only and archived profiles, exact artifact verification and rollback behavior. [Codex `gpt-6.2-sol` / medium]

The protocol inventory from P0-C01 and runtime decision from P0-C02 determine which profiles can be added. Add one checkbox per verified runtime implementation, not one per game release when several releases share that runtime. Each implementation commit must include packet definitions, version gates, transport behavior, fixtures, release mapping and a supported-version note. Profile selection alone does not add protocol support.

### P1-B. Stabilize Golem and agent contracts

- [ ] **P1-B01. Define the Golem adapter envelope.** Commit `feat(golem): version adapter handshake`. Specify protocol version, adapter identity, server identity, request IDs, capabilities, replies, events and typed failures. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-B02. Define common Golem action schemas.** Commit `feat(golem): define shared action schemas`. Cover player lifecycle, movement, chat, controlled commands, inventory, equipment, attributes, effects and entity links. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-B03. Add Golem adapter conformance fixtures.** Commit `test(golem): add adapter conformance suite`. Cover handshake, supported and unsupported actions, timeout, disconnect, restart and event ordering. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-B04. Preserve PMMP behavior against the new contract.** Commit `test(golem): pin PMMP adapter compatibility`. Run current scenarios through the conformance suite and keep exact PMMP versions in the result. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-B05. Define versioned machine-readable CLI schemas.** Commit `docs: define agent CLI schemas`. Specify JSON and JSON Lines formats, exit codes, error types, pagination, limits and version policy. [Codex `gpt-6.2-sol` / medium]
- [ ] **P1-B06. Make CLI errors and exit codes contract-tested.** Commit `test(cli): cover agent error and exit contracts`. Test success, invalid input, authentication required, cancellation, partial output and interrupted work. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-B07. Version MCP tool contracts.** Commit `feat(mcp): version agent tool schemas`. Document capabilities, authentication behavior, cancellation, resource limits and compatibility handling. Session tools must accept or report the exact Bedrock version profile and never silently select a different one. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-B08. Add MCP compatibility tests.** Commit `test(mcp): cover versioned agent contracts`. Exercise old and current tool clients against the supported compatibility window. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-B09. Keep authentication policy aligned.** Commit `test(auth): cover CLI Golem and MCP policy parity`. Cover selected account, cache age, missing credentials, expiry and non-interactive execution. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-B10. Publish the supported agent API.** Commit `docs: publish versioned agent API`. Declare CLI JSON, MCP and supported Go APIs as the agent interface and state their versioning and migration rules. [Codex `gpt-6.2-sol` / medium]
- [ ] **P1-B11. Add a typed Go agent SDK.** Commit `feat(api): add typed Go agent SDK`. Wrap only stable supported operations, use context cancellation, preserve structured errors and include contract tests. Session calls carry an explicit profile ID or an explicit current-default selection. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-B12. Add agent integration examples.** Commit `docs: add tested CLI MCP and SDK examples`. Run each example against synthetic data in CI or a deterministic local test. [Codex `gpt-6.2-sol` / medium]

### P1-C. Close the highest-impact packet inspection gaps

The source comparison is in [parity-audit-2026-12-20.md](research/parity-audit-2026-12-20.md). Complete these commits after the current runtime baseline in P0-C01 is recorded. Keep the existing shared Go parser as the validity authority. Each item includes tests for both CLI and viewer behavior when both use the feature.

- [ ] **P1-C01. Filter on typed nested event fields.** Commit `feat(analysis): filter on typed nested event fields`. Add a bounded JSON Pointer predicate with explicit `exists`, `missing`, `null`, string, number, boolean and array behavior. Reject type-incompatible comparisons. Test malformed pointers, absent fields, nulls, escaped keys, large inputs and identical results in CLI and browser. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-C02. Filter by observed network endpoints.** Commit `feat(analysis): filter by source and destination endpoints`. Add address and port predicates for events that actually store endpoints. Cover IPv4, IPv6, absent endpoints, ports, boolean combinations and viewer controls. Never infer endpoints from packet payloads. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-C03. Link decoded fields and measured byte spans both ways.** Commit `feat(viewer): link packet fields and byte spans`. Clicking a JSON value with one or more measured spans selects the span. Clicking a span focuses and announces its JSON path. Keep unmeasured values unlinked. Verify keyboard operation, large arrays, repeated values, truncated previews and decode failures in a clean browser build. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-C04. Export selected byte ranges in common formats.** Commit `feat(viewer): export selected packet bytes`. Support hex dump, continuous hex, UTF-8 text, C array and base64 for the exact selected range. Show offset and length, handle invalid UTF-8 explicitly, and never modify the capture blob. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-C05. Build filters from visible packet data.** Commit `feat(viewer): apply filters from packet details`. Add Apply as Filter actions for supported event metadata and measured scalar fields, plus suggestions sourced from the verified capture. Use the shared Go parser as the validity authority. Test unknown fields and preserve the current filter if a new expression is invalid. [Codex `gpt-6.2-sol` / high]

### P1-D. Manage versioned BDS test instances

BDS is a protocol test target, not a Golem server-side adapter. Use it to exercise the network client and proxy against official Bedrock Dedicated Server builds. Keep the BDS server version separate from the client version profile and record both in every test result. Keep each server version, world, settings and process isolated. The initial source study is in [roadmap-feasibility-2026-12-20.md](research/roadmap-feasibility-2026-12-20.md). The Bedrock-OSS version index is a candidate metadata source, not a binary mirror or an already approved dependency.

- [ ] **P1-D01. Verify BDS version catalog sources.** Commit `research: verify BDS test version sources`. Review Bedrock-OSS/BDS-Versions and official Minecraft download endpoints at exact revisions. Record stable and preview coverage, Windows and Linux availability, link reachability, hash provenance, update behavior and data license. Treat community metadata as discovery input until its right to reuse is established. Do not store BDS binaries in Git. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-D02. Define the local BDS build catalog.** Commit `feat(server): define verified BDS build catalog`. Store exact BDS version, channel, platform, official download URL, source metadata revision, expected size and available source checksum. Reject incomplete or contradictory entries. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-D03. Download and validate a selected BDS build.** Commit `feat(server): install selected BDS build`. Download only the selected Windows or Linux artifact into a local cache, compute and record SHA-256, validate archive paths and limits, and leave existing builds untouched on failure. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P1-D04. Create isolated BDS test instances.** Commit `feat(server): create isolated BDS test instances`. Give each instance its own executable reference, configuration, world directory, port allocation and logs. Keep user worlds and secrets outside managed test directories. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P1-D05. Manage BDS instance process lifecycle.** Commit `feat(server): manage BDS test process lifecycle`. Start, detect readiness, stop and clean up processes with bounded timeouts. Surface startup errors, port conflicts, unsupported operating systems and forced termination in diagnostics. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P1-D06. Exercise Golem network mode against BDS.** Commit `test(golem): validate network sessions against BDS`. Run deterministic connection, login, resource-pack and spawn scenarios against selected compatible BDS builds. Record exact server and client profile versions. Report only network observations that Golem can verify. Do not claim BDS supports a server-side Golem adapter. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P1-D07. Use managed BDS instances from the existing CLI test workflow.** Commit `feat(cli): use managed BDS test instances`. Let existing Golem network workflows select a local managed BDS instance and report typed lifecycle failures. Do not add a one-purpose download command. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-D08. Expose BDS lifecycle through MCP.** Commit `feat(mcp): manage BDS test instances`. Add versioned tools to select installed builds, create isolated instances, start or stop them and read bounded diagnostics. Keep all process control behind the shared server manager. [Codex `gpt-6.3-astra` / high]
- [ ] **P1-D09. Add desktop controls for BDS test instances.** Commit `feat(desktop): manage BDS test instances`. Let the user select a build, create an isolated instance, start or stop it and inspect its log through the shared server management contract. [Codex `gpt-6.2-sol` / high]
- [ ] **P1-D10. Publish the BDS test compatibility matrix.** Commit `docs: publish BDS test compatibility matrix`. Map exact BDS builds and platforms to client version profiles and exercised flows. Mark unavailable historical downloads and untested combinations explicitly. [Codex `gpt-6.2-sol` / medium]

### P1-E. Consolidate GolemAgent into the suite

This epic depends on the decisions in P0-E and on the versioned Golem contracts in P1-B. Complete P1-E01 before P1-E02 so the build only reproduces reviewed source and runtime inputs. P1-E03 depends on P1-B01 and P1-B02. P1-E04 depends on P1-B03 and P1-B04. CLI, MCP and desktop integration use the contracts in P1-B05 through P1-B09. Keep the PHP companion as a PMMP/Axolotl-specific adapter. Preserve the security boundary that mailbox write access grants server authority and that trusted PHP scripts are not a sandbox. Keep code, notices, fixtures and build provenance together.

- [x] **P1-E01. Import the GolemAgent source with provenance.** Commit `build(golem): import GolemAgent adapter source`. Bring the selected source revision into the in-tree adapter path from P0-E02. Preserve author and copyright notices, the GPL-3.0-or-later terms, the separate MIT runtime license and the original subtree history where practical. Update `THIRD_PARTY_NOTICES.md` in the same change. Do not import build outputs or authentication state.
- [x] **P1-E02. Reproduce the pinned PHP runtime build.** Commit `build(golem): reproduce the pinned PMMP runtime`. Build the Golem runtime and companion PHAR from the exact lock revision and reviewed patch. Verify source hashes and build inputs. Test clean build, modified-source rejection and missing-toolchain diagnostics. The corrected patch and lock produced both PHAR files from the pinned runtime, verified all 46 source hashes, rejected a modified source and reported a missing Git tool. Disposable-server behavior remains under P1-E04.
- [x] **P1-E03. Preserve the v1 mailbox contract.** Commit `docs(golem): preserve GolemAgent mailbox contract`. Keep the plugin namespace, data folder and `bedrockdebugproxy.golem.v1` schema unchanged. The current Go mailbox client already exposes ordered requests, structured results and simulation evidence. Do not add a second translation layer until the shared Go Golem contract in P1-B exists. End-to-end plugin behavior remains subject to P1-E04.
- [ ] **P1-E04. Preserve PMMP and Axolotl behavior in conformance fixtures.** Commit `test(golem): cover migrated PMMP adapters`. Test supported actions, startup readiness, mailbox permissions, malformed and interrupted requests, restart recovery, journal integrity and trusted-script boundaries against exact supported server versions. [Codex `gpt-6.3-astra` / high]
- [x] **P1-E05. Reuse the existing CLI mailbox workflow.** Commit `docs(cli): reuse GolemAgent mailbox workflow`. The existing `golem --data` and scenario JSONL paths already use the v1 mailbox. The in-tree build helper supplies the pinned server plugins. Do not add a CLI installer for a server process the suite does not own. The mailbox and CLI input regressions remain covered by `internal/golem/client_test.go` and `cmd/bedrock-engineering-suite/golem_test.go`.
- [x] **P1-E06. Reuse MCP simulation mode with the migrated adapter.** Commit `docs(mcp): reuse GolemAgent simulation mode`. `golem mcp --data` already exposes the v1 mailbox as the `simulate` tool and preserves the local server-authority boundary. MCP does not install or manage plugins in a separate server. The simulation and argument behavior remain covered by `TestGolemMCPSimulation` and `TestGolemMCPUsage` in `cmd/bedrock-engineering-suite/golem_mcp_test.go`.
- [x] **P1-E07. Reuse the desktop Golem form with the migrated adapter.** Commit `docs(desktop): reuse GolemAgent mailbox workflow`. The desktop form already launches the CLI with the selected mailbox path and exposes its structured output. The form does not install plugins into a separate server. Argument wiring is covered by `commands.test.mjs` and `workspace.spec.mjs` under `internal/viewer/web/desktop`.
- [x] **P1-E08. Migrate GolemAgent build, test and user documentation.** Commit `docs: migrate GolemAgent workflows into the suite`. Document the in-tree adapter, supported PMMP and Axolotl versions, runtime provenance, mailbox security boundary, scenarios and migration from the standalone repository.
- [ ] **P1-E09. Publish the migrated adapter through the suite release workflow.** Commit `build(release): package the Golem server adapter`. Build reproducible source and PHAR artifacts with required notices and hashes. Verify that release artifacts match the tested adapter and exact server support matrix. [Codex `gpt-6.3-astra` / high]
- [x] **P1-E10. Redirect and archive the standalone repository.** Commit `docs: archive standalone GolemAgent repository`. Confirm that the in-tree source and build guide are pushed to `main`, update the former README with the source and usage links, then archive the former repository. Existing tags and release assets remain historical records. Future PHAR distribution is tracked separately in P1-E09.

## P2. Expand Golem and feature coverage

### P2-A. Implement server software adapters

Each row is one adapter commit. The GolemAgent/PocketMine-MP and Axolotl-PM adapter migration is tracked in P1-E. BDS is a network test target in P1-D, not a plugin adapter. For every other row, check the current upstream revision, license, server version, Bedrock protocol and documented extension surface. Record those facts in the adapter change, implement only a supported integration, and pass P1-B03 against a disposable server. Do not claim one fork supports another fork unless both pass their own compatibility suite.

| TODO | Server software | Commit subject |
| --- | --- | --- |
| [ ] P2-A01 | Allay | `feat(golem): add Allay adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A02 | Altay | `feat(golem): add Altay adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A03 | Amber | `feat(golem): add Amber adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A04 | BasaltBE | `feat(golem): add BasaltBE adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A05 | BetterAltay | `feat(golem): add BetterAltay adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A06 | Chorus | `feat(golem): add Chorus adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A07 | Cloudburst | `feat(golem): add Cloudburst adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A08 | Cloudburst Nukkit | `feat(golem): add Cloudburst Nukkit adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A09 | Dragonfly | `feat(golem): add Dragonfly adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A10 | Endstone | `feat(golem): add Endstone adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A11 | JSPrismarine | `feat(golem): add JSPrismarine adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A12 | LeviLamina | `feat(golem): add LeviLamina adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A13 | Lumi | `feat(golem): add Lumi adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A14 | Nukkit PetteriM1 Edition | `feat(golem): add Nukkit PetteriM1 Edition adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A15 | Nukkit-MOT | `feat(golem): add Nukkit-MOT adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A16 | PowerNukkitX | `feat(golem): add PowerNukkitX adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A17 | PumpkinMC | `feat(golem): add PumpkinMC adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A18 | Serenity | `feat(golem): add Serenity adapter` [Codex `gpt-6.3-astra` / high] |
| [ ] P2-A19 | Vedrock | `feat(golem): add Vedrock adapter` [Codex `gpt-6.3-astra` / high] |

If implementation research proves that a project has no supported server-side extension point, keep the adapter item blocked and create one separate commit for the best supported Golem network workflow. Do not ship a no-op or placeholder adapter. Keep server-side assertions explicitly unavailable until an adapter can observe them.

### P2-B. Close capture and proxy gaps confirmed by the parity review

Each item comes from the source comparison in [parity-audit-2026-12-20.md](research/parity-audit-2026-12-20.md). P2-B03 and P2-B04 depend on the source-preserving frame model in P2-B02. P2-B05 depends on both file readers. P2-B07 and P2-B08 depend on P2-B06. P2-B09 must cite protocol evidence for every accepted reliability class. P2-B10 depends on the Golem conformance contract in P1-B03. Offline file import is separate from passive live interface capture in P3-B.

- [ ] **P2-B01. Navigate explicit ProxyPass correlations.** Commit `feat(viewer): navigate explicit ProxyPass correlations`. Show other records with the same nonzero imported correlation identifier and compatible session scope. Show the source value and preserve original event order. Never pair records from proximity or timing. [Codex `gpt-6.2-sol` / high]
- [ ] **P2-B02. Define the source-preserving frame import model.** Commit `feat(import): define source-preserving frame records`. Preserve the original file identity, exact frame bytes, link type, interface ID, timestamp precision, record order and source offset. Keep unsupported link types visible and avoid creating inferred network headers. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-B03. Import classic PCAP files.** Commit `feat(import): read classic PCAP files`. Support verified byte orders, timestamp resolutions and supported link types. Test malformed headers, truncated records, invalid lengths, large files and exact frame-byte preservation. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-B04. Import PCAPNG files.** Commit `feat(import): read PCAPNG files`. Preserve section and interface identity, per-interface timestamp resolution, packet order and exact bytes. Test supported block types, multiple interfaces, malformed lengths, truncation and unsupported link types. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-B05. Analyze imported frames as bounded RakNet observations.** Commit `feat(import): analyze RakNet frames offline`. Decode only supported link, IP, UDP and RakNet layouts. Preserve encrypted, malformed and unknown bytes with source-frame references. Do not synthesize missing headers or change source timestamps. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-B06. Re-decode imported BTCP records with an explicit profile.** Commit `feat(import): decode BTCP with selected Bedrock profile`. Require an exact installed profile because the BTCP header does not declare a Bedrock protocol. Preserve original BTCP records and record the operator override and decoder revision. Keep unknown and partially decoded records visible. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-B07. Derive map and skin views from decoded BTCP captures.** Commit `feat(import): derive map and skin views from BTCP`. Feed verified decoded events to existing map and skin workflows. Link each output to source records and identify missing protocol context or omitted source packets. Do not decrypt resource packs or replay a session. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-B08. Derive supported world views from decoded BTCP captures.** Commit `feat(import): derive world views from BTCP`. Feed verified decoded events to world reconstruction. Preserve provenance and identify unavailable context or omitted source packets. Keep resource-pack decryption on the existing current-connection path. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-B09. Expand evidence-backed RakNet reassembly and sequence views.** Commit `feat(analysis): trace RakNet fragment and acknowledgement relations`. Add only protocol-confirmed split reliability classes. Show ACK/NACK relations only when connection, endpoint and sequence evidence is unambiguous. Keep conflicts and ambiguity in diagnostics. Do not report socket write or acknowledgement as proof of game-level delivery. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-B10. Isolate concurrent proxy clients.** Commit `feat(proxy): support isolated downstream sessions`. Give each client independent upstream state, account lifecycle, transfer chain, resource-pack negotiation and capture identity. Test concurrent login, transfer, cancellation, malformed input and one client's disconnect while another remains active. Keep the default single-client behavior configurable until the multi-client flow is verified. [Codex `gpt-6.3-astra` / xhigh]



### P2-C. Strengthen world reconstruction at scale

- [ ] **P2-C01. Measure current world-export resource use.** Commit `test(world): benchmark large capture reconstruction`. Record wall time, peak memory, temporary disk and dataset shape without adding real captures. [Codex `gpt-6.2-sol` / medium]
- [ ] **P2-C02. Test deterministic multi-capture precedence.** Commit `test(world): cover conflicting capture overlays`. Cover overlapping blocks, chunks, entities and block entities, with selected overlay order and provenance. [Codex `gpt-6.2-sol` / medium]
- [ ] **P2-C03. Bound and report large-export limits.** Commit `feat(world): report reconstruction resource limits`. Add a limit only when baseline evidence justifies it. Make reached limits visible and test cancellation and cleanup. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-C04. Validate `.mcworld` with an independent reader.** Commit `test(world): verify exported world archive`. Use a synthetic fixture and verify metadata, chunks, NBT, palette references and provenance without launching Minecraft. [Codex `gpt-6.2-sol` / high]
- [ ] **P2-C05. Add a regression for unresolved custom registry entries.** Commit `test(world): preserve unresolved custom states`. Confirm unknown names and permutations remain explicit and no missing state is written as a guessed vanilla block. [Codex `gpt-6.2-sol` / medium]
- [ ] **P2-C06. Preserve custom-dimension height and bounds.** Commit `feat(world): retain custom dimension bounds`. Record source-backed minimum and maximum Y per dimension, propagate them through composition and export, and leave missing bounds unresolved. Cover mixed captures, conflicts and unsupported save-format bounds. [Codex `gpt-6.3-astra` / high]

### P2-D. Add missing world and target workflows

The world and render gaps are confirmed in [parity-audit-2026-12-20.md](research/parity-audit-2026-12-20.md). External save import must follow the boundaries in [world-save.md](research/world-save.md) and [decision 0024](decisions/0024-world-save.md). P2-D04 depends on P2-D03. P2-D05 and P2-D06 depend on P2-D04. P2-D07 depends on P2-D05 and P2-D06. Account-backed target work can proceed only if its matching P0-D feasibility gate passes. Keep private target data out of diagnostics and captures unless it is an observed protocol value.

- [ ] **P2-D01. Render a reconstructed world to a top-down PNG.** Commit `feat(world): render observed worlds to PNG`. Render only observed chunks. Use textures from the local world and packs already present beside it. Mark missing chunks and unresolved custom textures visibly. Test synthetic terrain, custom blocks, dimensions and incomplete coverage. [Codex `gpt-6.2-sol` / high]
- [ ] **P2-D02. Stitch observed map art from item frames.** Commit `feat(world): stitch item-frame map art`. Join only map tiles whose item-frame coordinates and facing direction are known. Preserve unplaced tiles separately. Test walls, floors, ceilings, gaps, duplicate map IDs and unknown orientation. [Codex `gpt-6.2-sol` / high]
- [ ] **P2-D03. Inspect external Bedrock save containers.** Commit `feat(world): inspect external Bedrock saves`. Open an explicitly selected world folder or `.mcworld` archive read-only. Validate archive paths and database files, show metadata and supported record types, and leave all source files untouched. Test malformed archives and databases. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-D04. Read supported external metadata and raw records.** Commit `feat(world): read external Bedrock world records`. Convert only documented, fixture-backed metadata and LevelDB records into a source-aware intermediate model. Preserve unknown database keys and record bytes. Reject unsupported save and chunk versions with a structured report. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-D05. Map external dimensions and block palettes.** Commit `feat(world): map external Bedrock block states`. Map supported dimensions, palette entries and block states without guessing unresolved states. Report unsupported registry and height metadata. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-D06. Import external entities and block entities.** Commit `feat(world): import external world actors`. Decode supported entity and block-entity NBT records with source provenance. Preserve unknown tags and report unsupported actor records. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-D07. Merge compatible imported Bedrock worlds.** Commit `feat(world): merge compatible Bedrock saves`. Require explicit coordinate offsets and deterministic conflict precedence. Preserve source-world provenance. Reject incompatible dimensions, palettes or save versions with a precise report. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-D08. Add explicit Realm selection when P0-D01 passes.** Commit `feat(target): add explicit Realm selection`. Use only the verified route and shared authentication policy. Require the operator to choose a specific result. Do not store Realm lists, private names or tokens in captures. Cover expired authentication and service failures. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P2-D09. Add explicit friend-session targets when P0-D02 passes.** Commit `feat(target): support explicit friend session IDs`. Accept one validated user-supplied ID through CLI and desktop. Do not enumerate friends or store session tokens. Test malformed IDs, authorization errors and expiry. [Codex `gpt-6.3-astra` / xhigh]

### P2-E. Publish supported protocol and agent APIs

These APIs close the supported embedding and automation gaps without turning the project into a general-purpose mutable packet library. The TypeScript SDK uses the agent-facing contract. The Go session API exposes supported connection and observation workflows.

- [ ] **P2-E01. Publish a versioned Go client session API.** Commit `feat(api): publish Go Bedrock client sessions`. Expose target selection, authentication source, context cancellation, typed errors, connection lifecycle, exact Bedrock version profiles and read-only observations through public packages. Keep protocol adapters replaceable and document supported profiles. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-E02. Publish a versioned Go listener API for server integrations.** Commit `feat(api): publish Go Bedrock listener sessions`. Expose listener lifecycle, client identity, packet observation and server-side Golem attachment points. Keep account material and raw capture storage owned by the host application. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-E03. Add public API conformance tests and examples.** Commit `test(api): cover public Go session contracts`. Exercise exact profile selection, unsupported profiles, login, timeout, cancellation, disconnect, transfer, unknown packet IDs and malformed payloads with synthetic fixtures and a disposable test server. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-E04. Publish a typed TypeScript agent SDK.** Commit `feat(api): publish TypeScript agent SDK`. Wrap only versioned CLI, MCP and capture operations. Preserve structured errors, cancellation, pagination, authentication ownership and exact Bedrock version profiles. Do not expose arbitrary packet construction or send hooks. [Codex `gpt-6.3-astra` / high]
- [ ] **P2-E05. Document language, protocol and compatibility support.** Commit `docs: publish agent SDK support matrix`. Map Go API, TypeScript SDK, CLI and MCP operations to exact protocol and platform support. Add runnable synthetic examples and state that neither SDK is drop-in compatible with another project's library API. [Codex `gpt-6.2-sol` / medium]

## P3. Extend the GUI across platforms and polish interaction

The desktop app remains the primary Windows GUI. Keep the shared packet viewer and standalone browser viewer available while native support expands.

- [ ] **P3-A01. Define the desktop platform support matrix.** Commit `docs: define desktop platform support`. Record build toolchains, native dependencies, signing, dialogs, authentication and process lifecycle requirements for Windows, Linux and macOS. [Codex `gpt-6.2-sol` / medium]
- [ ] **P3-A02. Build the Linux desktop target in CI.** Commit `build(desktop): add Linux target`. Use the existing shared UI and declare supported distributions and packaging format. [Codex `gpt-6.2-sol` / high]
- [ ] **P3-A03. Implement Linux file and process integration.** Commit `feat(desktop): add Linux native workflow integration`. Cover dialogs, paths, subprocess shutdown, logs and authentication handoff. [Codex `gpt-6.2-sol` / high]
- [ ] **P3-A04. Smoke-test Linux capture workflows.** Commit `test(desktop): exercise Linux capture lifecycle`. Open a capture, start and stop a synthetic task, inspect diagnostics and export a result. [Codex `gpt-6.2-sol` / medium]
- [ ] **P3-A05. Build the macOS desktop target in CI.** Commit `build(desktop): add macOS target`. Add packaging and signing checks for the supported architecture. [Codex `gpt-6.2-sol` / high]
- [ ] **P3-A06. Implement macOS file and process integration.** Commit `feat(desktop): add macOS native workflow integration`. Cover dialogs, paths, subprocess shutdown, logs and authentication handoff. [Codex `gpt-6.2-sol` / high]
- [ ] **P3-A07. Smoke-test macOS capture workflows.** Commit `test(desktop): exercise macOS capture lifecycle`. Open a capture, start and stop a synthetic task, inspect diagnostics and export a result. [Codex `gpt-6.2-sol` / medium]
- [ ] **P3-A08. Check CLI-to-GUI feature coverage.** Commit `docs: add desktop workflow coverage matrix`. Map existing CLI and agent workflows to desktop controls and add one TODO per missing supported GUI workflow. [Codex `gpt-6.2-sol` / medium]
- [ ] **P3-A09. Add shared accessibility regressions.** Commit `test(desktop): cover keyboard and accessibility workflows`. Cover keyboard-only navigation, focus return, screen reader names, contrast, zoom and narrow layouts across the shared UI. [Codex `gpt-6.3-astra` / high]
- [ ] **P3-A10. Verify Bedrock version profiles across desktop platforms.** Commit `test(desktop): cover Bedrock profiles on supported systems`. Test installed profiles, download errors, pinning and rollback on each supported OS. [Codex `gpt-6.2-sol` / high]

### P3-B. Add passive capture and an observed live map

- [ ] **P3-B01. Define passive-capture support by operating system.** Commit `docs: define passive capture support`. Record required permissions, interfaces, link types, packaging dependencies, redistribution terms and known limits for Windows, Linux and macOS. Compare user-installed and bundled dependencies. Include an unavailable state when capture APIs cannot be installed. [Codex `gpt-6.3-astra` / high]
- [ ] **P3-B02. Capture selected interface frames without modifying traffic.** Commit `feat(capture): add passive interface capture`. Require explicit interface selection and record exact link-layer bytes, timestamps, interface metadata and truncation state. Keep proxy capture independent. Test permission failure, interface loss, cancellation and high event rates with synthetic or loopback traffic. [Codex `gpt-6.3-astra` / xhigh]
- [ ] **P3-B03. Show live reconstructed chunks in desktop.** Commit `feat(desktop): show observed live world map`. Render only chunks and blocks present in the active capture. Mark unknown areas, custom palette uncertainty, dimension and view limits. Do not generate seed terrain or issue extra server requests. [Codex `gpt-6.3-astra` / high]
- [ ] **P3-B04. Bound live-map memory and report incomplete areas.** Commit `feat(world): bound live map cache`. Define explicit eviction and size policy, expose when observations leave the live view, and test that the canonical capture still contains the original events. [Codex `gpt-6.3-astra` / high]

## P3. Release evidence

- [ ] **P3-R01. Publish a Bedrock and server compatibility table.** Commit `docs: publish release compatibility matrix`. Include Bedrock version profiles, protocol numbers, suite builds, operating systems, BDS builds and Golem server adapters. [Codex `gpt-6.2-sol` / medium]
- [ ] **P3-R02. Verify suite runtime artifacts from the version catalog.** Commit `test(release): verify Bedrock runtime metadata`. Check exact filenames, signatures, hashes, platform and embedded profile identity. [Codex `gpt-6.3-astra` / high]
- [ ] **P3-R03. Record selected client and server builds in release evidence.** Commit `docs: record Bedrock builds in release validation`. Link each six-server report to the exact Bedrock profile, suite runtime and server build used. [Codex `gpt-6.3-astra` / high]
- [ ] **P3-R04. Publish parity status for each release.** Commit `docs: report Bedrock feature coverage`. State which audited workflows are complete, partial, blocked or untested. Never claim full replacement while a committed P0 or P1 capability is still open. [Codex `gpt-6.2-sol` / medium]

## Recommended execution order

1. Complete P0-C01 and P0-C02 before defining the version profile catalog. The eleven-project source audit in P0-A01 is complete.
2. Complete P0-D01 and P0-D02 before promising Realm or friend-session targets. Complete P0-B01 and P0-B02 to rank other server adapter work by current support and repeatable test evidence. GolemAgent source migration and pinned PHAR build are complete. Keep disposable-server validation in P1-E04 and release distribution in P1-E09.
3. Complete P1-A in dependency order. This establishes launcher-style Bedrock version profiles and one pinned runtime model across CLI, desktop, proxy, Golem and MCP.
4. Complete P1-B contracts so Golem and agent workflows have a stable interface. Complete P1-D01 through P1-D05 to create isolated BDS test instances.
5. Complete P1-C01 through P1-C05. They close the highest-impact packet filtering and byte navigation gaps.
6. Complete P1-E03 and P1-E04 after the shared Golem contracts are stable. Source consolidation and the pinned build are complete. Complete P1-D06 through P1-D10 and validate Golem network mode against BDS.
7. The existing CLI, MCP and desktop workflows already serve the in-tree adapter through its unchanged v1 mailbox. Complete P1-E04 with a disposable PMMP or Axolotl server before packaging the plugin in P1-E09. P1-E10 completed the standalone repository redirect and archive. Then start one other P2-A adapter selected by P0-B02 per commit.
8. Complete P2-C large-world baselines and save integrity work before adding external save inputs. Work through P2-B import tasks in dependency order, then P2-D world tasks and target tasks whose P0 feasibility gates passed, then P2-E API tasks.
9. Complete P3 platform work and passive capture after the shared workflow is stable. Evaluate each platform's capture dependency and redistribution terms before packaging. Keep release evidence current after each supported protocol or platform change.

## Quota-sized work rule

When only a small amount of quota is available, pick the first unchecked task in the highest priority group whose dependencies are complete. Before implementation, send the TODO's model handoff and wait for the maintainer to confirm that the recommended model and reasoning effort are selected. Finish only that task, run its focused validation and the required project gate, then commit it with the listed subject. Update the checkbox and evidence in the same commit. After completion, present the next eligible TODO with its recommended model, reasoning effort and commit subject. Do not start it until the maintainer confirms the next handoff.

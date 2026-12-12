# Protocol update workflow

## Purpose

Minecraft Bedrock protocol updates are evidence changes, not dependency-refresh chores. A successful compile only proves that local APIs still type-check. It does not prove packet IDs, field order, optional fields, version gates, login, encryption, compression, resource-pack transfer, spawn, or compatibility with different server implementations.

Use this workflow for a gophertunnel upgrade, a new Bedrock release, a packet definition change, or a regression that first appears after either one.

## Automated release signal

The [`check-mojang-protocol.yml`](../.github/workflows/check-mojang-protocol.yml) workflow checks the latest non-prerelease GitHub Release in [Mojang/bedrock-protocol-docs](https://github.com/Mojang/bedrock-protocol-docs) each week and can be run manually. It compares the release tag and any network protocol version stated in the release notes with the baseline in this document. When either value differs, it opens one deduplicated issue containing the release URL and resolved tag commit.

The workflow is a notification mechanism only. It does not copy schemas, update dependencies, edit packet code, or claim that a protocol update is required. Treat its issue as a report to triage, verify the release tag and schemas, record research evidence, and then follow the update procedure below. A release issue does not replace focused tests or the live validation gates.

Issue deduplication ignores pull requests and API records that do not contain a `title` field.

The network protocol value may be plain digits or enclosed in balanced Markdown italic, bold, or inline-code markers. A missing or malformed value remains `unknown`. Generated issue tables preserve the actual baseline and release values, resolved commit, and UTC publication time. The script tests mock every API request and issue post, including a protocol-only change with an unchanged game-version tag.

## Current baseline

The current baseline uses the stable Bedrock 1.26.70 protocol schema, protocol 2259, and client metadata for Bedrock 1.26.70. Mojang's stable 1.26.70 changelog records 35 packet changes: 7 added, 2 removed, and 26 changed. The in-tree composite codec includes the reviewed 1.26.70 support while preserving the project's packet observation hooks. Preview-only 1.27.0 changes remain excluded. See [the 1.26.70 protocol review](research/protocol-1.26.70.md), the previous [1.26.66 protocol review](research/protocol-1.26.66.md), and the historical [1.26.60 and 1.26.61 protocol review](research/protocol-1.26.60-1.26.61.md).

The [stable recheck on 2026-10-19](research/stable-protocol-review-2026-10-19.md) is retained as the previous baseline review. The 2026-11-01 review superseded its protocol selection with the released 1.26.60/1.26.61 evidence. The 2026-11-09 and 2026-11-24 reviews extend the metadata baseline to 1.26.62 and 1.26.66 without changing the protocol ID or packet codec.

The protocol watcher compares the Mojang schema version and protocol rows below. It does not compare the advertised client version, so future stable metadata releases will still be reported even when the protocol ID is unchanged.

| Component | Pinned value | Evidence |
| --- | --- | --- |
| Go toolchain | `go1.27.5` | `go.mod` toolchain directive and [the GO-2026-7052 remediation](audits/AUDIT-0280-go-1.27.5-net-http-vulnerability.md) |
| gophertunnel | Declared as `v1.61.0`; in-tree composite includes reviewed merged `v1.62.0` maintenance code, selected 1.26.70 protocol support, 1.26.70 client metadata, focused NBT and empty-pack backports, and local compatibility patches | `go.mod`, `third_party/gophertunnel/BEDROCKDEBUGPROXY_PATCH.md`, and [the 1.26.70 protocol review](research/protocol-1.26.70.md) |
| gophertunnel source | `283a5a97dfe65da94bcc0b401807f6aefa9e72ee`, `481f3bd138766304a73d7a0412a47a87acec15ed`, `b8bd7357c24fcba3e32f940d1afb1d3b4e43b96d`, merged `v1.62.0` at `7a556a07335b663744b50d38062636ad8283f314`, selected 1.26.60 support at `8c30047d86617a56e1f1871e3a1d47ec4f670d99`, NetherNet login validation at `531fd12d9a67985af5fa9552e88745350da87bfb`, packet corrections at `d4836105abdc5de0496cf62b69413a591af5f8fb`, string-enum helper at `9a1b0b460a14a052c8900ba929db14c700f352e0`, and 1.26.70 support at `50defa730ee5f2e77ad2bf3973d3bdc9a3ac05ba` | Stable base, reviewed feature and correction commits, and focused upstream protocol revisions |
| Bedrock protocol | `2259` | Mojang `bedrock-protocol-docs` release `v1.26.70`, immutable commit `c4d38cbcd57c2428306073643a07278142021f0f`, and `minecraft/protocol/info.go` |
| Mojang schema version | `1.26.70` | Latest non-prerelease `bedrock-protocol-docs` release at `c4d38cbcd57c2428306073643a07278142021f0f` |
| Bedrock game version | `1.26.70` | Official stable `v1.26.70` release and `minecraft/protocol/info.go`; [scope and uncertainty](research/protocol-1.26.70.md) |
| go-raknet | `v1.15.2-0.20260705184311-0d1fd09e2cf6`, with the reviewed upstream handshake-cache mutex and retained local patches | `go.mod` and `third_party/go-raknet/BEDROCKDEBUGPROXY_PATCH.md` |
| go-nethernet | `v1.0.27-0.20261027203254-60826b5e5a8f`, with its required Pion versions | Root and replacement-module `go.mod` files, [the 1.26.66 protocol review](research/protocol-1.26.66.md), and the upstream The Hive candidate-prefix fix |
| Capture schema | `bedrockdebugproxy.capture.v1` | `internal/capture/schema.go` |

Run `bedrock-debug-proxy version` to report the protocol and game version compiled into a binary. Record the binary output, commit, target Minecraft version, and server software with every live capture used as update evidence.

## Required evidence

Do not add or change a packet ID, field, type, serialization order, version gate, required sequence, or compatibility workaround from intuition. For each material change, record:

- the exact claim being implemented
- source URLs and immutable revisions or release versions
- the protocol version covered by each source
- whether the evidence is a definition, executable implementation, test, packet capture, or observed server behavior
- disagreements and the reason for choosing one interpretation
- remaining unknowns and how raw capture preserves them

Prefer authoritative runtime evidence and primary source definitions. Cross-check at least two independent sources when practical. Use the catalog below to select sources with different origins instead of counting forks or generated outputs as independent agreement.

Source agreement is not enough when all sources may share an outdated assumption. A live capture can confirm bytes and ordering for one server and version, but it does not prove that every valid server must behave identically.

## Protocol reference catalog

Record the exact revision, release, file path, protocol version, access date when useful, and license for every source used to support a wire claim. The repository name alone is not evidence.

| Source | Primary role in a protocol review | Review caution |
| --- | --- | --- |
| [Mojang bedrock-protocol-docs](https://github.com/Mojang/bedrock-protocol-docs) | Official released packet schemas, IDs, fields, and version metadata | Match the release tag to the target game version. The files are specifications under Mojang's stated terms, not project source to copy. |
| [Sandertv gophertunnel](https://github.com/Sandertv/gophertunnel) | Selected Go session and protocol implementation | Inspect both stable and relevant development branches. Preserve documented local patches when importing changes. |
| [Sandertv go-raknet](https://github.com/Sandertv/go-raknet) | Selected RakNet transport implementation | RakNet behavior does not prove Bedrock packet layout. Preserve the local GUID patch. |
| [Cloudburst Protocol](https://github.com/CloudburstMC/Protocol) | Independent Java packet codecs and protocol metadata | Generated metadata may lag an official release. Resolve version disagreements against primary evidence. |
| [PrismarineJS bedrock-protocol](https://github.com/PrismarineJS/bedrock-protocol) and [minecraft-data](https://github.com/PrismarineJS/minecraft-data) | JavaScript codecs, relay behavior, and multi-version data | Protocol definitions may be split across repositories and may lag the newest release. |
| [Endstone spyglass](https://github.com/EndstoneMC/spyglass) | Windows Bedrock client packet decode diagnostics | Diagnostic output is observed evidence for the exercised flow, not a complete definition. |
| [Endstone endstone](https://github.com/EndstoneMC/endstone) | Bedrock Dedicated Server integration and runtime behavior | BDS call sites show implementation behavior but may not expose raw wire details. |
| [Endstone endweave](https://github.com/EndstoneMC/endweave) | Cross-version translation and explicit version gates | Translation code can contain compatibility policy rather than a canonical layout. |
| [axolotl-pm PocketMine-MP](https://github.com/axolotl-pm/PocketMine-MP) | PHP server call sites and packet handling behavior | Pair it with its protocol library at a matching revision. |
| [axolotl-pm BedrockProtocol](https://github.com/axolotl-pm/BedrockProtocol) | PHP packet serializers and protocol structures | Confirm its advertised Minecraft and protocol version before using a definition. |
| [Altay](https://github.com/altayofficial/Altay) | Alternate PocketMine-derived server behavior | Establish fork lineage so inherited code is not counted as independent confirmation. |
| [BetterAltay](https://github.com/BetterAltayBedrock/BetterAltay) | Additional PocketMine-derived server behavior | Establish fork lineage and local modifications before treating it as separate evidence. |
| [Endstone protocol-dumper](https://github.com/EndstoneMC/protocol-dumper) | Extracted Bedrock Dedicated Server protocol metadata | Record the exact BDS build used to generate the output. |
| Owner-authorized captures | Actual ordered bytes, timing, directions, and server-specific behavior | A capture proves only the exercised version, server, route, and flow. Retain raw evidence. |

## Update procedure

### 1. Establish a clean baseline

Start from a clean working tree and a passing commit. Run:

```powershell
.\tools\quality.ps1
go run .\cmd\bedrock-debug-proxy version
```

Preserve at least one verified capture from the current build for comparison. Record which parts have only automated coverage and which have live client or server validation.

### 2. Define the smallest update scope

Identify whether the required change belongs in the dependency version, the Bedrock adapter, the capture model, or documentation. Do not combine a protocol bump with unrelated refactoring, capture schema changes, new features, or cleanup.

Before adding local protocol code, search the installed dependency and existing adapters for the same functionality. Prefer a supported upstream API or a narrow adapter over a second packet implementation.

### 3. Build an evidence table

Create or update a note under `docs/research/` before coding. One row per claim is sufficient.

| Claim | Protocol version | Source and revision | Independent check | Decision | Confidence |
| --- | --- | --- | --- | --- | --- |
| Example packet field is optional after field X | Exact ID | Definition link | Capture or second implementation | Gate or retain unknown bytes | Confirmed, inferred, or unknown |

If sources disagree, stop and classify the difference. Check protocol versions, experiments, feature flags, optional fields, transport boundaries, server-specific workarounds, and generated-code lag. Do not select a source merely because it is easiest to copy.

### 4. Apply the focused change

For a dependency bump, inspect the upstream diff between the old and new revisions. Pay particular attention to:

- `minecraft/protocol/info.go`, packet pools, packet IDs, and codecs
- login, encryption handshake, compression negotiation, and batching
- unknown and invalid packet handling
- `minecraft.Network`, `PacketFunc`, `ReadPacket`, `Context`, and `Latency` extension points
- resource-pack announcements, download paths, chunking, content keys, and listener delivery
- authentication, transfer, and spawn behavior

Preserve BedrockDebugProxy observation hooks and raw evidence boundaries. If an upstream API no longer exposes a required boundary, document the fidelity loss before choosing a fork or compatibility layer.

### 5. Add focused automated evidence

Run the full quality gate and add tests proportional to the changed behavior. Protocol work commonly needs:

- encode and decode round trips for changed packets or structs
- exact binary fixtures for IDs, field order, optionals, and version gates
- malformed and truncated input tests that retain raw bytes and decode errors
- login and spawn flow coverage
- compression, encryption, batching, and framing boundary checks
- no-pack, single-pack, multi-pack, RakNet, HTTP, and encrypted resource-pack cases when affected
- capture verification and analysis of unknown or partially decoded packets

Do not update a fixture from new output without independently proving that the new bytes are correct.

### 6. Synchronize BedrockPackArchive

After BedrockDebugProxy passes its focused protocol checks, update the private [NhanAZ-Tools/BedrockPackArchive](https://github.com/NhanAZ-Tools/BedrockPackArchive) checkout before declaring the protocol update complete. Inspect both working trees first and preserve unrelated changes. Update the consumer's protocol baseline, importer compatibility checks, synthetic fixtures, and documentation for the new producer protocol. If the archive contract does not change, still add or extend a compatibility check that imports a synthetic BedrockDebugProxy fixture and records why no importer code change was needed.

Run the relevant BedrockPackArchive formatting, tests, build, importer, and compatibility checks using that repository's documented commands. Keep its commit separate, cross-reference the BedrockPackArchive and BedrockDebugProxy SHAs in the BedrockDebugProxy audit record, and push the paired private change when the related BedrockDebugProxy change is published. Do not copy real captures, content keys, or decrypted third-party packs into the consumer repository.

### 7. Validate across real server categories

Automated tests do not replace interoperability testing. Exercise the categories relevant to the change:

- an owner-controlled Bedrock Dedicated Server
- a Featured Experience when the flow can be tested safely
- a Creator Experience
- another server implementation or public Other Server

For each target, record the server category and known software or infrastructure, login and resource-pack flow, protocol ID, first failure or divergence, expected result, and capture path. Do not require optional packets to arrive in the same order across targets unless the protocol evidence proves that ordering.

At minimum, verify connection, resource-pack negotiation, spawn, bidirectional packet forwarding, graceful disconnect, final capture verification, and `analyze` output. If a target fails, retain the raw capture and compare the earliest divergent packet or library error before adding a workaround.

### 8. Review regressions before workarounds

When a bug appears after an update, first re-check packet IDs, field order, optional fields, version gates, decode boundaries, compression negotiation, and assumptions inherited from the old version. Determine whether it affects one server category or all tested implementations.

A compatibility workaround requires evidence of valid behavior that the normal path cannot represent. It must be narrow, documented, tested, and visible in capture metadata when it changes fidelity or interpretation.

### 9. Commit and request human validation

Keep the dependency bump, adapter fix, and unrelated cleanup separate when they can be reverted independently. Update the research note and baseline table in the behavior-changing commit.

After each protocol, networking, or resource-pack commit, give the developer a concrete test plan. Name the target categories, exact flow, packets or events to observe, expected result, and capture or log to return on failure. Report automated and live validation separately.

## Completion gate

A protocol update is complete only when:

- every changed wire claim has traceable evidence
- source disagreements are resolved or explicitly marked unknown
- raw, unknown, malformed, and decoded observations remain representable
- the full quality gate passes
- focused fixtures and regression tests pass
- dependency and source licenses remain compatible and provenance is updated
- the compiled protocol and game version are visible in CLI and capture metadata
- the private BedrockPackArchive protocol baseline and compatibility checks are updated and pass, with both repository commits recorded
- required live test categories have results, or the missing validation is explicitly reported as pending

If the protocol evidence is insufficient, preserve the bytes and uncertainty and stop. Do not guess in order to make the update appear complete.

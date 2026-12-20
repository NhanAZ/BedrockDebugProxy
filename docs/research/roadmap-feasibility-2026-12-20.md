# Roadmap feasibility evidence, 2026-12-20

This note records the first evidence pass for the protocol profile, BDS test server, account-backed target, PCAP and world-save roadmap changes. It does not approve dependencies, source reuse, public service access or distribution of server binaries. Open decisions remain in [roadmap.md](../roadmap.md).

## Bedrock version profiles

The parity audit reviewed BES at `f6bfc3f3bce005a824feb908cb38f6ef19e600fe` with native Bedrock 1.26.70 and protocol 2259. It found one current in-tree protocol implementation. The current tree does not establish how multiple protocol implementations should be packaged or updated.

Do not define the version catalog around a runtime architecture before comparing embedded codecs with separate suite runtimes. A proof of concept must show that the current profile and one older profile can be selected deterministically through the same shared runtime contract. Protocol number remains metadata for users. The selectable profile is the exact Bedrock game version and its verified suite runtime.

## BDS version source candidate

The [Bedrock-OSS/BDS-Versions repository](https://github.com/Bedrock-OSS/BDS-Versions/tree/59184b5a5ea79c928bad9b5741ecfba9844bfac6) was checked at revision `59184b5a5ea79c928bad9b5741ecfba9844bfac6` on 2026-12-20. Its [README at that revision](https://github.com/Bedrock-OSS/BDS-Versions/blob/59184b5a5ea79c928bad9b5741ecfba9844bfac6/README.md) describes an automatically updated history and gives download URLs from the Minecraft site. It lists Stable 1.26.71.1 and Preview 1.27.0.22 for Linux and Windows.

The per-version metadata is a catalog, not a binary mirror. The [Linux 1.26.71.1 record](https://github.com/Bedrock-OSS/BDS-Versions/blob/59184b5a5ea79c928bad9b5741ecfba9844bfac6/linux/1.26.71.1.json) records a build ID, date, size, SHA-1 and URL under `minecraft.net`. The Windows record has the equivalent fields. Historical links may stop working if the official CDN removes a file. The official [BDS download page](https://www.minecraft.net/en-us/download/server/bedrock) documents Windows and Ubuntu distributions but does not provide the historical catalog used by the community index.

Treat this repository as a source-discovery candidate until P1-D01 checks its current license, metadata provenance, historical coverage and link reachability. Do not copy metadata without a compatible license decision or mirror BDS binaries in the BES repository. When an operator downloads a build, compute and record a local SHA-256 and retain the exact source metadata revision.

## Realm and friend-session routes

The [community Bedrock Realms API reference](https://wiki.sasgaming.net/wiki/Minecraft:Bedrock_Realms_API) was checked on 2026-12-20. It describes HTTP list and join routes and Xbox Live authentication. The page marks itself `Exclusive` and `WIP`. No first-party public API contract for Realm or friend-session selection was established during this review.

This evidence is not enough to promise a stable supported service API. P0-D01 and P0-D02 must verify current first-party references, exact authentication audiences and scopes, permission behavior, version compatibility and policy constraints. Until those gates pass, Realm and friend-session support remain uncommitted. Do not enumerate friends or store private service responses or tokens in captures.

## GolemAgent repository consolidation

The [NhanAZ-Plugins/GolemAgent repository](https://github.com/NhanAZ-Plugins/GolemAgent/tree/526b5dd4c52c17272a2e507550326c7ffb056825) was checked at revision `526b5dd4c52c17272a2e507550326c7ffb056825` on 2026-12-20. Its [README](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/README.md) describes a PHP companion plugin for PocketMine-MP and Axolotl-PM. It builds separate `Golem.phar` and `GolemAgent.phar` artifacts from a pinned Golem 0.7.0 runtime at `18c86ea25b1d67fa9ceb6079c46ade2f8f99fc31`, applies a tracked compatibility patch and checks a runtime lock before enabling.

The README describes a private mailbox with readiness data, request and response directories, trusted scripts and an append-only simulation journal. The request schema is `bedrockdebugproxy.golem.v1`. It states that write access to the mailbox grants administrative authority and that trusted PHP scripts run with plugin-level authority rather than in a sandbox. Preserve these boundaries during any migration.

The repository includes a [GPL version 3 license](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/LICENSE) for GolemAgent source and a separate [MIT license](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/GOLEM-LICENSE.txt) for the upstream Golem runtime. The [runtime lock](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/runtime-lock.json) pins its source revision and patch identity. Keep those notices distinct from suite and dependency licensing. The README says the repo was split from the `dev/golem-agent` subtree and that the original Go bridge and scenarios remain in BedrockDebugProxy history. The [tracked compatibility patch](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/golem-0.7.0.patch) contains changes to the upstream runtime.

### File and change inventory

The source tree at revision `526b5dd4c52c17272a2e507550326c7ffb056825` contains `src/Agent.php`, `src/Actions.php`, `src/Behaviour.php`, `src/Personality.php` and `src/View.php`. It also contains `tests/smoke.php`, `tests/behaviour-smoke.php`, `tests/personality.php`, `examples/basic.jsonl`, `plugin.yml`, `build.php`, `runtime-lock.json`, `golem-0.7.0.patch`, `GOLEM-LICENSE.txt`, and `LICENSE`. The repository has DevTools configuration and workflows as repository automation. The pre-split copies of the PHP source, fixture files, build script, plugin manifest, lock and patch are in this repository's history before commit `0aeed7f`.

The post-split source changes that affect the imported runtime are limited to reviewed commits in the current repository history. Commit [`2123d3f`](https://github.com/NhanAZ-Plugins/GolemAgent/commit/2123d3f654a662e7b33204b7ac4b10772ee096b9) makes event subscriptions safer for DevTools shading by checking event class loading and catching argument and type errors from optional getters. Commit [`5af59b8`](https://github.com/NhanAZ-Plugins/GolemAgent/commit/5af59b8995759d81559366dd9c540076c9812766) explicitly sets the combat target to survival in the smoke fixture. Commit [`cceb38e`](https://github.com/NhanAZ-Plugins/GolemAgent/commit/cceb38e3eee6b29298a248ffcb73e85e19890def) updates the plugin runtime identity, lock patch identifier and pinned Golem runtime patch for scoreboard packet compatibility. Commit [`526b5dd`](https://github.com/NhanAZ-Plugins/GolemAgent/commit/526b5dd4c52c17272a2e507550326c7ffb056825) increments the plugin manifest to 0.2.1. Other post-split commits adjust packaging, DevTools workflows and documentation. They do not add a separate server adapter or mailbox schema.

### Migration decisions

Place the PHP adapter, fixture, example and self-contained build inputs under `integrations/golemagent`. Preserve `BedrockDebugProxy\\GolemAgent\\Agent`, the plugin data folder, and `bedrockdebugproxy.golem.v1` so installed adapters and existing CLI, MCP and desktop mailbox workflows remain compatible. Keep the upstream Golem runtime source outside the repository, pinned to `18c86ea25b1d67fa9ceb6079c46ade2f8f99fc31`, verify the existing source hashes and patch before build, and ship the applicable MIT notice with the PHAR. Use the suite root GPL-3.0-or-later license for the plugin source and PHAR.

Do not copy the standalone repository's DevTools workflows as-is. They depend on separately managed external workflows. Validate the PHP plugin through the suite's pinned CI workflow and local quality script. Keep PHP syntax, deterministic personality tests, disposable-server behavior tests, PHAR packaging and runtime-lock rejection coverage in the suite's normal checks. The existing Go CLI, MCP and desktop commands already consume the mailbox contract. Integration work should reuse those paths and update their setup and security guidance rather than introduce duplicate request transports.

This audit is source and history based. The runtime source is not checked out locally, so the current upstream Golem patch could not be applied to the external runtime or used to build the pair of PHAR artifacts during this review. The import must keep that check explicit and must not report a successful runtime build until the exact pinned source and patch have been validated.

Consolidation means moving the companion and its supported workflow under the suite's source and release stewardship. It does not mean one PHP plugin will run on every server software. Treat it as the PMMP/Axolotl server adapter and keep other adapters independent.

### Consolidation execution status

The selected GolemAgent source and its later reviewed source changes are now present under `integrations/golemagent`. The import preserves the original subtree history, plugin namespace, data folder, v1 mailbox schema, runtime lock and separate MIT notice. The suite owns the build helper, PHP checks and setup documentation. The standalone repository now redirects to this path and is archived. Local validation passed PHP syntax, 214 personality assertions and adapter PHAR content checks. The external pinned runtime source is not available in this checkout, so the patch application, runtime source hashes, paired PHAR build and disposable-server behavior remain unverified. Keep those limitations visible until the exact build completes.

## Offline packet capture import and passive capture

The `pcapgo` documentation at [`google/gopacket` revision `b7d9dbd15ae4c4621a62119b0c682dc23061a8bc`](https://github.com/google/gopacket/blob/b7d9dbd15ae4c4621a62119b0c682dc23061a8bc/pcapgo/doc.go) describes PCAP and PCAPNG readers that do not require C libpcap. This is a candidate for offline import only. Dependency maintenance, license, malformed-input behavior, timestamp handling and resource bounds still need review before adoption.

Live interface capture has separate operating-system and packaging constraints. The official [Npcap redistribution terms](https://npcap.com/oem/redist) distinguish redistribution rights from the free/demo edition. P3-B01 must compare user-installed and bundled capture dependencies for each supported operating system before packaging. Offline PCAP/PCAPNG import must not depend on a live capture driver.

## External world saves

The existing [world-save evidence](world-save.md) and [decision 0024](../decisions/0024-world-save.md) establish the current capture-to-world boundaries. External world import is additional work. Before merge is implemented, the reader needs a version support table, read-only fixtures, independent validation, source provenance and an explicit policy for unknown database records. The import path must not silently rewrite an external world or infer unsupported custom states.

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

The repository includes a [GPL version 3 license](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/LICENSE) for GolemAgent source and a separate [MIT license](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/GOLEM-LICENSE.txt) for the upstream Golem runtime. The [runtime lock](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/runtime-lock.json) pins its source revision and patch identity. Keep those notices distinct from suite and dependency licensing. The README says the repo was split from the `dev/golem-agent` subtree and that the original Go bridge and scenarios remain in BedrockDebugProxy history. The [tracked compatibility patch](https://github.com/NhanAZ-Plugins/GolemAgent/blob/526b5dd4c52c17272a2e507550326c7ffb056825/golem-0.7.0.patch) contains changes to the upstream runtime. Do not infer that the entire implementation has been audited from the README. P0-E01 requires a file-level inventory, revision-pinned dependency review, source provenance check and test-path map before code moves.

Consolidation means moving the companion and its supported workflow under the suite's source and release stewardship. It does not mean one PHP plugin will run on every server software. Treat it as the PMMP/Axolotl server adapter and keep other adapters independent.

## Offline packet capture import and passive capture

The `pcapgo` documentation at [`google/gopacket` revision `b7d9dbd15ae4c4621a62119b0c682dc23061a8bc`](https://github.com/google/gopacket/blob/b7d9dbd15ae4c4621a62119b0c682dc23061a8bc/pcapgo/doc.go) describes PCAP and PCAPNG readers that do not require C libpcap. This is a candidate for offline import only. Dependency maintenance, license, malformed-input behavior, timestamp handling and resource bounds still need review before adoption.

Live interface capture has separate operating-system and packaging constraints. The official [Npcap redistribution terms](https://npcap.com/oem/redist) distinguish redistribution rights from the free/demo edition. P3-B01 must compare user-installed and bundled capture dependencies for each supported operating system before packaging. Offline PCAP/PCAPNG import must not depend on a live capture driver.

## External world saves

The existing [world-save evidence](world-save.md) and [decision 0024](../decisions/0024-world-save.md) establish the current capture-to-world boundaries. External world import is additional work. Before merge is implemented, the reader needs a version support table, read-only fixtures, independent validation, source provenance and an explicit policy for unknown database records. The import path must not silently rewrite an external world or infer unsupported custom states.

# AUDIT-0281 - Update stable Bedrock 1.26.70 protocol support

- Commit subject: `Update Bedrock 1.26.70 protocol support`
- Change type: `protocol codec | packet metadata | tests | documentation`
- Runtime impact: `client metadata and packet decode/encode behavior`

## Intent

Advance BedrockDebugProxy from Bedrock 1.26.66 / protocol 2225 to stable Bedrock 1.26.70 / protocol 2259 after reviewing Mojang's released schemas. The pre-update baseline is `aebfc77` (`Patch Go 1.27.5 HTTP vulnerability`), whose quality gate passed before protocol work began.

## Evidence and decisions

- Mojang's stable [`v1.26.70` release](https://github.com/Mojang/bedrock-protocol-docs/releases/tag/v1.26.70) resolves to `c4d38cbcd57c2428306073643a07278142021f0f`. The stable changelog records 35 packet changes: 7 added, 2 removed, and 26 changed.
- The selected MIT-licensed gophertunnel protocol support is [`50defa730ee5f2e77ad2bf3973d3bdc9a3ac05ba`](https://github.com/Sandertv/gophertunnel/commit/50defa730ee5f2e77ad2bf3973d3bdc9a3ac05ba). The port retains the local observation, raw-payload, resource-pack, and VoxelShapes hooks. The MIT string-enum helper used by the new audio and music enums is from [`9a1b0b460a14a052c8900ba929db14c700f352e0`](https://github.com/Sandertv/gophertunnel/commit/9a1b0b460a14a052c8900ba929db14c700f352e0).
- Cloudburst Protocol's independent v2259 codec at [`3d772e045df868c860e9bd48dac7a2a91b03083`](https://github.com/CloudburstMC/Protocol/commit/3d772e045df868c860e9bd48dac7a2a91b03083) was used as an Apache-2.0 cross-check only. No Cloudburst code was copied. Mojang's schema files are subject to the Minecraft EULA; no Mojang schema code was copied.
- `NetworkSettings` now reads and writes the required trailing SCTP recovery profile byte. The local listener sends the upstream-selected `Fast` value.
- New stable packet IDs are registered with their server/client directions, and removed volume-entity IDs no longer decode as typed packets. Unknown raw packets remain representable.
- The protocol-specific field changes include the Text queue boolean, editor-pack bitset, Transfer UI options, managed chat, string environment attributes, audio/music enums, DataStore change records, disc-press input, and virtual-container packets.
- Source disagreements are recorded in [`docs/research/protocol-1.26.70.md`](../research/protocol-1.26.70.md). In particular, the packet-specific MusicPlaybackFailure schema and both implementations assign ID 365; the conflicting developer-note ID 364 is not used. The stable release value is 1.26.70 despite versioned page metadata that says `1.26.70-beta.0`.
- The gophertunnel commit also adds a resource-pack UUID exemption and a captured default VoxelShapes body. Both are excluded: the exemption would change observable pack handling without schema evidence, and BedrockDebugProxy already forwards the server-supplied VoxelShapes packet with its raw bytes.
- Capture schema `bedrockdebugproxy.capture.v1` remains unchanged. Raw packet bytes, order, direction, connection context, and decode failures continue through the existing capture path.

## Validation

- `tools/format.ps1` passed.
- `tools/quality.ps1` passed, including the complete test suite, build, static analysis, module checks, third-party license inventory, viewer checks, and whitespace validation.
- Focused protocol tests cover protocol metadata, new packet IDs and directions, removed registrations, NetworkSettings byte order, Text queue position, resource-pack editor flags, Transfer UI optionals, managed chat, string attributes, audio/music enums, DataStore variants, and PlayerAuthInput fields.
- The vulnerability scan found no vulnerable symbols. Its one module-only finding is GO-2026-6865, which the existing [`AUDIT-0267`](AUDIT-0267-minimal-spawn-release-validation.md) review classifies as unreachable by the project.
- The BedrockPackArchive compatibility version test and documentation were updated. Its exact stamped-producer importer fixture and consumer build checks remain for the paired validation follow-up, [`AUDIT-0282`](AUDIT-0282-paired-protocol-1.26.70-validation.md).
- No live Bedrock client or server session was run. The focused live smoke plan remains pending.

## Limits

The automated fixtures establish the reviewed codec bytes and local producer/consumer compatibility boundary. They do not establish compatibility with every Bedrock client or server category. No live interoperability claim is made.

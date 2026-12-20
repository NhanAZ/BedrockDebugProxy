# Capture analysis and export

Use the [format table](cli.md#inspect-formats) to choose an output. Jump to [filters](#event-inspection), [world saves](#bedrock-world-save), [maps](#observed-map-textures), [byte offsets](#wire-fields), [RakNet reassembly](#raknet-message-reassembly), [Wireshark export](#binary-output), [the viewer](#local-capture-viewer) or [portable archives](#portable-export).

## Live output and saved data

One `run` invocation writes `events.jsonl` and content-addressed blobs throughout the session. It does not hold the complete capture in memory until shutdown. `Ctrl+C` closes and synchronizes the files, finalizes the manifest, and runs integrity verification. Analysis and export commands are optional consumers of that evidence, not required save steps.

Proxy and Golem recordings also create named pack ZIPs, skin and cape PNGs and categorized JSON Lines under `artifacts/` as relevant observations arrive. No extra extraction command is needed. The [folder guide](session-artifacts.md) explains source references, completion status, privacy, limits, and failure behavior. A complete playable world cannot be assumed from the chunks and updates that happened to reach one client.

Counts such as `PlayerSkin`, `PlayerList`, `AddActor`, `LevelChunk`, and `InventoryContent` count packet events. One packet can describe multiple objects, and an object can appear in many packets. These counts are not unique asset or object totals. `resource_pack.archive` counts recorded archive events. The event's blob reference locates the retained archive.

The [terminal guide](cli.md#terminal-output) explains the status labels. At shutdown, read the integrity result and the manifest status independently. An incomplete capture can pass integrity checks. Check the limitation count and use `explain` to read the reasons locally. Verification counters cover scanned events, verified blobs, bytes and the latest sequence. Redirecting `verify` saves JSON separately from these diagnostics.

Live packet summaries are only operator navigation. They are emitted in three-second buckets so a busy session or a resource-pack exchange does not flood the terminal. The complete packet event stream remains in the capture. During upstream login, the console explicitly reports that the resource-pack exchange is intentionally buffered, then reports its elapsed duration before downstream delivery can begin. Pre-spawn raw packet summaries are tracked per hop, so a later transfer hop still shows its login and resource-pack exchange even after an earlier hop reached gameplay. Labels, channels, directions, totals, and selected packet names remain readable without color. Colored output follows PocketMine-MP's semantic logger roles and xterm 256-color terminal mapping. The timestamp uses aqua, informational messages use white, warnings use yellow, and errors use dark red. Packet directions and transfers retain their own navigation colors. Message text keeps the terminal's default foreground.

The proxy allows fifteen minutes per hop for upstream login and resource-pack exchange by default. Adjust this with `--connect-timeout`. Featured experiences may advertise many packs and pace chunk responses across them, so a shorter deadline can abort an active exchange. A timeout is retained as an `upstream.dial_error` event and is not hidden behind an indefinite console wait.

| Output | Minecraft color | Hex |
| --- | --- | --- |
| Timestamp | Aqua | `#5FFFFF` (xterm 87) |
| INFO | White | `#FFFFFF` (xterm 231) |
| Client to server | Aqua | `#5FFFFF` (xterm 87) |
| Server to client | Green | `#5FFF5F` (xterm 83) |
| TRANSFER | Light purple | `#FF5FFF` (xterm 207) |
| WARN | Yellow | `#FFFF5F` (xterm 227) |
| ERROR | Dark red | `#AF0000` (xterm 124) |

The logger roles and terminal values are adapted from [PocketMine-MP MainLogger.php](https://github.com/pmmp/PocketMine-MP/blob/6a7cc02e9dff59b69241aa0bcffdb9903ce86beb/src/utils/MainLogger.php) and [Terminal.php](https://github.com/pmmp/PocketMine-MP/blob/6a7cc02e9dff59b69241aa0bcffdb9903ce86beb/src/utils/Terminal.php), inspected on 2026-09-14. This is a behavioral and palette reference, not a source-code import. Output redirection disables generated color escapes, as does a present `NO_COLOR` environment variable. Color does not carry information missing from the text labels.

## Analysis contract

`bedrock-engineering-suite analyze CAPTURE_DIRECTORY` verifies the capture and then emits one deterministic JSON object. The summary contains generator build identity, configured and negotiated protocol values, session milestones, capture status and completeness, manifest and observed counts, sorted event dimensions, packet combinations, content-addressed artifact totals, resource-pack metadata, grouped errors, and every verifier issue.

The session section reports whether the upstream connected, protocol negotiation completed, spawn completed, and the session closed. It also counts connection and GameData snapshots, raw packet and transport observations, decoded and unknown packets, decode errors, structured-view errors, and all error events. These fields support revision-matched live validation without requiring a report generator to copy sensitive event payloads.

Packet groups are keyed by direction, numeric ID, decoded name, and decode status. Artifact groups distinguish representations such as `packet_payload`, `bedrock_transport_payload`, and `minecraft_resource_pack_archive`. Unique byte totals count a content-addressed blob only once within each representation.

The resource-pack summary deliberately exposes only whether a content key was retained. It does not repeat the key. Raw events remain available through `inspect` when exact evidence is required.

The command exits with status 1 after writing the summary if verification found integrity issues. This allows an AI agent or CI workflow to retain the diagnostic output without treating a damaged capture as valid.

`tools/create-validation-report.ps1` consumes this JSON and emits a smaller sanitized live-session artifact. Run the script separately or use [`golem network --validation-report`](golem-network.md#command) from the repository root. See [`validation.md`](validation.md).

## Human explanation

`bedrock-engineering-suite explain CAPTURE_DIRECTORY` derives Markdown from the same typed summary. Captured text is flattened and escaped from inline code delimiters before rendering. The explanation reports verifier results, manifest limitations, traffic dimensions, resource packs, grouped errors, and the boundary between local integrity and real client or server interoperability.

The explanation is evidence navigation, not a protocol verdict. A valid capture can still show implementation-specific ordering, omitted optional packets, or behavior that requires comparison with the named server software and protocol version.

## Offline import

`bedrock-engineering-suite import (proxypass|pcap2) INPUT NEW_DIRECTORY` converts a local, finished file to a new private v1 session. Choose one format explicitly. The destination must not exist and its parent must exist. Keep the input unchanged. No login, network traffic, remote retrieval, replay or pack extraction occurs. The viewer marks the session **Imported**. Verification checks local integrity. It cannot authenticate the source or establish gameplay completeness.

```powershell
bedrock-engineering-suite import proxypass input.jsonl .\captures\observations
bedrock-engineering-suite inspect --field '/observation/correlation=12' .\captures\observations
bedrock-engineering-suite inspect --stage RECEIVED --field '/blocked=true' .\captures\observations
bedrock-engineering-suite import pcap2 input.pcap2 .\captures\btcp
bedrock-engineering-suite inspect --kind packet.raw --format stats .\captures\btcp
```

The importer validates framing before creating output. The capture ID combines the format and input SHA-256. Sequence 1 is an `import.source` event referencing the complete private source. Keep this session, byte previews and portable exports private. They can contain personal identifiers, keys, chat, login data and third-party content. Export prints a warning and reports `contains_imported_source`. The source and derived packet bodies both use disk space. The importer checks the copy against the preflight digest and verifies the completed session. The original file stays unchanged.

- **proxypass** accepts the Cloudburst v1 writer's UTF-8 JSON Lines with a start timestamp and base64 packets. A final newline is optional. Empty lines after the header are skipped. A malformed final record is an error. The source game version, if present, is limited to 128 bytes. Protocol and game version are source claims in manifest options. Packet data retains the line number, blocked state, optional observation and foreign packet fields. Select fields using `/packet/...`. Channel names are `proxypass.received`, `proxypass.encoded` and `proxypass` for records without an observation. Correlation comes from the source. No pair is inferred.
- **pcap2** accepts bedrocktool BTCP v4 raw DEFLATE streams and v5 S2 blocks. It validates the declared cache boundary without interpreting the embedded ZIP. Packet data includes the one-based record number and stored block length. Direction one means client to server. Time precision is milliseconds. No game version is assumed.

Each packet refers to sequence 1 as its source. A readable header produces a `packet.raw` event with the exact header in `data.header_hex` and a body-only blob. The importer does not decode foreign packet bodies. Unreadable or conflicting headers produce `packet.decode_error` events with the complete unsplit packet when available. A missing byte field has no blob. An empty field has an empty blob. File order is authoritative. The timeline begins at the ProxyPass header time or first BTCP packet. Equal times are retained. A backwards clock is held at the previous time with a visible annotation and a manifest limitation. The original instant remains in `data.source_time`.

The input file and combined expanded packets each have a 16 GiB limit. The packet count limit is 2000000. Each line, stored block and expanded packet is limited to 16 MiB. A limit violation is an error. The command prints a JSON result with the capture ID, source digest, packet, header error and adjusted clock counts. Exit codes are 0 for a verified conversion, 2 for incorrect usage and 1 for file, format, verification or write failure. If a write fails after the destination is reserved, inspect the incomplete directory and retry with a different name. See [ADR 0022](decisions/0022-offline-capture-import.md).

## Event inspection

`inspect` streams event objects as JSON Lines by default. All filters apply together in capture order. Use `help inspect` for the full list.

```powershell
bedrock-engineering-suite inspect --kind packet.decode_error --direction server_to_client --from-sequence 100 --limit 20 C:\path\to\capture
```

| Selection | Semantics |
| --- | --- |
| `--display-filter` | One [boolean expression](#display-filters) over event metadata. Intersects the other filters. |
| `--kind`, `--channel`, `--direction`, `--stage`, `--connection`, `--hop` | Exact recorded values. Zero hop matches all. |
| `--packet`, `--exclude-packet`, `--packet-id`, `--decode-status` | Names are case sensitive. Exclusions repeat. IDs accept decimal or `0x` hex including ID zero. Raw proxy events often have only an ID. |
| `--sequence`, `--parent-sequence` | Select one sequence or direct children of an explicit parent. Zero disables each filter. No inferred relationships. |
| `--sequences` | One comma-separated list of up to 512 positive decimal sequences. Intersects other filters. Duplicate entries match once, in capture order. |
| `--exclude-ids`, `--exclude-connection` | Exclude one list of up to 512 decimal or `0x` packet IDs, or one exact connection. Events without a packet remain eligible for an ID exclusion. |
| `--from-sequence`, `--to-sequence`, `--limit` | Inclusive range instead of a single sequence. Zero means unbounded. Limit counts matching events before formatting. |
| `--since`, `--until` | Elapsed durations from capture start. Start inclusive, end exclusive. Zero disables the bound. |
| `--min-bytes`, `--max-bytes` | Inclusive blob length. An empty blob has size zero. Events without a blob cannot match. |
| `--contains-hex` or `--contains-text` | One exact pattern in the full referenced blob, including across read boundaries. Supply contiguous hex pairs or UTF-8 text, 1 to 65536 bytes after conversion. |
| `--field /pointer=JSON` | Repeat for exact scalar matches inside `event.data`. Use zero-based array indexes and JSON Pointer escapes `~0` and `~1`. The first equals sign separates the path and value. Missing keys differ from null. Number spellings must match exactly. |

The command verifies the complete capture before streaming, even with a limit. Metadata inspection still emits diagnostic results on verifier issues. Blob searches, `fields`, `frames`, `maps`, `world` and binary outputs require successful verification and a finalized manifest (`closed` or `failed`). They open canonical blob paths under a confined capture root and check the size and SHA-256 while reading. Keep input files unchanged during inspection. Invalid arguments exit 2. Verification, read or output failures exit 1. A stream can contain a partial result on failure. Discard it. No matches normally produce an empty selection.

### Display filters

Use the same expression with `inspect --display-filter` and the viewer's **Exact filters > Display filter**. The viewer checks the expression before applying it to the event list, traffic totals and chart navigation. It leaves the current result in place on invalid input. Expressions may contain sensitive names or connection IDs. Keep query URLs and shell history private.

```powershell
bedrock-engineering-suite inspect --display-filter 'failed or (received and frame.len >= 1024 and id != 0x09)' --format summary "<CAPTURE>"
bedrock-engineering-suite inspect --display-filter 'name contains "Move" and not (hop == 2 or sent)' --format stats "<CAPTURE>"
```

Use parentheses to group terms. Precedence from highest to lowest is `not` (`!`), `and` (`&&`), then `or` (`||`). The parser accepts at most 4096 UTF-8 bytes and 256 tokens. A comparison uses a field on the left and a literal on the right.

| Fields | Meaning and operators |
| --- | --- |
| `sent`, `received`, `failed` | Standalone flags. Client to server, server to client, or a packet decode error by kind or decode status. |
| `id`, `frame.number`, `frame.len`, `unread`, `hop` | Packet ID, event sequence, blob bytes, stored packet unread count and hop. Use `==`, `!=`, `<`, `<=`, `>` or `>=` with unsigned decimal or hexadecimal integers prefixed by `0x`. |
| `name`, `status`, `kind`, `stage`, `connection`, `channel`, `severity` | Packet name, decode status or the named event metadata. Use `==`, `!=` or `contains` with a case-sensitive double-quoted JSON string. |

Predicates operate on one event. No blob means `frame.len` is unavailable. No packet means no ID, name, status or unread count. Empty text is unavailable. A comparison with an unavailable field is false, even with `!=`. To retain events without an ID when hiding ID 9, use `not (id == 9)`. A missing numeric hop or unread counter on a packet defaults to zero. Zero unread bytes cannot establish decoder coverage. See [scope and source review](research/display-filters.md).

### Selected views

```powershell
bedrock-engineering-suite inspect --kind packet.raw --packet-id 0x09 --min-bytes 16 --format summary "<CAPTURE>"
bedrock-engineering-suite inspect --kind packet.decoded --field '/dimension=0' --format text "<CAPTURE>"
bedrock-engineering-suite inspect --kind packet.raw --contains-hex 68656c6c6f --format csv "<CAPTURE>"
bedrock-engineering-suite inspect --kind transport.payload --channel upstream --interval 1s --format stats "<CAPTURE>"
```

`--format summary` emits metadata JSON Lines including packet fields, blob length and digest when present. `text` groups metadata under each event in the terminal. On narrow screens, the header and metadata wrap between fields. Empty header fields do not leave stray separators. When redirected, it writes one compact line per event. `csv` writes metadata with a header and prefixes potential spreadsheet formulas or control-bearing cells with an apostrophe. These views omit event data, endpoint objects and error messages. They remain private. Full JSON Lines may include content keys. Shell history can also reveal search terms.

`stats` writes one JSON report grouped by connection, channel, hop, direction, kind, packet ID, name and decode status, ordered by first observation. Optional `--interval` subdivides groups by elapsed time from capture start. Only occupied intervals appear. A value on the boundary belongs to the next interval. At most 65536 groups are allowed. Narrow the selection or increase the interval if the command fails at this limit.

Each group has first and last sequence, event and error counts, unread bytes, blob reference count, summed bytes and observed length range. Histogram bin 0 counts empty blobs. Bin n covers lengths from 2^(n-1) inclusive to 2^n exclusive. Missing blobs contribute no lengths. Identical blobs count once per observation, including on different hops. Use one kind and channel for traffic accounting. A body and a transport batch measure different layers. Neither measures on-wire bandwidth.

The `frames` and `world` formats write diagnostics to stderr if no observations match or the summary contains issues. Both conditions allow successful partial or empty JSON Lines output. Read `issues` before using the results.

### Observed block layers

```powershell
bedrock-engineering-suite inspect --format world --channel upstream --to-sequence 20000 "<CAPTURE>"
```

Use a verified, finalized native proxy or Golem capture for protocol 2259. This offline view selects server-to-client raw AddPlayer, MovePlayer, SetActorLink, SetPassengerOfBlock, MobEffect, InventoryTransaction, ItemStackResponse, ItemRegistry, ContainerRegistryCleanup, ContainerOpen, ContainerClose, InventoryContent, InventorySlot, AddActor, AddItemActor, TakeItemActor, MobEquipment, MobArmourEquipment, UpdateAttributes, MoveActorAbsolute, MoveActorDelta, SetActorData, SetActorMotion, RemoveActor, BlockActorData, LevelChunk, SubChunk, ClientCacheMissResponse, ChangeDimension, UpdateBlock, UpdateBlockSynced and UpdateSubChunkBlocks events plus raw and decoded StartGame. Raw StartGame supplies a supplemental reference for custom blocks and does not count as a second world observation. Other filters and the limit apply to those observations. Select a prefix to keep the dimension and base data. Filtering to raw events alone loses the StartGame dimension. A dimensionless update without a selected StartGame or ChangeDimension for its flow produces an issue.

The first JSON line is `world.summary`. Check `issues` even when the command succeeds. Invalid inputs leave earlier supported observations in place. A valid prefix of a column can survive a malformed later section. `unparsed_tails` counts remaining bytes after supported sections, including possible border and block actor data. A lone zero border count after inline biomes or in a cached column payload is fully understood. A malformed biome column is counted as a whole tail. Original bytes remain in the capture.

Each `world.section` line identifies the flow (session, connection, hop, channel and both subclients), dimension and section coordinates [X,Y,Z] in first-seen order. Sections contain 16 by 16 by 16 cells. The most recent supported base replaces previous layers. A run in `blocks` is [local start, count, unsigned runtime ID, source sequence]. Local index is 256*x + 16*z + y. Multiply each section coordinate by 16 and add its local coordinate for the block position. Layers are sorted numerically. Gaps are unknown unless `base_air_sequence` reports an explicit all-air result. A missing section is unknown. Runtime ID zero has no assumed meaning.

Version 9 supplies signed section Y. Version 8 needs SubChunk entry coordinates. Network palettes support widths 0, 1, 2, 3, 4, 5, 6, 8 and 16. Cache lookup uses the declared hash within one flow, without recomputing xxHash. An unambiguous selected response can supply data even after an update. The base applies at `base_sequence`, with `cache_sequence` recording the supplier. Conflicting responses and unresolved hashes are reported. For a cached SubChunk entry with a hash, a separate inline payload is checked for block entities. Only the selected cache response supplies block data. No local game cache is consulted.

After the block rows, `world.biomes` lines describe the last complete observed biome column at each location. The summary counts its sections separately as `biome_sections`. Each line identifies a flow, dimension, section, source sequence, optional cache sequence, `client_biome_update` and whether the storage repeated its predecessor. Runs use [local start, count, biome ID] with the same cell order as blocks. The override flag is reported as received. The view makes no claim about a client's prior biome state.

The biome stream follows inline sections or comes from the last LevelChunk cache hash. Its length depends on the dimension even when the block count is zero. Supported section Y intervals are -4 through 19 for the Overworld, 0 through 7 for the Nether and 0 through 15 for the End. A malformed replacement leaves the previous column intact. A missing inline stream with no override flag supplies no biome observation. Custom dimension heights are unresolved and their biome data stays opaque.

Limits are eight layers per decoded section and 8 MiB per body. Selection fails beyond 1024 identity bytes per flow, 65536 observations, 64 MiB of bodies, 32768 cache entries, 4096 block sections, 4096 biome sections, 1024 resident block layers or 65536 combined section reads, issues or tails. Narrow the selection when necessary. Coordinates, runtime IDs and event references are private. This is a [partial block reconstruction](research/world-sections.md), without the original terrain generator. The paged save limits below are separate.

### Block states and block entities

```powershell
$module = go mod download -json github.com/df-mc/dragonfly@v0.11.7-0.20261210211247-9e625a7cfffd | ConvertFrom-Json
$palette = Join-Path $module.Dir "server/world/block_states.nbt"
bedrock-engineering-suite inspect --format world --channel upstream --block-palette $palette "<CAPTURE>"
```

This example obtains the [reviewed external palette](research/world-save.md) for standard 1.26.70. The CLI itself reads a local file only. Select a palette matching the captured server. The file contains consecutive unnamed network little-endian NBT compounds with name, states and version. Maximum size is 16 MiB, 65536 entries, 128 properties and 16 KiB of disk NBT per state. Keep the matching decoded StartGame in the selection. Its hash flag selects canonical network hashes or stable FNV-1 name ordering. For custom blocks keep raw StartGame too, or supply a combined palette as described below.

With a palette, the summary identifies its SHA-256. Join each `world.block_state` row to runs by flow and runtime ID. Null state indicates unresolved evidence, including missing mode, custom ordering, absent IDs or hash collisions. The file digest identifies the input and does not prove server compatibility.

The report also emits `world.block_entity` for the latest observed actor at a block. It reads consecutive compounds after a zero column marker or directly after a sub-chunk, separate cached tails and BlockActorData updates. The NBT id and integer coordinates must be present and agree with the enclosing location. Replacing the section or changing a known layer-zero ID invalidates previous actor data. `block_entity_observations` counts valid observations before replacement. Standalone updates can identify an actor without a known host block.

The readable `nbt` projection renders long integers and floating-point values as strings. Use `little_endian_nbt_base64` for exact disk types, including array and empty list types. Retain the capture for original network bytes. Unknown suffixes remain in the tail count. Each unnamed root is limited to 1 MiB, 65536 values and depth 32. The report accepts at most 65536 actor observations and 32 MiB of combined JSON and typed data. Treat coordinates, inventories and text as private.

### Mobile entities and custom registries

Each `world.entity` line gives the last observed state of an actor still in the selected view. Runtime and unique IDs are decimal strings. The spawn and last update sequences refer to the original capture. A delta replaces only supplied axes. The view follows motion, rotation and the metadata name. The summary counts spawns, removals and unmatched updates, which can include player traffic when identity is missing or players are excluded from saves. Removal ends visibility. It does not establish death. The limit is 16384 spawns and 4096 bytes per actor name. Invalid transforms leave the prior observation intact.

- Check `equipment` for observed hands, armor and body slots. The latest `attributes` are keyed by name, including default values and modifiers where observed. A partial update retains other attributes.
- Each `world.inventory` row gives the most recent window with that ID in its flow. Full content replaces the slot map. Slot updates change one entry, including explicit empty stacks. An absent slot in a sparse observation is unknown. Closing and reusing a window separates subsequent observations. An entity gets `inventory` only with an observed horse, chest boat, chest minecart or hopper minecart window and a matching live actor unique ID. The actor must have been observed by the time the window opened. Player windows remain separate.
- Dynamic storage such as bundle contents uses separate rows keyed by window, `container_id` and `dynamic_container_id`, including an explicit zero. Check `storage_item` for the observed type. ContainerRegistryCleanup closes matching rows. The next use of that identity starts empty. The save does not infer a parent stack from dynamic storage.
- A dropped stack appears as `item` until pickup or removal. Item names use the preceding ItemRegistry in the same flow. Keep the registry in your selection. Check `unresolved_item_observations` for nonempty stacks without a known name. Stack sequences, network IDs, metadata and original little-endian item tags support inspection even when the save cannot represent the item.

The reducer limits each flow to 4096 distinct dynamic container names and bounds inventory indices below 4096, each actor to 256 distinct attributes and each attribute to 256 modifiers. The packet codec can enforce smaller list limits. The selection accepts up to 262144 item, attribute and modifier observations and 64 MiB of associated packet bodies including actor spawns. Treat names, inventories and item tags as sensitive.

#### Actor relationships and transactions

The JSON Lines world view also selects client InventoryTransaction, ItemStackRequest and PlayerAuthInput packets. Keep both directions to correlate requests. Movement-only input produces no transaction or world observation. Filters and `--limit` apply to matching packets before this check. The save uses server observations only. A client request never authorizes an inventory change.

- The JSON view can identify the local player from StartGame when both nonzero actor IDs and a position are available. Look for `local_player`. Other players require AddPlayer with a nonzero unique ID from its ability data. MovePlayer supplies server observations. ChangeDimension updates the local destination. Initial local velocity and head yaw are zero defaults. This view does not project AddPlayer account, device or platform chat fields. Actor metadata can still contain private names. No player profiles are written to disk.
- Inspect `metadata`, `integer_properties` and `float_properties` on each `world.entity`. Keys are numeric indices. Each value carries a type and source sequence. Top-level 64-bit metadata values are decimal strings. Consult the packet for original compound types. Owner metadata is also exposed as `owner_unique_id`.
- Join `world.entity_link` to entity unique IDs within its flow. The role distinguishes rider and passenger. An unresolved endpoint remains visible with `resolved` false. A dismount, removal or new vehicle ends the old relationship. Check `block_passenger` for an observed block seat.
- The `effects` map uses numeric effect IDs. Compare the original `duration` with `remaining` in ticks. The estimate uses the latest selected MobEffect, SetActorData or UpdateAttributes server tick from that flow and source. Expired and removed effects disappear. Negative durations have no inferred end. A zero start tick leaves duration unchanged.
- Each `world.inventory_transaction` identifies direction, packet ID, sequence, operation and request ID. The flow uses server-to-client subclient order in both directions. Legacy rows include proposed old and new stacks. Packed item interactions and stack requests share the input sequence. Responses provide status, slot observations and `request_sequence` when unambiguous. Rejected responses leave slots unchanged. Check `count_applied` on each slot. Corrections require an exact container, slot and unique positive stack ID match. A corrected stack keeps its item sequence and adds `count_sequence`. Names and durability corrections remain evidence. The summary counts `corrected_stack_counts` and `unresolved_stack_counts`.

Selections allow 1024 metadata and property fields per update, 262144 combined fields and links, 256 simultaneous effects per actor and 65536 transaction rows or 32 MiB of transaction JSON. A link check stops at 128 ancestor steps. Item body limits also cover transactions, metadata and block passenger packets. Request details may contain private text. See the [protocol and disk evidence](research/world-relationships-and-transactions.md).

#### Resolving custom blocks

`world.custom_block` exposes StartGame declarations, properties, source and registration status. Choose the local input for `--block-palette` using the evidence available.

- With a standard palette, keep one preceding raw StartGame and its decoded declaration in the same flow. The exporter checks the declarations against typed NBT and generates combinations of explicit byte, short, integer and string enums followed by supported implicit states. The last axis changes fastest. This [ordering convention](research/world-items-and-permutations.md) needs verification on the target server. Check `raw_sequence`, `permutations` and `derived_sha256`. The save records `derived_custom_sha256` separately from the supplied palette digest.
- Automatic traits include placement direction (cardinal, facing and corner states), placement position (block face and vertical half) and four horizontal connection switches. Ambiguous ordering of multiple implicit switches within one indexed placement trait, unknown traits and hash collisions prevent automatic binding.
- To provide exact types and ordering, pass a combined network NBT palette with all standard and custom permutations in server order within each name. For example, a block named `demo:lamp` with integer enum `demo:power` containing 0 and 1 needs two NBT states with that property as TAG_Int. The CLI checks declared names, explicit enum membership and duplicate combinations. For declarations without traits it also checks the full Cartesian count and property set. A supplied combined registry determines implicit state coverage.

A mismatch prevents indexed resolution and stops save generation. Definitions are limited to 8192 entries and 4 MiB per flow, with 8 MiB total per selection. Automatic generation accepts up to 64 raw sources, eight derivations, 16384 generated states, 16 MiB of generated state NBT and 65536 states per combined palette. These registry limits reset between save inputs. No packs are collected or installed. A game without the corresponding custom packs may display unknown blocks.

### Bedrock world save

Use the palette from [Block states and block entities](#block-states-and-block-entities). First inspect the JSON Lines view and its issues. In PowerShell 7.4 or later use binary redirection to a **new private path outside the capture**. Shell redirection can truncate an existing file even if export fails.

```powershell
bedrock-engineering-suite inspect --format mcworld --channel upstream --hop 1 --block-palette $palette "<CAPTURE>" > observed.mcworld
if ($LASTEXITCODE -ne 0) { throw "World export failed" }
```

Open the resulting `.mcworld` with Minecraft Bedrock to import it as a separate world. The archive contains level.dat, levelname.txt, a Bedrock LevelDB directory and bedrock-engineering-suite.json. The last file and stderr identify gaps. ZIP bytes go to stdout. All input is local. A new private temporary database is removed after use. No world or profile is installed by this command.

Select a verified finalized native protocol 2259 session. Keep decoded StartGame and one flow per source. The result needs an observed Overworld column. Use connection, channel, hop and an optional upper sequence bound to isolate the observations. A missing palette or air state, unbound custom registry, unsupported dimension, layer above one, ambiguous mode or unresolved retained ID stops export.

Supply up to 32 capture directories in observation order to compose one world. Every selection uses the same flags, with filters and limits applied separately to each source.

```powershell
bedrock-engineering-suite inspect --format mcworld --channel upstream --block-palette $palette "<FIRST_CAPTURE>" "<SECOND_CAPTURE>" > merged.mcworld
if ($LASTEXITCODE -ne 0) { throw "World merge failed" }
```

Use captures of the same world only. The [composition policy](decisions/0025-world-composition.md) compares LevelID, WorldID, WorldName, WorldSeed, hash mode and block definitions. At least one ID or name is required for a merge. Duplicate capture IDs and mismatches fail before ZIP output. Matching hints are not proof of identity, especially on servers with shared names or hidden seeds. A later complete section replaces its earlier layers and block entities. Sparse updates change only observed cells. A complete biome column supersedes the previous biome column. There is no timestamp sorting. The source list in the report records flow identity, sequence bounds, observation count, previously seen sections touched and the counts of consecutive issues and tails for each input.

Each source has independent cache and runtime IDs. Actor unique IDs carry over. A later spawn with the same unique ID replaces that actor, and a removal hides it. Reused unique IDs or missing removals can cause false matches or stale entities. The save writes basic actor NBT for non-player Minecraft identifiers with nonzero unique IDs in observed columns. Position, motion, yaw, pitch and optional custom name are retained. Custom actors, unsupported drops and out-of-range actors count as unplaced. Each capture has its own item registry. A retained stack keeps the name resolved when observed.

The save writes supported dropped stacks as `Item`, equipped stacks in `Armor`, `Body`, `Mainhand` and `Offhand` and occupied entity slots in `ChestItems`. The report counts `dropped_item_entities` and `omitted_items`. Unknown names, counts over 255, metadata over 65535 and inventory slots over 255 cannot be written. Unrepresentable equipment uses empty positions. Check `attributes` and `omitted_attribute_modifiers` in the report. Attribute records keep observed current values, ranges and available default ranges. Only serializable modifiers with a unique nonzero UUID and supported numeric fields become disk modifiers. Check `persistent_attribute_modifiers`. The exporter leaves unknown base values, AI and player profiles unset.

For placed actors, the save also writes supported variants, colors, skin ID, name visibility and flags, active effects, owner references and rider lists. The rider goes first, followed by passengers in observation order. Only same-source endpoints in the save qualify. The report counts `entity_links`, `owners`, `active_effects`, their omitted counterparts and `omitted_block_passengers`. Unknown metadata, synchronized properties, block passenger data and transaction history remain available in the world view. Each actor record is limited to 8 MiB. The game can change or discard incomplete records.

The exporter retains up to 128 hot block sections, streams database files into the ZIP and uses private temporary LevelDB storage for cold layers, biomes and cache data. Keep free disk space for both databases and their compaction. Per source the limits are 262144 selected events and 131072 cache entries. Across the save the limits are 2 GiB of selected packet bodies, 8 GiB of logical terrain page writes, 65536 block sections, 65536 biome sections, 524288 section reads, 65536 issues and 65536 tails. A column accepts 32 MiB of block records and the destination accepts 1 GiB of records before compression. The body, palette, NBT and actor bounds still apply. Capture IDs, flow identifiers, coordinates, names and inventory data in an export can be sensitive.

The [save policy](decisions/0024-world-save.md) produces a new creative snapshot. It stores observed block columns in the three standard dimensions. Only block entities with a known non-air primary block are placed. Missing primary cells use air, missing secondary data stays empty and missing biome sections use ID zero. Check the report for fill counts, unplaced actors, unresolved inputs and tails. Biome-only columns are omitted. Earlier observations may remain after an invalid replacement. Uncaptured chunks can generate from the new world's settings. Spawn uses the first observed Overworld column with a known non-air block at its center, one block above the highest such cell up to Y 319. The fallback is the first observed Overworld center at Y 80. This does not establish safe footing.

The archive contains no player profiles, behavior packs, scripts or original seed. Commands, command blocks, LAN and multiplayer are disabled in the generated settings. Imported data can contain private inventories and text. Use only trusted, authorized material. Independent Dragonfly checks exercise metadata, chunk loading, mobile and block entity NBT, custom states and overlays. Retail gameplay has not been verified.

### Observed map textures

`inspect --format maps` reads a finalized, verified native proxy or Golem capture at the current protocol (2259). It selects server-to-client `packet.raw` ClientBoundMapItemData bodies before applying the other filters and limit. It never requests maps or writes to the capture. A filtered report describes only the selected updates. Use an upper sequence bound to see state at a point in time. Imported sessions lack the required native protocol evidence.

```powershell
$report = bedrock-engineering-suite inspect --format maps --channel upstream --to-sequence 20000 "<CAPTURE>" | ConvertFrom-Json
$report.tiles | Select-Object map_id, dimension, connection_id, observed_pixels
$report.rejected
```

Each entry in `tiles` contains a decimal string map ID, a list of contributing sequences and two base64 PNG images. A white pixel in `coverage_png_base64` means the corresponding pixel in `png_base64` was observed, even if fully transparent. Black means unknown. Later pixels replace earlier ones within a 128 by 128 tile. Session, connection, channel, hop, sender and target subclient, dimension and map ID are separate keys. Tiles appear in first valid texture order. No decorations or frame orientation are inferred. Treat the images as private third-party content.

To save the first tile to a new file in a private directory outside the capture, use the following after checking the report.

```powershell
if ($report.tiles.Count -gt 0) {
    $stream = [IO.File]::Open("map.png", [IO.FileMode]::CreateNew)
    try { $stream.Write([Convert]::FromBase64String($report.tiles[0].png_base64)) }
    finally { $stream.Dispose() }
}
```

`observations` counts selected map packets. `metadata_only` counts packets without a texture. Missing or unsupported bodies, bodies larger than 1 MiB, decode errors, unread bytes and incomplete or out-of-bounds regions are listed in `rejected` by sequence with a reason. The command warns on stderr and returns the usable report with exit 0. It fails on a blob integrity error or if the selection exceeds 65536 observations or 128 tiles. Narrow the filters in that case. See the [protocol evidence and limits](research/map-textures.md).

### Wire fields

```powershell
bedrock-engineering-suite inspect --format fields --sequence 15 "<CAPTURE>"
bedrock-engineering-suite inspect --format fields --kind transport.datagram "<CAPTURE>"
```

On a finalized verified capture, this format selects only `packet.raw` and `transport.datagram` and emits JSON Lines with sequence, SHA-256, size, spans, linked byte count and any issue. A span covers `[offset, offset + length)` in the original blob. Offsets are zero-based. A string or byte array includes its length prefix and displays its content size. Integer values are decimal strings. Missing bytes, bodies above 4 MiB and unsupported packets produce diagnostic rows. A decode failure keeps the successfully read prefix. The limit is 256 spans per observation. For nested fields the tracer retains up to 256 pending reads and visits up to 1024 values through eight levels. The `limited` flag signals when any of these bounds affected the trace. Unlinked bytes are the size minus linked_bytes.

The viewer uses the same derived mapping for complete blob previews. In **Blob Bytes**, choose a wire field to highlight its exact range in hex and ASCII. Select a search mode to clear it. A clipped preview points to the CLI for the full body. This view does not alter the original event or guess which decoded observation corresponds to a raw event.

The native protocol 2259 adapter traces direct and nested fields on selected login, handshake, text, movement, settings, world, block, map, form and transfer packets. Paths include zero-based indices such as `/SubChunkEntries/0/Result`, `/Blocks/0/BlockRuntimeID`, `/Blobs/0/Payload` and `/Pixels/0`. The suffix `/$present` identifies a measured optional presence byte. These are wire annotations, which can differ from stored decoded JSON. Temporary counts and unsupported helper data can leave gaps. The trace also covers SubChunkRequest, ClientCacheBlobStatus and ClientCacheMissResponse. Inventory actions stop the trace. Imported packet records lack the required native protocol evidence. RakNet data observations include frame lengths, message and order information, split coordinates and opaque payload ranges where present. See the [reader and attribution rules](research/wire-fields.md).

### Datagram inspection

Filter by `/class` for `data`, `ack`, `nack`, `empty`, `unknown` or `unconnected_or_unknown`. The [capture boundary](capture-format.md#raknet-socket-observations) explains the difference between attempted writes and delivery. The Upper PDU export uses generic data without fabricated network headers.

```powershell
bedrock-engineering-suite inspect --kind transport.datagram --field '/class="nack"' "<CAPTURE>"
bedrock-engineering-suite inspect --kind transport.datagram --channel upstream --format pcapng "<CAPTURE>" > raknet.pcapng
```

### RakNet message reassembly

```powershell
bedrock-engineering-suite inspect --format frames --channel upstream "<CAPTURE>"
```

Select a verified, finalized capture made with `--raknet-datagrams`. The command applies filters and the event limit to datagrams before grouping. Keep the output private. It can include sensitive session data. The first JSON line is `frames.summary`. Check its `issues` even on success. The datagram count includes ACK, NACK and unconnected traffic. Only data datagrams contribute messages. A malformed frame, a possible short buffer, a socket error, a byte count mismatch or a datagram exceeding 256 wire spans excludes that datagram with an issue. Inspect original bytes with `--format fields` and `--format raw`.

Each `frames.message` line contains `parts` in observed order with the event sequence, datagram sequence, zero-based payload offset, length in bytes and fragment index. Zero order, message and split identifiers can be omitted. Unsplit frames remain separate. Split messages require reliable ordered mode, matching session, connection, hop, stage, channel, direction, endpoints, order channel, order index and split ID. A shared listener without a connection identity cannot establish this association. Repeated identical parts remain visible. Only complete, consistent groups get a SHA-256 digest and `payload_base64` assembled in index order. Messages appear in first-observed order. A group with missing indices, differing counts or conflicting contents has an issue and no body.

The [grouping rules](research/wire-fields.md#ordered-message-reconstruction) cannot establish delivery or rule out a full identifier wrap. Compression and encryption remain intact. The report does not associate an application packet with a datagram by timing. One datagram is limited to 65535 bytes and one group to 512 indices. Narrow the selection if it exceeds 65536 datagrams, 64 MiB of data datagrams or 131072 frames. A split identity above 1024 bytes also fails the selection.

### Binary output

Use a binary-safe redirect such as PowerShell 7.4 or later. Choose a fresh private destination outside the capture. Shell redirection can overwrite an existing file. Never redirect into the capture directory.

```powershell
bedrock-engineering-suite inspect --sequence 42 --format raw "<CAPTURE>" > observation.bin
bedrock-engineering-suite inspect --kind packet.raw --channel upstream --format pcapng "<CAPTURE>" > upstream.pcapng
tshark -r upstream.pcapng -T fields -e frame.time_epoch -e frame.comment -e data.data
```

`raw` writes one exact blob. A missing event or blob fails. A zero-byte blob succeeds with empty output. `pcapng` requires one explicit layer, `packet.raw` for Bedrock bodies, `transport.payload` for application batches or `transport.datagram` for observed RakNet socket bytes. A selected event without bytes fails. Both formats refuse terminal output. Binary exports can contain credentials, keys, chat and third-party assets. They carry no redistribution permission.

PCAPNG uses Wireshark Upper PDU link type 252 and the data dissector. Each frame carries the original Unix nanosecond timestamp and a JSON comment with capture ID, sequence, elapsed time, connection, hop, channel, direction, stage, kind, packet metadata when available, full blob size, SHA-256 and byte offset. Bodies exclude the separately observed packet header. No UDP or RakNet fields are synthesized. A blob over 128 KiB spans frames with the same sequence. Concatenate the data fields by offset and check size and digest. An empty blob still produces one frame. Frame counts can exceed the event count. A comment over 65535 bytes or a pre-epoch timestamp fails explicitly. Use the canonical capture for complete evidence. See the [source comparison](research/bedrock-tooling-2026-12.md).

## Local capture viewer

`bedrock-engineering-suite view CAPTURE_DIRECTORY` verifies and indexes a finalized capture, starts a temporary HTTP server on an automatically selected IPv4 loopback port, and opens the default browser. Use `--no-open` to print the URL without starting a browser.

Use `bedrock-engineering-suite view --live CAPTURE_DIRECTORY` to follow a session recorded by the proxy, `golem network --capture` or MCP network mode. For the proxy, `run --web-viewer` starts the live viewer and opens the browser automatically. The page refreshes once per second while the manifest is open. "Follow live" keeps the newest matching page visible, selects the newest matching event, and scrolls that row into view. It can be disabled to inspect earlier pages or events.

Open **Session** to check integrity and completeness separately. A verified capture can still be incomplete. Read its limitations and check the dropped, truncated, decode error and write error counts. During verification the viewer shows progress and announces the status change when verification succeeds. If verification fails, **Inspect issues** opens the full list. Escape returns to the button that opened the panel.

On narrow screens, scroll down from the event stream to the inspector. The event name sits next to its sequence number. Scroll the table horizontally for flow, time and summary. The **Keyboard shortcuts** button opens the key reference.

| Keys | Action |
| --- | --- |
| Ctrl+F or Command+F | Focus the event search from the workbench. |
| Tab | Reach the current row or the first row on the page. Tab again to reach its bookmark button. |
| Up or Down | Move between rows on this page. |
| Home or End on a row | Select the first or last row on this page. |
| Space on a row | Select the event and keep focus on the row. |
| Enter on a row | Select the event and focus the inspector. |
| 1, 2 or 3 | Show Decoded, Raw JSON or Blob Bytes. |
| `[` or `]` | Go to the previous or next page. |
| Escape | Return from the inspector to the stream. Press again on a row to clear the selection. |

Text inputs and open menus keep their own editing and navigation keys. Use **Back to event stream** to keep the selection while leaving the inspector.

The interface uses a shadcn/ui master-detail workbench with server-side pagination, searchable packet and kind facet filters, direction and channel filters, text search, and a problems-only toggle. Selecting a row loads its complete event JSON on demand into tabbed Decoded, Raw JSON, and Blob Bytes views, showing at most 64 KiB of its referenced blob as a hex or UTF-8 preview. A zero-byte blob is shown as empty, separately from an event without a blob. The decoded tree stops rendering after 4,000 nodes so one unusually large event cannot make the browser unresponsive. These are display limits only. They do not modify, truncate, or replace the canonical event stream or blobs.

In **Blob Bytes**, use **Hex bytes** for byte pairs, **UTF-8 text** for exact text or **Offset** for a decimal or `0x` byte position. Enter and Shift+Enter cycle through overlapping matches. Escape clears the input. The selected range is highlighted with nearby rows. Copy still copies the entire preview in the selected display mode. **Read numbers from this offset** interprets complete signed and unsigned integers and floating-point values starting at the first highlighted byte. Switch between little and big endian. These are candidate interpretations of the preview, independent of the protocol decoder. Preview searches stay in the browser. Use `inspect --contains-hex` or `--contains-text` to search full blobs beyond the preview.

Without `--live`, the viewer requires an end timestamp, a status other than `open` and no verifier issues. A `failed` session can meet these conditions. It performs full blob verification before serving. Live mode indexes only newline-terminated event records and ignores an incomplete trailing write until it becomes complete. The recorder commits a referenced blob before its event record, so a visible live event never intentionally points to a blob that is still being written. When the manifest closes, the viewer indexes the final records and runs the normal capture verifier. The viewer started by `run --web-viewer` also indexes any unread final records before accepting the proxy's verification result. Its status then changes from live to verified or failed.

Both modes keep a lightweight event index in memory while reading complete selected events from `events.jsonl` on demand. Very large captures can take time to open and consume memory proportional to their event count, but not to their decoded payload size. Live refresh reads only bytes appended after the previous index boundary. It does not scan the complete file on every poll.

The live viewer is a derived reader of files the recorder has already committed. It is not a packet observer, recorder sink, WebSocket in the forwarding path, or source of backpressure. A slow or closed browser cannot delay forwarding. Terminal lifecycle, warning, error, and compact packet-summary output remains available independently.

The HTTP listener is fixed to `127.0.0.1` and each run creates an unpredictable URL path. There is no LAN bind option. Browser assets (compiled from `internal/viewer/web/` into `internal/viewer/assets/`) and Inter and JetBrains Mono variable fonts are embedded in the executable and do not contact a CDN or other external service. Their licenses and provenance are recorded in [`THIRD_PARTY_NOTICES.md`](../THIRD_PARTY_NOTICES.md), [`OFL-1.1.txt`](../internal/viewer/assets/fonts/OFL-1.1.txt), and [`FRONTEND_LICENSES.txt`](../internal/viewer/assets/FRONTEND_LICENSES.txt). The viewer is still able to display sensitive addresses, identifiers, chat, content keys, and decoded packet data from the local capture. Do not share its URL or expose the process through a separate tunnel or port forward.

Open **Exact filters** to match the recorded packet ID even when a packet has no name. Enter a decimal ID or use the `0x` prefix for hex. For example, `0xa` matches ID 10 even if other rows mention 10 in a timestamp. Hop and sequence numbers start at one. Use decimal byte and sequence bounds, inclusive on both ends. A maximum of zero bytes selects an empty blob and excludes events without blobs. Numeric fields accept up to 32 characters. Stage, connection ID and decode status are case-sensitive. The form trims outer whitespace.

Choose **Apply filters** to combine all filled fields with the existing filters. The event stream and **Traffic** use the same conditions. Remove individual filters with their chips. **Clear exact** keeps the other filters and **Reset** removes all filters. The loopback endpoints `api/events` and `api/traffic` accept `packet_id`, `hop`, `min_bytes`, `max_bytes`, `from_sequence`, `to_sequence`, `stage`, `connection` and `decode_status`. Omit unused values. Malformed numeric values and inverted ranges return HTTP 400.

When the manifest closes between refreshes, **Follow live** makes one last request for the newest matching page and selects its last event. A paused viewer retains its current page and selection. Opening an already closed capture starts on its first page.

### Marks, comparisons and exclusions

Use the bookmark button beside an event number. Up to 512 marks survive browsing, filter changes and live refresh in the current tab. Reloading clears them. **Show marked only** intersects the marks with existing filters in both the list and **Traffic**. **Reset** removes filters and keeps marks. **Clear marks** removes all marks and the mark filter. **Exact filters** also accepts a connection to hide and a comma-separated list of packet IDs to hide, for example `0,9,0x13`. Use no spaces in numeric lists.

**Download marked JSONL** includes all marks, even those hidden by filters. It copies the exact event lines in capture order, preserving unknown fields and large integers. Blob references still point into the original capture. This private selection may contain keys and personal data. It is not a standalone capture. For larger selections or other output formats, choose **Copy inspect argument** and use it in a command such as the following.

```powershell
bedrock-engineering-suite inspect --sequences 2,106 --format csv "<CAPTURE>"
bedrock-engineering-suite inspect --exclude-ids 0,9,0x13 --exclude-connection c2 --format stats "<CAPTURE>"
```

With exactly two marks, **Compare marked events** displays changes under `event.data` as JSON Pointer paths. Objects compare in sorted key order. Arrays compare by position. New or removed subtrees appear as a single change. Missing values differ from null. Numeric tokens retain exact spelling. Values over 256 encoded bytes are visibly abbreviated. Traversal stops with a notice at depth over 96, paths over 1024 bytes or more than 128 differences. This compares captured structured values and does not infer which bytes encoded a field.

The byte comparison lists the first 128 changed zero-based offsets and the total number of differing positions within both previews. The recorded SHA-256 digests cover full blobs. Equal previews can have different digests. Offsets compare by position without realigning insertions. Live results describe indexed records at request time and may precede final verification.

The loopback event and traffic queries accept `sequences`, `exclude_ids` and `exclude_connection`. The read-only `api/marked` and `api/compare` routes take one `sequences` list. Downloads are limited to 16 MiB of JSON Lines. Comparisons require two distinct events up to 2 MiB of event JSON each. Invalid selections, unavailable events, unreadable records and excessive sizes produce explicit HTTP errors.

### Filtered traffic

Open **Traffic** to take a snapshot across all pages of the filtered stream. The panel covers `packet.raw`, `packet.decoded`, `packet.unknown`, `packet.decode_error`, `transport.payload` and `transport.datagram`. The total matching count includes other event kinds. Choose one kind, connection, channel, hop and direction combination at a time. Separate observations of the same traffic can occur at both proxy legs and at different layers. The panel never combines their byte totals into a wire rate.

Choose **Events** or **Bytes** to highlight the peak and sort the packet table. Select a bar to read a time interval and use **Go to** to inspect its first matching event. Packet rows group by ID, name and decode status. Their first sequence buttons jump to the corresponding filtered page. Jumping pauses Follow live. **Refresh** updates the snapshot on demand. The stream continues polling separately during a live session.

The timeline begins at capture start. Each bucket includes its lower time boundary and excludes its upper boundary. Width starts at 1 ms and doubles until the entire indexed duration fits within 48 bars. Repeated references count separately. The length histogram uses the same bins as CLI statistics. Missing blobs contribute no size, while an observed empty blob contributes zero bytes.

The loopback-only `api/traffic` request reads immutable index metadata and uses the same predicates as the event list. It ignores pagination and does not load payload bytes. A request exceeding 1024 traffic groups or 65536 packet groups returns an explicit error. Narrow the filters to continue. Snapshots remain private because connection identifiers and packet names may be sensitive.

## Portable export

`export` accepts a finalized capture (`closed` or `failed`) with no verifier issues. It refuses an `open` manifest. Choose a new private file outside the source directory.

```powershell
bedrock-engineering-suite export "<CAPTURE>" .\session.bdpcap
```

The result is a deterministic, uncompressed ZIP. Standard output reports the absolute path, SHA-256, byte length, entry count and `contains_decrypted_resource_packs` as JSON. For imported captures it also reports `contains_imported_source`. Review warnings on stderr. The archive can contain private source files, credentials and third-party assets.

To reopen a trusted `.bdpcap`, extract it with a ZIP reader into a new private directory. Run `bedrock-engineering-suite verify` on the directory containing `manifest.json` before opening it with `view`. The `import` command converts foreign packet formats only.

Automatic `artifacts/` folders are disposable convenience views and are not included in `.bdpcap`. Their source events and blobs remain part of the canonical export.

Uncompressed entries preserve exact bytes and avoid wasting CPU on already-compressed or encrypted payloads. Fixed archive metadata makes the digest reproducible for the same capture. Consumers must still run `verify` after extraction rather than trusting the container alone. An export is a local copy, not a publication permission or a change to the ownership of captured content.

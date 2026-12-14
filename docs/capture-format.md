# Capture format

## Purpose

The canonical capture is designed for crash recovery, deterministic machine processing, human inspection, and later re-decoding. It is a directory in schema `bedrockdebugproxy.capture.v1`.

```text
capture-directory/
  manifest.json
  events.jsonl
  blobs/
    sha256/
      ab/
        abcdef...bin
```

## Manifest

`manifest.json` identifies the capture, generator, host platform, options, known limitations, completion status, and final counters. The recorder writes the manifest when the capture opens and replaces it from a synced temporary file when the recorder closes. Readers must tolerate an `open` manifest whose event stream contains newer data after an interrupted run.

A capture with `completeness.complete` set to `false` is still useful. The adjacent limitations and counters explain known missing, dropped, truncated, or failed data. An `open` status after the process is gone means the session did not close cleanly.

Schema v1 requires `events_path` to be `events.jsonl` and `blob_root` to be `blobs/sha256`. These fields describe the fixed layout, not configurable locations. Verification rejects other values so the manifest cannot advertise files different from those readers inspect.

Authenticated `run` sessions record the selected local label in `options.values.account_name`. The label is operator supplied and does not establish the Minecraft identity. Direct Golem sessions can use the same account without recording this option. Do not infer authentication from a missing label.

## Event stream

`events.jsonl` contains one JSON object per newline-terminated line. Sequence numbers start at one and define the canonical order. Each event also has UTC wall time, Unix nanoseconds, and elapsed monotonic nanoseconds from capture start. Nanosecond fields are decimal JSON strings so JavaScript and other limited-number readers do not lose precision.

Event kinds are namespaced strings such as `session.open`, `session.connection_metadata`, `session.game_data`, `session.spawned`, `transport.connection_open`, `transport.ping`, `transport.payload`, `packet.raw`, `packet.decoded`, `bridge.forward_timing`, `packet.decode_error`, `resource_pack.archive`, and `capture.limit`. Protocol decode failures discovered while creating a derived view are recorded as `packet.decode_error`. Transport read failures remain `bridge.read_error`.

`bridge.forward_timing` is emitted for chunk, block-update, movement-correction, chunk-radius, motion, and transfer packets after the bridge forwards them. Its `parent_sequence` points to the corresponding `packet.decoded` or `packet.unknown` event. The data object records the durations of the raw or decoded read, decoded-view capture, and write in nanoseconds. `write_mode` is `raw` when same-protocol bytes were preserved and `typed` when gophertunnel serialized the decoded packet, such as for a transfer rewrite. Transfer packets also record the explicit `Flush` duration. Ordinary packets use gophertunnel's automatic flush and report `flush_mode` as `automatic`. The later `transport.payload` event is the evidence that an automatic flush reached the observed transport boundary. These measurements describe proxy operations, not client-side chunk application or raw UDP delivery. When a same-protocol derived decode fails but the original raw read is intact, the bridge records `packet.decode_error`, records an explicit `packet.unknown` view, and continues raw forwarding.

`transport.payload` stores operation and byte counts in its `data` object and references the application-batch bytes with representation `bedrock_transport_payload`. When the associated gophertunnel connection has exposed the relevant state, the same object can include `raknet_client_guid`, `bedrock_compression_state`, `bedrock_compression_threshold`, `bedrock_compression_algorithm`, and `bedrock_encryption_state`. Compression state is either `negotiated` or `not_negotiated`. Encryption state is `enabled`, `disabled`, or `not_enabled`. The RakNet client GUID is a transport identity value and is present only for connections that expose a non-zero GUID. These optional fields describe the observed Bedrock connection boundary and do not imply raw UDP, RakNet, fragmentation, or retransmission evidence. Early payload events may omit them because the connection reference is not available yet.

`transport.ping` records the response returned by the selected transport's status-ping operation. Its `data` object contains the requested address, response byte count, and elapsed duration. A successful response is retained as a raw blob with representation `bedrock_transport_ping`. A failed operation retains any partial response and records the transport error. This is the transport API response, not a raw UDP or RakNet datagram, and the ping request bytes remain outside this observation boundary.

`transport.connection_open`, `transport.connection_error`, and `transport.connection_close` may include transport identity metadata in `data`. A non-zero `raknet_client_guid` is retained when the underlying connection exposes it. A `transport_public_key_capability` and `transport_public_key_present` pair is retained when the connection exposes the optional public-key method, without storing the key itself. These fields describe capabilities at the transport boundary and do not prove a specific transport implementation.

Connection and protocol context remains explicit through session ID, connection ID, hop, channel, logical direction, stage, source, and destination fields. A parent sequence can link a derived event to an earlier observation when the adapter can prove the relationship.

Decoded packet fields are stored in the optional `data` object. Each struct carries its Go type. Binary fields are summarized with their size, SHA-256 digest, and an optional short preview. The exact packet payload remains available through the raw packet event and blob reference.

### Producer differences

| Producer | Observations |
| --- | --- |
| Proxy | Raw packet bodies can appear on both `downstream` and `upstream`. The forwarding loop records decoded views on `bridge`. A transport batch, packet body and decoded view measure different things. |
| `run --packs-only` | Upstream login and pack exchange without a downstream connection or spawn. |
| Golem network CLI with `--capture` or MCP network mode | Direct upstream traffic. Structured packet and session views use a 64-byte binary preview and at most 512 items per collection. No downstream bridge exists. |
| [Offline import](analysis-and-export.md#offline-import) | The first event references the complete source file. Later observations depend on what the source recorded. Preserve source timestamps and any clock adjustments when comparing events. |

For a proxy session, select the raw channel of interest for byte counts. Do not add bridge counts to raw counts or pair adjacent events by position.

### Session snapshots

Gophertunnel consumes some login and spawn packets before the normal forwarding loops can return them. The packet hook still retains their exact payloads as `packet.raw`. A two-sided proxy session also provides the following derived snapshots. Direct Golem snapshots describe only the upstream connection.

- `session.connection_metadata` records the downstream or upstream role, authentication state, negotiated protocol, identity data, and decoded `ClientData` fields exposed by the active gophertunnel connection.
- `session.negotiated` records both the protocol package versions and the game version and device OS reported inside each connection's `ClientData`. The `client_data_*_match` booleans make a login metadata mismatch explicit without replacing the detailed connection snapshots.
- `session.game_data` records a bounded decoded view of the `GameData` structure obtained from the upstream connection immediately before the same in-memory value is passed to downstream `StartGame`.
- `session.spawned` records the latency, client-cache state, and chunk radius exposed for both connections when the spawn handshake completes.

These snapshots use the same bounded structured encoder as decoded packet views. Byte slices become size, digest, and preview metadata. Login skin, cape, and geometry fields exposed as base64 strings remain full strings, which also supply the automatic skin files. The authoritative Login and StartGame payloads remain their `packet.raw` blobs. Connection snapshots contain player and device identifiers as well as those encoded assets and are sensitive.

A `resource_pack.archive` event references the exact archive retained by the adapter after download. Its data includes the pack UUID, version, manifest, byte length, computed checksum, delivery mechanism, feature flags, download URL when present, and content key when supplied by the server. The archive is stored before any decryption or extraction.

Skin, cape, entity, chunk, block-update, and inventory evidence follows the same canonical model. The `inspect --packet NAME` filter locates decoded packet views such as `PlayerSkin`, `LevelChunk`, `AddActor`, `UpdateBlock`, and `InventoryContent`. Exact encoded bytes remain in the corresponding `packet.raw` blob evidence. Native recordings also generate disposable [convenience folders](session-artifacts.md) under `artifacts/`. They supplement this evidence without changing capture v1, its counts, verifier, or portable export. `options.values.automatic_artifacts` identifies the separate view format. Its status and limits live in `artifacts/status.json`.

When opt-in decryption succeeds, `resource_pack.contents_manifest` and `resource_pack.decrypted_archive` events link to that raw archive through `parent_sequence`. A failed derivation produces `resource_pack.decrypt_error` with the same parent. Derived blobs never replace or mutate the original archive. Decrypted contents manifests contain per-file keys and are sensitive even though those keys are intentionally omitted from derived event metadata.

## Raw blobs

Raw data is addressed by lowercase SHA-256 digest. The canonical path uses the first digest byte as a directory and the full digest as the file name. Identical bytes are written once and may be referenced by many events.

Blob references include the digest, byte length, relative path, media type, and representation. Representation describes the observation boundary. For example, `packet_payload` and `bedrock_transport_payload` are different evidence and must not be conflated.

Blob paths are always relative and derived from the digest. Readers must reject absolute paths, parent traversal, non-canonical paths, hash mismatches, and size mismatches.

## Durability

The recorder assigns event sequence numbers at the capture boundary and submits jobs to one bounded ordered writer. The writer commits each event under one ordering lock. A new raw blob is written to a temporary file, closed, and renamed to its content-addressed path before its referencing event is appended. Repeated in-memory payloads reuse an already published blob without another temporary file. The queue provides bounded asynchronous buffering. When it is full, capture submission blocks. Jobs are never sampled, dropped, or reordered.

Normal CLI operation does not request a durable disk flush after every blob and event. The event stream is synced when the recorder closes, before the final manifest is published. This default avoids the severe forwarding latency observed when high-volume packet and chunk traffic waits for thousands of individual disk flushes. An operating-system or power failure may therefore lose the most recent unsynced filesystem writes even though an orderly `Ctrl+C` shutdown retains and verifies them.

`run --sync-each-event` opts into syncing every new blob before rename and every event before the writer commits the next queued job. Submission can return while the job is still queued. Forwarding does not wait for a disk sync on each event. The manifest records this choice as `options.sync_each_event`. Use it only when maximum recovery from sudden power loss is more important than live session responsiveness.

The manifest records the writer mode and policy in `options.values`. `capture_writer_queue_capacity` is the maximum number of queued events, `capture_writer_backpressure` is `block`, and `capture_writer_loss_policy` is `never_drop`. Closed captures also record `capture_writer_queue_peak_records` and `capture_writer_queue_peak_bytes`. These counters describe queue memory, while the event and blob counts remain the authoritative persisted evidence.

## Compatibility

Readers must select behavior from the schema string instead of assuming the newest layout. Existing captures are immutable evidence. Schema migrations create a new capture or export and retain provenance to the source.

The capture verifier checks sequence continuity, capture identity, event counts, unique blob counts and bytes, every repeated blob reference, canonical paths, resolved path containment, regular-file type, byte lengths, and SHA-256 digests.

Verification does not decide whether the connection succeeded or whether the capture covered the intended behavior. Read the manifest status, limitations and [session milestones](analysis-and-export.md#analysis-contract) separately. An open manifest can have stale counters. Verify again after shutdown.

## Portable archive

The `export` command packages a verified, finalized capture (`closed` or `failed`) as a ZIP-compatible `.bdpcap` file. It stores `manifest.json`, `events.jsonl`, and each referenced content-addressed blob exactly once. Entry order, timestamps, modes, compression method, and archive comment are fixed so exporting an unchanged capture twice produces identical bytes.

The exporter refuses an output inside the source capture, an existing output, paths that escape the capture directory, and source entries that resolve outside the capture through symbolic links. It reopens every completed entry to check ZIP integrity before returning the archive byte length and SHA-256 digest.

The archive is a portable copy, not a redacted report. It retains the same sensitive payloads, identifiers, endpoints, and resource-pack data as the source capture.

## RakNet socket observations

`run` (including packs-only) and `golem network --capture` accept `--raknet-datagrams`. The default remains off. Enabling it adds `raknet_udp_payload` to the requested raw layers. It does not imply that the selected route used RakNet. The v1 envelope, recorder, verifier and pack event schema stay unchanged. Older readers that select known kinds ignore the new observations. See [ADR 0023](decisions/0023-raknet-datagrams.md).

Each `transport.datagram` retains the exact bytes returned to RakNet on read or the entire attempted write with its actual byte count. Stages are `raknet.ping`, `raknet.dial` and `raknet.listener`. Direction follows the game client. Source and destination are socket endpoints and the bound address can be a wildcard. Upstream records identify the intended connection and hop. The shared listener leaves both unset. Socket errors without received bytes are `transport.socket_error`. A read interrupted by a closed socket with no bytes is not a datagram. The original observation remains private, including malformed, pre-authentication and unrelated traffic arriving on the listener.

The data object provides operation, bytes, attempted_bytes for writes or buffer_bytes and possible_truncation for reads. A read filling the caller buffer cannot establish the original wire length. When available, first_byte and class describe the header, datagram_sequence is the little-endian data index, and ranges holds inclusive ACK or NACK pairs in record order. Parse errors and unread bytes indicate incomplete interpretation. ACKs, NACKs and repeated sequences alone do not prove loss, delivery or retransmission. No NIC, IP headers, other transports or post-shutdown activity are collected. Socket completion, recorder submission and wire order may differ. Recording consumes disk and applies normal queue backpressure.

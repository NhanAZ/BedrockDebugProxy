# AUDIT-0295 - Extend offline event inspection and traffic analysis

## Intent and scope

Close verified gaps in event selection, byte search, traffic statistics and selected exports. Extend `inspect` and its usage, the capture cursor's confined reads, internal analysis, tests, README, changelog and analysis guide. Defaults still stream event JSON Lines after full verification. The writer, schema, forwarding, protocol and BedrockPackArchive import contract are unchanged.

## Evidence and provenance

The [source review](../research/bedrock-tooling-2026-12.md) records the baseline and inspected revisions. These are new reader capabilities. The earlier layout issue in [AUDIT-0237](AUDIT-0237-maintenance-review.md) requires canonical paths and verified input. All code was written independently. No runtime dependency was added.

## Validation

- Baseline `go test -count=1 ./...` passed. The new CLI cases initially failed on unknown options and unchanged help. Focused tests then passed, including corrupt blobs, a cross-read search, large integer matching, sequence ranges, repeated blob references, missing and empty blobs, interval boundaries, malformed arguments, CSV cells and PCAPNG reassembly.
- `tools/format.ps1`, `tools/quality.ps1 -Race` and whitespace checks passed. The gate built both entry points, linted with zero findings and reported no known vulnerabilities.
- A local TShark 5.0.0 run read the output from four synthetic observations. All six frames matched nanosecond times and offsets. Reassembled bytes matched the original four payloads, including an empty payload and 281600 bytes spanning three frames.
- On Windows, `inspect --limit 1` on 30000 synthetic decoded events with 512 text bytes each took median 159 ms at the baseline and 94 ms on this change. Five alternating measured runs per binary followed a warmup, with equal output. This measures early termination of the second scan on this fixture only.
- Live validation was not performed. The change operates offline. For optional operational validation, use a closed authorized local-server session, compare filtered raw counts against the event stream and check reconstructed TShark bytes against the referenced hashes. Preserve verifier diagnostics privately on mismatch.

## Limits

The review does not establish ecosystem-wide parity. PCAPNG retains existing observation boundaries. Its frame count can exceed the observation count. Treat selected output as sensitive. The guide documents pattern, grouping, binary and preview limits. No CI, release matrix or public server claim is made.

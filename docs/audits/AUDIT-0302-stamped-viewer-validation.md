# AUDIT-0302 - Validate filtered navigation and final live pages

Documentation only. No runtime impact. Record clean Windows testing of `22526aaf082b9872ab8d2eb26cace1a56ec5b542` and update the [source review](../research/bedrock-tooling-2026-12.md) after checking the remote revisions again. All fixtures were synthetic. No private capture or upstream source was imported.

## Build and automated checks

- The runtime passed `tools/format.ps1`, `tools/quality.ps1 -Race`, the TypeScript production build and 12 Node tests. The resulting dev proxy reported the expected revision and protocol 2259. The local proxy executable had SHA-256 `937c9dcfdc2ba40008702d5012f46032024a82dbc09d1ae9e4b894682b9be48a`. The archive companion built. The stamped BedrockPackArchive producer verification and Golem MCP fixture passed with both opt-in test variables enabled.
- Compared 120 seeded original event queries with `9660366`. Event pages matched. Traffic totals and first-event links agreed with the underlying stream. Another 100 exact filter combinations matched CLI inspection for counts, newest rows, order and jump targets. The fixture included 542 packet observations totaling 407126 bytes and 108 transport observations totaling 75086 bytes.
- TShark 5.0.0 read all six Upper PDU frames. Offsets and nanosecond timestamps matched and reassembly recovered the original four payloads including empty and 281600-byte bodies. Separate checks passed for 18 raw exports, 75 byte searches and three interval reports.
- Another seeded fixture contained 71 decoded events. All 65 JSON Pointer selections agreed with independent scalar comparisons, including escaped keys, array indexes, missing values, nulls, Booleans, multibyte strings and integers above the JavaScript safe range.
- On this Windows host the median filtered tail request took 31.68 ms at `9660366` and 0.62 ms at `22526aa`. Both used the same Go benchmark with 30000 matching indexed rows, a 500-row tail and three runs of three iterations. In a separate 30000-event fixture, five alternating runs after warmup of `inspect --limit 1` produced identical output and medians of 159 ms and 108 ms respectively. These measurements describe only those queries on synthetic data.

## Chrome on loopback

The generated fixture `synthetic-traffic` started with one event. Appending another 649 together and closing the manifest exercised the [browser smoke checks](../web-validation.md) added here. Each independent run reached Verified. Following selected sequence 650 and showed rows 551-650. With the maximum blob size set to 60 bytes, following selected sequence 647 and showed matches 182-281 of 281. Disabling Follow live kept sequence one selected on the first page.

Opening the closed fixture at an emulated 390 by 844 viewport showed the first page. An inverted byte range produced an inline error. Correcting it yielded a single event and the chart linked back to sequence one. Removing the upper sequence bound matched two events, clearing the exact filters preserved the 32-event text result and resetting restored all 650 events. No warnings or errors appeared in the console in any of these four sessions.

## Boundaries

This checkpoint extends the offline reader and viewer beyond v0.7.0. No public server, retail rendering, cross-browser, release or remote CI validation was performed. An authorized local integration check can close a session with a burst of packets, compare the newest raw sequence in the viewer with the filtered CLI output and preserve verifier diagnostics privately on a mismatch. A release still requires its own exact-revision validation. These checks do not establish protocol library compatibility, client overlays, raw datagram visibility or reconstruction of a playable world.

The documentation pass ran the canonical formatter and tools/quality.ps1 successfully. All 30 relative file links added since the baseline resolved locally.

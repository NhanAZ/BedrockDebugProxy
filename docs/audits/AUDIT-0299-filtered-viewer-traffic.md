# AUDIT-0299 - Explore filtered traffic in the viewer

## Intent and scope

Add an on-demand traffic snapshot to the existing loopback viewer. Reuse CLI byte distribution accounting and the event list filters. The same immutable row index serves the event stream, chart and navigation. Match ordinal offsets include non-traffic events so a jump targets the right page. The page can jump into past events during live capture by pausing Follow live. Limit results to 1024 traffic groups and 65536 packet groups with explicit errors.

Optimize live tail pages. Previously each match after the first page shifted the entire result slice. Now a filtered tail scans backwards, counts matches, copies at most one page and reverses that page once. Unfiltered pages use direct indexed access. Release the index read lock before counting or sending HTTP data. Appends never mutate existing rows.

Changes cover internal analysis, viewer Go routes and tests, the React application and embedded assets, README, analysis guide and changelog. The v1 schema, recorder, proxy, Golem and archive import contract are unchanged.

## Evidence and provenance

The [source comparison](../research/bedrock-tooling-2026-12.md) identified packet length, interval and type analysis in Spyglass and Wireshark. Follow [ADR 0009](../decisions/0009-live-capture-viewer.md) and retain the capture boundary. Implementation was independent. No new dependencies, resources or external services were added.

## Validation

The canonical formatter and `tools/quality.ps1 -Race` passed. This includes the full test suite, viewer HTTP and asset checks, both builds, zero lint findings, a clean vulnerability scan and whitespace checks.

The new HTTP test initially failed with 404 on the old viewer. Focused coverage checks shared filters, reference counts, zero and absent blobs, connection and hop separation, interval boundaries, packet ID zero, group limits, bad lengths and times, cross-page offsets, live snapshots and ordered filtered tails. The TypeScript production build and all ten Node tests passed. Vite still warns about the single bundle exceeding 500 kB and the redundant inlineDynamicImports option.

The synthetic benchmark requested the newest 500 of 30000 matching indexed rows through the HTTP handler. With three repetitions of three iterations, the median went from 30.94 ms per request at `ce0c2cc` to 0.55 ms in the initial optimized implementation on this Windows machine. This measures that query only. An independent comparison against the original baseline matched all 120 event pages, snapshot totals and reported jump targets in the selected queries.

## Limits and follow-up

The chart snapshots one index state and does not infer physical bandwidth. Live updates are opt-in through Refresh. The panel reads no packet bodies. The CLI retains finer interval control. Use a clean stamped build to verify both closed and live pages, group selection, counts, peak navigation, filter reset, finalization and console status. No authenticated public server or retail gameplay observation is required to exercise these derived views.

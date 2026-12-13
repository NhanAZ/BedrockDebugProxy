# AUDIT-0300 - Apply exact filters to the stream and traffic snapshot

## Evidence and intent

The packet facet only selects names. Free text searches sequence numbers, timestamps and decimal IDs together. It cannot isolate an unnamed raw packet by ID or require a blob of a particular size. This is a viewer limitation. The [source comparison](../research/bedrock-tooling-2026-12.md) identifies the filtering workflow in Gateway. Follow [ADR 0009](../decisions/0009-live-capture-viewer.md) and use the existing index. Keep exact filters separate from text search so that old queries keep their meaning.

## Validation of the preceding viewer

Both binaries were built from clean revision `802c69c6ca8a5b91b931e99aa93952b38988f2f9`. The stamped BedrockPackArchive producer checks, synthetic Golem MCP flow, TShark PCAPNG reconstruction, 18 raw exports, 75 byte searches and three statistics comparisons passed. The 120 event queries agreed with `9660366`. Independent checks confirmed the snapshot totals and every reported jump target for those queries.

In Chrome, 650 synthetic events on seven pages yielded 542 raw packet observations with 407126 bytes and 108 transport observations with 75086 bytes. Selecting Bytes highlighted the 101692-byte peak and reached sequence 502 on page six. The second packet page linked back to sequence 17 on page one. Text filtering, reset and group selection worked. A separate live fixture refreshed after its second event. Jumping to sequence one paused Follow live and retained selection through final verification of all four events. Neither page reported console errors or warnings.

## Change and checks

Add exact predicates to the loopback event and traffic handlers. The React filter form submits the values together, preserves decimal precision as strings, and lets users remove one condition or clear the set. Cancel pending search timers when changing another filter. Update singular counts, the embedded assets, tests, README, analysis guide and changelog. Independent implementation with no new dependencies, storage, protocol, CLI or importer changes.

HTTP tests failed against the previous handler and passed with both endpoints, including zero, absent metadata, explicit size bounds, escaping, overflow and bad ranges. Eleven Node tests and the production TypeScript build passed. Vite retained the existing single bundle and inlineDynamicImports warnings. A synthetic comparison of 100 queries agreed with CLI inspection on matching sequences, totals, tail order and reported jump targets. In a Chrome mobile precheck the form rejected inverted bounds and selected one 60-byte event after correction. The first quality run flagged signed conversions and missing JSON tags on the test response. Use signed bounds for the signed metadata and explicit tags in the test.

The browser requires a clean stamped check after commit. A separate synthetic test on `802c69c` found that closing during a burst can leave Follow live at the old page. The server had all 650 events. Investigate the existing browser transition separately. No public server or retail session was used.

After correction the canonical formatter and tools/quality.ps1 -Race passed with zero static analysis and vulnerability findings.

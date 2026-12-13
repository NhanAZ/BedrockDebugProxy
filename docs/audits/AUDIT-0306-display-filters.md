# AUDIT-0306 - Combine metadata conditions in display filters

## Intent and boundaries

[Source review](../research/display-filters.md) describes the boolean selection gap and the mapping to recorded observations. Added one bounded parser and evaluator in internal/analysis. Wired it to inspect, shared viewer predicates, local validation, HTTP tests, the Exact filters popover, usage, changelog, guides and rebuilt frontend assets. Updated the [tool comparison](../research/bedrock-tooling-2026-12.md) after checking all default branches and comparing the eight Wireshark files. No copied code, new dependency, producer, schema or traffic handling change.

The grammar targets recorded metadata. Unavailable fields cannot satisfy comparisons. Name text has exact case, and direction is relative to the game client. This does not recover client decoder observations, join events or accept arbitrary Wireshark syntax. The expression travels in a private query URL like the other viewer filters.

## Verification

Go parser and CLI tests cover precedence, grouping, missing values, unsigned limits, escapes, malformed input, duplicate options, combinations and help. Both HTTP views and validation use the same predicate. Fuzzing completed 172163 executions in a 15-second run. A separate generator compared 65 expressions on 650 events with expected CLI, event list and traffic results. Compiler diagnostics showed the viewer's temporary blob reference did not escape.

The initial Node test exposed an unintended 32-character numeric limit. The fix checks the UTF-8 byte length separately. All 14 Node tests and production build passed with the existing chunk size and inlineDynamicImports warnings. Focused lint reported a formatting difference in the test table and passed after formatting. Chrome on a development build retained 221 events on invalid input and matched eight after correction in both views. No console errors or warnings appeared. The removal label was then shortened. Repeat on the clean stamped build, including removal and a compact viewport. No remote CI, authenticated server, retail or release validation.

The canonical formatter and tools/quality.ps1 -Race passed with zero lint or vulnerability findings.

## Previous runtime

At 936bb837ca790bb235d10998842d6cdcaae4f6de both binaries built and the stamped BedrockPackArchive producer and Golem MCP checks passed. The independent 201-event fixture matched all four tiles, masks and 28 rejections. The disposable Golem loopback server delivered two updates. All 16384 reconstructed pixels matched and no decode errors were recorded.

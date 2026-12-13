# AUDIT-0307 - Check the combined offline workflows

Documentation only. No runtime impact. Record the clean Windows validation of `b2bbe8211b3e3d8b18b95cd1cc9c13c0cf360181` after [imports](AUDIT-0303-offline-import.md), [marks](AUDIT-0304-marked-events.md), [map textures](AUDIT-0305-map-textures.md) and [display filters](AUDIT-0306-display-filters.md). All inputs were synthetic. No user data or upstream source is included.

## Build and behavior

The stamped proxy reported 1.26.70 protocol 2259 and had SHA-256 `e131fe9459ce0ecf237b121fb5311d60e0e999e2f865f2bc39e33b51bd6c6e55`. BedrockPackArchive built. Its opt-in stamped proxy and Golem MCP compatibility tests passed. The runtime change passed the canonical quality gate with the race detector, the frontend build and 14 Node tests.

- Independent imports checked 220 ProxyPass and 140 each of BTCP v4 and v5 observations. The latter included synthetic ZIP caches. The complete originals and packet bodies agreed with the source, including direction, correlation where present and the expected unreadable header.
- A seeded comparison of 100 selections checked marked JSON Lines, CLI output, byte changes and traffic. On 650 observations, 120 legacy viewer query results agreed with `9660366`, 100 exact filter cases matched and 65 compound expressions agreed with independent CLI and HTTP expectations. A further 65 JSON pointer cases passed.
- TShark 5.0 reassembled four payloads from six Upper PDU frames with the expected offsets and timestamps. Eighteen direct reads, 75 searches and three interval reports matched.
- The independent 201-event map fixture matched all 65536 pixel and coverage values and rejected the 28 deliberately short updates. A disposable Golem loopback session spawned, received two map updates and closed without decode errors. Inspection reproduced all 16384 expected pixels.

## Browser

Chrome on loopback, both desktop and emulated 390 by 844, opened the generated 221-event import. An incomplete expression kept the full result and displayed an inline error. The corrected `frame.number == 2 or (received and frame.number > 214)` matched the same eight events as the CLI, sequence 2 and 215 through 221. Traffic showed eight observations. Removing the filter restored 221. Document and viewport widths were both 390 in the compact check. No console errors or warnings appeared.

## Performance and limits

The documentation check ran the canonical formatter and tools/quality.ps1 successfully. All 60 newly added relative file links since the tooling baseline resolved and the full whitespace check passed.

A temporary Go benchmark scanned 30000 indexed raw rows with packet ID 1 and 12-byte blobs, matching 5000 events by ID and lower sequence bound. The median of three 300 ms benchmark runs was 0.45 ms for exact predicates and 1.79 ms for the analogous parsed expression. Both reported zero allocations per scan. Parsing, I/O, sorting, HTTP and rendering were outside that measurement. HTTP timings were noisy. Prefer exact filters for simple intersections. This result does not establish general performance parity.

Compared with v0.7.0 the new readers, renderer and viewer justify a release validation checkpoint. No release, public server, authenticated session, other browser engine or retail rendering was tested. Before release, run the six-server validation on its exact candidate. For map coverage use a controlled map-producing server. Compare the raw map updates with the rendered coverage, and retain a private closed capture and verifier diagnostics if any pixel differs. No remote CI result is claimed.

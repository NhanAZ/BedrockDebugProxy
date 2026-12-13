# AUDIT-0305 - Inspect observed map textures

## Scope and provenance

[Texture evidence](../research/map-textures.md) and FIX-0191 document the newly reproduced pixel limit. Updated the local MIT codec's pixel slice call, added the offline derivation in internal/bedrock and wired the maps format through inspect, both help paths, tests, user guides and notices. No new dependency or imported code. No change to packet layout, protocol baseline, capture fields, archive producer contract, pack selection or transmission. Raw bodies and existing decode errors remain unchanged.

## Checks

Baseline bedrock and CLI tests passed. A new limited reader regression failed at 1025 and 16384 pixels before the fix and passed afterwards. It rejects 16385. Synthetic inspections checked non-square updates, missing bytes, duplicate coverage, alpha, sequence selection, identity separation, unsupported versions and stable output. The decoder fuzzer completed 308329 executions in a 15-second run. An independent encoder and PNG reader matched 65536 pixels and mask values across four tiles, including a large map ID and 28 truncated packets in 201 events.

Golem network joined a disposable unauthenticated loopback server, spawned, received a full map and a 3 by 3 patch and quit. The verified inspection matched all 16384 final pixels without decode errors. Repeat both checks on the stamped build. On an authorized server offering a known map, compare the upstream raw sequence and coverage after a partial update. Retain the closed capture privately on failure. No public service, retail rendering, remote CI or release validation. The report omits unobserved regions, decorations and world framing. It neither requests missing maps nor reconstructs a playable world.

## Previous stamped build

At e5f3710430e2ade9b4f155059f083f27372056e4 both builds and the proxy and Golem MCP producer compatibility checks passed. Repeated the 220 and 140 plus 140 import fixtures, 100 marked selection checks, 120 viewer queries against the baseline, 100 exact filter cases, TShark reassembly and raw, search and interval checks successfully. Chrome selected events 2 and 106 across pages. The field changed from 0 to 104 and the only changed preview byte was at 0xB. Traffic matched two and Reset retained both marks. An injected test fetch of a blob URL was blocked by CSP. Reading the generated Blob directly in the test confirmed the two original sequences. A fresh unmodified page exercised download and hid packet ID 9, leaving only the source event, with no console errors or warnings. The browser's file destination was not inspected.

The initial static analysis found missing JSON tags in the report test. After adding them, the canonical formatter and tools/quality.ps1 -Race passed with zero lint or vulnerability findings.

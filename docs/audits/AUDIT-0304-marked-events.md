# AUDIT-0304 - Mark, compare and export selected events

## Intent and evidence

The [selection review](../research/marked-selection.md) identifies missing disjoint selections and exclusions. Added independent bounded predicates shared by inspect and the viewer, help and guide examples, page-local marks across pagination, two-event comparisons and original JSONL download. The embedded assets were rebuilt. No new dependencies, capture changes or network behavior.

## Validation

Go endpoint and inspect tests, 13 Node tests, production frontend build, formatting and tools/quality.ps1 -Race passed. Lint and vulnerability checks reported no findings. The existing bundle size and inlineDynamicImports warnings remain. On synthetic data, 100 generated selections cross-checked HTTP output, CLI filters, traffic and byte differences. A development browser run selected events 2 and 106 across pages, checked the changed demo value and byte, selected traffic and reset without losing marks. The console was clean.

For the previous commit c57ef7def309ab3648ec1cdff7817787effd3e95 the stamped proxy and companion built and the producer and Golem MCP compatibility tests passed. Independent generators checked 220 JSONL records and 140 records each for BTCP v4 and v5 with ZIP prefixes. Source hashes, body bytes, directions and correlations matched. TShark 5.0 reassembled six payloads. Eighteen reads, 75 searches, three statistics checks, 120 baseline queries against 9660366 and 100 exact filters passed. Chrome showed the verified private import, 220 traffic observations and the unreadable header at event 221 on page three with no console warnings or errors.

## Limits

Selections have 512 entries at most. JSONL downloads are private and capped at 16 MiB. Comparison reads up to 2 MiB per line and labels bounded field and byte results. Run the clean stamped build on the same fixture and exercise the controls and HTTP paths again. No live authenticated client, public server, CI or release validation was performed.

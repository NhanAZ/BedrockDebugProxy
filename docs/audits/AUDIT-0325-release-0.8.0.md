# AUDIT-0325 - Prepare BedrockDebugProxy 0.8.0

## Scope and evidence

The 35 commits since v0.7.0 add offline import, filtering, byte ranges, RakNet observations and world export. The release keeps Bedrock 1.26.70, protocol 2259 and capture v1. Reviewed the changelog against Git history, the local codec patches, the import and world save research, go.mod and THIRD_PARTY_NOTICES.md. No new dependency or external source was introduced in this change.

The README now connects a synthetic block update to inspection, MCP queries and versioned references. CITATION.cff identifies the software release. The release guide keeps that metadata aligned. Search visibility and third-party citations cannot be guaranteed.

The previous validation report fix did not cover independently authored CLI strings, proxy logs or annotations. Reviewed Go string literals and comments, viewer source, tools, validation guidance, the fix history and project Markdown. Rewrote ordinary prose and retained structured fields, syntax, upstream diagnostics, licenses and historical audit reports. The viewer change only affects how verification issues are joined before opening a capture. No HTTP response or asset changed.

BedrockPackArchive rejected the new minor version. Extend its existing producer range through 0.8.x and exercise the version in the current protocol import fixture. Archive selection, decryption, parent sequences, hashes, manifests, key counts and index fields retain their existing contract.

## Validation

The old build failed the new producer, limitation and live reporter assertions. After the corrections, tools/format.ps1, tools/quality.ps1 -Race and whitespace checks passed. Checks covered both entry points, loopback, the synthetic archive importer, validation reports, viewer HTTP, static analysis, vulnerabilities and license inventory. Checked the citation against CFF 1.2.0, parsed the MCP example and resolved local README links and anchors.

Chromium opened the synthetic block update fixture on the clean 058d5de build for the screenshot. The CLI and viewer agreed on event 3 and runtime ID 1784. Blob Bytes opened without console errors. The fixture contains 24 generated events and no live traffic.

## Release verification

After committing, repeat the browser and CLI checks and run the external verifier and MCP importer against the stamped binaries. Require CI and fresh authenticated Golem reports on all six release targets. Inspect the offered packs, decryption, bidirectional traffic and spawn, then close without interaction. Preserve the closed capture privately for diagnosis on failure. No live result or retail rendering claim is inferred from the synthetic checks.

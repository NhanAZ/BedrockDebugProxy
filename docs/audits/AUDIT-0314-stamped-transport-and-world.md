# AUDIT-0314 - Verify transport and world views on a stamped build

A new CLI diagnostic corrects the singular issue count and explains empty frame and world selections. The previous output gave no hint when filters selected no relevant events. Only help, stderr, focused tests and documentation change. JSON Lines, exit status, protocol handling and capture storage are unchanged. The clean local baseline for the independent checks was 00ddba8ec8f8a687d5b21606ca5be38de515225f, Bedrock 1.26.70 protocol 2259. Both executables built. The stamped producer and Golem MCP compatibility tests passed. The [source review](../research/bedrock-tooling-2026-12.md) records the upstream comparison. No third-party source, dependency, capture or artifact is included.

## Local validation

- A disposable Golem loopback reached spawn. TShark read all 92 UDP bodies from the PCAPNG output. Independent checks matched socket direction, digests, sequence values and ACK counts. The 74 data frames yielded 41 messages. An independent parser matched original offsets, bytes and SHA-256 of the four-part and 31-part groups.
- The same exchange verified two block sections, a last-cell update at negative coordinates, explicit air, 24 inline and eight cached biome sections, repeat markers, source sequences and 16384 map pixels. Two single-byte tails remained explicit. A separate deterministic Python encoder checked 368640 block and biome cells across the nine supported palette widths.
- Chrome on the clean build highlighted all eight bytes of the synthetic declared hash 999 and the ten-byte encoded cache field including its length across two rows. No console warnings or errors.
- Synthetic imports checked 220 ProxyPass records with one expected header error and 140 records each for BTCP versions 4 and 5. Exact source and raw bytes were verified. Other independent checks covered 18 raw reads, 75 byte searches, three interval reports, 65 JSON pointer queries, 100 exact filters, 100 selection and comparison cases and 65 compound filters. Map checks compared 65536 pixels and coverage values and accounted for 28 deliberately truncated records.

Four runs each of frames, world, fields, maps and stats produced identical bytes. Sequence cutoffs preserved the original block before its update, showed 24 biome sections before the missing cache reply and 32 after it, and withheld both split payloads when the final fragment was excluded. These partial reports exposed the singular count issue. A separate synthetic test shuffled 917 observations in 100 groups sharing five split IDs. All group payloads and hashes matched, and the report preserved all 100 duplicate observations.

## Diagnostic validation

The modified CLI passed formatting, focused help, frame and world tests, lint, tools/quality.ps1 -Race and staged whitespace checks. A direct comparison between the development build and the stamped baseline at 32 cutoffs found byte-identical JSON Lines. Both empty selections produced guidance on stderr. For a controlled live check, select a prefix ending before the last fragment or cache reply, confirm a single issue, then remove the cutoff and compare the complete body. Keep the closed session and both selections private.

## Release boundary

Compared with v0.7.0, opt-in socket collection adds sensitive pre-accept observations and the CLI and viewer now interpret several new kinds of evidence. A separate release validation checkpoint is useful. The synthetic results do not establish real server interoperability or feature parity with all eleven tools. No authenticated public session, retail observation, remote CI, tag or publication was performed. Before release, run the [validation workflow](../validation.md) on the intended candidate. Retail rendering is optional. For a controlled server check, capture an offered cached column and a known block change. Compare the before and after selection, original datagrams and cache response. Keep failing inputs private.

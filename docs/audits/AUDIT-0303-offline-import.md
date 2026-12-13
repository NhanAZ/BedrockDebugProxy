# AUDIT-0303 - Convert local ProxyPass and bedrocktool files

## Intent and scope

Address the missing input formats in the [tooling review](../research/bedrock-tooling-2026-12.md) with one offline command. [ADR 0022](../decisions/0022-offline-capture-import.md) and the [format review](../research/offline-import.md) describe the decision. Added independent readers, recorder integration, CLI and usage tests, help, guides, changelog, notices, a pack importer rejection test, portable archive warnings and viewer labels. The embedded assets were rebuilt. The existing v1 schema, native producers, transport, protocol and archive acceptance rules are unchanged.

## Evidence and checks

Both source repositories still matched their reviewed Git revisions. The existing S2 module pin is now direct. Its package license was checked in the generated distribution bundle. No external implementation was copied. The distinct generator prevents a foreign packet source from being accepted by BedrockPackArchive. No ZIP entries were opened or written to the filesystem.

Focused Go tests include raw and compressed packet records, repeated and absent blobs, malformed headers, conflicting source ID, subclients, frame damage, cancelled reads, source preservation, no overwrite, ordering and clock reversal. CLI tests check import, verification, inspection, field filtering, viewer traffic, analysis, explanation, export and archive rejection. The container fuzzer passed 130247 executions in a 15-second run with two workers. Independent generated data exercised 220 ProxyPass records and two 140-record BTCP files with a real synthetic ZIP prefix. Byte checks, direction totals, stage and correlation filters passed.

The first focused lint run flagged the help guard and a bounded test conversion. The guard now uses slice equality and the conversion follows an explicit bound. The focused lint rerun had zero findings. Twelve Node tests and the production frontend build passed with the existing bundle size and inlineDynamicImports warnings.

## Limits and follow-up

Use the exact stamped build for browser checks, producer compatibility and a second independent conversion. Test the source warning, traffic selection and header errors on loopback. The inputs are synthetic, with no real player files, live authentication or release testing. Imported fields come from the source and do not prove local decoding. Headerless records stay visible as errors. Transfer caches are private, opaque evidence. The v4 path was validated against the reader contract and a separate fixture generator.

The canonical formatter and tools/quality.ps1 -Race passed. Static analysis and the vulnerability scan reported zero findings.

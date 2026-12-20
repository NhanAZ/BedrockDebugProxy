# BedrockPackArchive

Build this companion executable from the Bedrock Engineering Suite repository root.
Offline captures converted with `bedrock-engineering-suite import` are analysis inputs only. BedrockPackArchive rejects their distinct generator. Embedded foreign cache bytes do not establish pack archive or key provenance.

The proxy and Golem keep their own command line. No sibling checkout,
separate Go module or Minecraft installation is needed to import a capture.

```powershell
go build -trimpath -o bin/bedrock-pack-archive.exe ./cmd/bedrock-pack-archive
.\bin\bedrock-pack-archive.exe help
.\bin\bedrock-pack-archive.exe help archive
.\bin\bedrock-pack-archive.exe help fetch
```

Use `fetch --help` or `archive --help` for the same options as `help fetch` or `help archive`. During a fetch, `FETCH` identifies the current target and total. `ROUTE` tracks navigation, `PACK` identifies an archived pack and `SAVED` shows its directory. Check `CAPTURE` for retained sessions. Failures go to stderr. Keep the terminal log private.

## Import a closed capture

```powershell
.\bin\bedrock-pack-archive.exe archive --capture .\captures\<SESSION> --output .\out
```

Replace `<SESSION>` with a native proxy or Golem capture directory whose manifest status is `closed`. A session marked `failed` can pass `verify` and still be rejected by `archive`. To preserve a failed session, use the proxy's [portable export](../../docs/analysis-and-export.md#portable-export).
The built-in verifier checks the full capture before extraction. Existing
scripts may pass `--bedrock-engineering-suite PATH` to use that trusted executable's
`version` and `verify` commands instead. External executables must report
a supported 0.3.x through 0.10.x version or a stamped development revision.
Version acceptance alone does not guarantee support for each network option.

The importer looks up derived ZIPs and contents manifests by parent
sequence. Encrypted packs require both artifacts from the original connection.
This tool cannot decrypt an old encrypted-only capture. See the
[pack contract](../../docs/resource-packs.md). The source remains unchanged.

Each server directory contains extracted pack folders and an append-only
`archive-index.jsonl`. Each row records the selected ZIP hash, capture,
sequence, hop, generator, pack identity and paths. The hash identifies
the ZIP used for extraction, which may be the plaintext derivative.
An indexed name and hash can reuse a folder across imports. Use a trusted,
private output directory and one writer. A fresh output root is preferable
when checking an old snapshot. Reuse does not verify every existing file.

Extraction rejects unsafe paths, symlinks, duplicate ZIP entries, missing
`manifest.json` and conflicting contents manifests. A nested manifest is
accepted. Limits include 100,000 ZIP entries, 2 GiB per archive and expanded
pack, 16 MiB per derived contents manifest, 1 MiB per language line and
64 MiB per existing index line. Staging is per pack. A later failure can
leave earlier folders without a completed index. Keep failed output separate.

## Fetch explicitly selected Experiences

Build a stamped producer from a clean checkout or supply a trusted compatible
binary. Authenticate via the producer. Use only accounts, servers and
material you have permission to access and retain.

```powershell
.\tools\build.ps1 -Version dev -Output bin/bedrock-engineering-suite.exe
.\bin\bedrock-pack-archive.exe fetch --bedrock-engineering-suite .\bin\bedrock-engineering-suite.exe --output .\out --target "experience:<NAME>"
```

Replace `<NAME>` with the exact Experience name. Repeat `--target` for
additional targets. See [navigation and limits](NAVIGATION.md) before
running. Fetch requests device authentication and resource-pack decryption
on the accepted connection. `--connect-timeout` controls upstream login and
pack exchange per hop. It defaults to `3m` and must be positive and at
most `15m`. Route and scenario deadlines are separate.

**Captures now stay in the system temporary directory by default.**
Record the printed paths and move required evidence to durable private
storage before temporary files expire. `--keep-captures=false` removes
successful temporary sessions. Failed targets retain their working
directories. Help and successful commands exit with code 0. Failures exit
with code 1. Review per-target results even when the batch fails.

Keep all outputs private. Extracted files can contain per-file keys.
The index records counts and paths. Follow the [handoff guide](../../docs/archive-handoff.md)
before using any result as a snapshot.

## Compatibility checks

The root quality gate builds both entry points and runs the archive tests,
including synthetic imports and local protocol loopback. To exercise the
external verifier and Golem MCP against the same stamped build, run in a
fresh PowerShell session after building the producer.

```powershell
$env:BPA_TEST_BEDROCK_ENGINEERING_SUITE = (Resolve-Path .\bin\bedrock-engineering-suite.exe).Path
$env:BPA_TEST_GOLEM_MCP = "1"
go test -count=1 ./cmd/bedrock-pack-archive
```

The test queries synthetic packet metadata through MCP before import and
checks that the packet payload remains withheld. No public server is used.

### Optional transport evidence

The v1 producer can interleave `transport.datagram` and `transport.socket_error` observations. The importer selects resource-pack events by kind and explicit parent sequence. These transport records do not supply keys, archives or completion evidence. The compatibility fixture includes an unrelated datagram.

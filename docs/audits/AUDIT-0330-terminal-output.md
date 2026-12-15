# AUDIT-0330 - Unify terminal output and command help across both executables

## Intent and scope

Make operator messages readable in a narrow terminal while preserving the data streams used by scripts, MCP and BedrockPackArchive. This runtime change covers both executable entry points, the shared `internal/terminal` renderer, proxy console summaries, authentication diagnostics, help, tests and usage guides. See [FIX-0198](../fix-history.md#fix-0198---align-terminal-help-and-separate-verification-from-session-status).

## Evidence and provenance

At `8ea691701d4abef02ba5403e6f408dd26fdb5e1c`, the root guide printed long descriptions in fixed columns. Some commands returned status 2 on `--help`. Others treated it as a capture path. A failed session with intact files produced coarse verification messages without a separate status summary. The new help, error and integrity regressions failed on this baseline.

The actual registered options supply names and defaults. Human displays use the existing PocketMine color roles, explicit labels and one writer per stream. The renderer escapes terminal control characters in dynamic log messages. It does not change captured packet bytes, raw library diagnostics in the session, evidence selection, storage, authentication policy, protocol behavior or pack reconstruction. The archive helper still recognizes the listener readiness line and the exact producer version format.

The Go module graph already selected `golang.org/x/term` at `v0.48.0`. This commit uses its public `IsTerminal` and `GetSize` functions directly for console detection and terminal width. Reviewed the pinned module, its Windows implementation and BSD-3-Clause license. No dependency version or checksum changed. The license inventory includes the newly compiled module. No external code was copied.

## Validation

- `tools/format.ps1` and `tools/quality.ps1 -Race` passed. The first static analysis run flagged positional indexing in help detection. The final code compares argument slices and passes with zero findings. The gate built both programs, verified 45 compiled dependency licenses and two embedded asset groups, and reported no Go vulnerabilities.
- The executable matrix covered three help forms for 18 proxy commands and two archive commands. All 60 invocations returned success, identical output per command and empty stderr. Redirected help stayed within 80 columns. Renderer tests exercised widths of 36, 48, 60, 80 and 104 columns, control characters and plain output.
- Compared stdout with the baseline on a synthetic fixture for `verify`, `analyze`, `explain`, default `inspect` and the text, CSV, summary, fields, stats and raw formats. All ten matched byte for byte. The fixture had no wire spans, so the fields comparison covered empty output. The Go suite covers populated fields.
- Windows terminal smoke exercised colored and plain output, invalid options, a loopback-only listener with no client, Ctrl+C, recorder closure and verification. The resulting synthetic session was closed, verified and marked incomplete with five recorded limitations. The shell returned a nonzero interrupt status. No successful upstream connection was inferred.
- The `view --no-open` smoke used generated `playwright-synthetic` input. Chromium exercised diagnostics, focus, direction and exact filters, reset, event details and hex bytes. All 17 observed requests used local GET and the console had no errors. No viewer assets or HTTP responses changed.
- The clean build reference is the commit that adds this audit. Resolve it with `git log -1 --diff-filter=A --format=%H -- docs/audits/AUDIT-0330-terminal-output.md`. Before pushing, repeat the browser and command checks on the stamped producer and run the archive suite with external verification and Golem MCP enabled.

## Limits and follow-up

No live credentials, retail client, public server or private capture was used. Very long indivisible tokens can extend beyond the chosen width. Wide Unicode glyphs and terminal palettes vary by emulator. The viewer URL and account labels remain private even when displayed without color.

For a future connected smoke check, use a disposable Bedrock server. Observe login, pack exchange, spawn and shutdown. Check the terminal hop summaries and compare final verification counters with the local manifest. Keep any failure logs and captures private.

# AUDIT-0331 - Clarify Windows proxy shutdown and refine terminal diagnostics

## Reproduction and decision

On `6ab550406cb066e5b41acc9764271ab8293dc8d3`, start `run --auth none --listen 127.0.0.1:0 --upstream 127.0.0.1:19149` with a fresh capture directory. Wait for the local listener, then press Ctrl+C without connecting a client. Verification finished. The terminal host reported 1 and skipped the PowerShell command following the executable.

An independent observer used a private Windows console, sent one Ctrl+C event after listener readiness and read both process exit codes. Repeated tests on PowerShell 7.7.0 gave these results.

| Invocation | Proxy exit | Launcher exit |
| --- | --- | --- |
| Direct executable | 0 | No wrapper |
| Plain `pwsh -Command` | 0 | 1 |
| `pwsh -Command` forwarding the native exit in `finally` | 0 | 0 |
| [Documented script](../cli.md#stopping-the-proxy-on-windows) with `pwsh -File` | 0 | 0 |

Microsoft documents [console event delivery](https://learn.microsoft.com/en-us/windows/console/generateconsolectrlevent) and [PowerShell exit codes](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_pwsh?view=powershell-7.6). The table reports local observations. A child cannot set its caller's status. Keep the existing signal handling and error paths. Confirm a clean interrupted proxy stop only after recorder closure, artifact completion and integrity checks succeed. The separate session summary continues to report an incomplete capture.

## Scope and provenance

See [FIX-0199](../fix-history.md#fix-0199---distinguish-windows-shell-interruption-from-proxy-shutdown). Help gets argument names from the registered options. Numeric, duration and boolean parser errors give input guidance. Inspection reports the specific invalid range. Narrow terminals wrap counters and text inspection at field boundaries. Direct paths and private viewer URLs stay intact.

The Windows regression re-executes the test binary in a separate hidden console. The single G204 annotation covers the binary returned by `os.Executable` and a fixed test selector. The test uses the existing BSD-3-Clause `golang.org/x/sys` module at v0.50.0 directly. Its version and checksums are unchanged. No external code was copied. No capture schema, packet selection, archive import contract, authentication behavior, viewer asset or HTTP response changed.

## Checks and limits

- `tools/format.ps1` and `tools/quality.ps1 -Race` passed after fixing Go error style and reviewing the one test-only subprocess call. Static analysis reported zero issues. The vulnerability scan found none. The license inventory verified 45 compiled modules and two embedded asset groups.
- The Windows regression failed on the missing shutdown confirmation, then passed ten consecutive runs. It checks exit status and independently verifies the closed, incomplete capture. Invalid option and range tests reproduced the former generic diagnostics.
- The documented script preserved 0 for help, 1 for a missing capture and 2 for invalid arguments. A Windows terminal smoke also returned 0 after Ctrl+C with explicit forwarding.
- All 60 help invocations across both executables returned success with consistent plain output per command. Ten redirected outputs matched the baseline byte for byte on synthetic input. The fields comparison had no wire spans. Populated fields have separate Go coverage.
- Chromium opened the synthetic capture through `view --no-open` at 390 pixels, selected LevelChunk and displayed the expected hex bytes without console errors.
- The clean build reference is the commit adding this audit. Repeat the command checks, browser smoke and external producer compatibility suite with Golem MCP enabled before pushing.

These checks cover one orderly stop at a local listener. They do not establish behavior during login, a forced process termination or a public server session. Long paths, individual fields and Unicode display widths can exceed the terminal width. For a connected smoke test, use a disposable Bedrock server, observe login, pack exchange and spawn, then stop once. Compare the session counters with the private manifest. Keep failure logs and capture data local.

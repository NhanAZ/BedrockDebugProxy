# AUDIT-0329 - Improve viewer navigation and expose capture diagnostics

## Intent and scope

Make event inspection and session diagnostics usable from the keyboard and in a narrow panel. This runtime change affects the React viewer, embedded assets, Playwright coverage, CLI help, MCP packet summary, regression tests and user guides.

## Evidence and provenance

- At `17eafd42529449e762a188d7a43a83c55835ed3e` the mobile table could have no visible rows. Closing diagnostics left focus on the document body. Lighthouse flagged the event count as a mismatch with the Session button name. See [FIX-0196](../fix-history.md#fix-0196---keep-event-rows-and-diagnostics-accessible-on-narrow-screens) and [FIX-0197](../fix-history.md#fix-0197---clear-stale-values-when-reopening-exact-filters).
- The original Playwright regressions failed for row visibility, diagnostics focus and stale packet ID zero. The CLI regression observed exit code 2 for `view --help`. The MCP regression found no completeness flag.
- The viewer uses the existing session response. The streaming [MCP cursor](../../internal/capture/cursor.go) already reads the manifest, so `packet_info` can return four additional scalars without another scan or exposing limitation text. Open manifests can lag. The existing [Go SDK and stdio design](../decisions/0020-golem-mcp.md) supports these fields. No new tool, SDK dependency, HTTP route, capture schema or protocol change.
- All test data came from the [synthetic fixture generator](../../internal/viewer/web/e2e/testserver/main.go) or local variations using the same recorder. No third-party code or private sessions were imported.

## Validation

- `tools/format.ps1`, `tools/quality.ps1 -Race` and the final `tools/quality.ps1` passed. The race run covered the Go changes. The last frontend refinements were checked with the regular gate and Chromium.
- `npm run build`, 14 logic tests and eight Chromium flows passed. Vite retained the existing single-bundle size and ignored `inlineDynamicImports` warnings.
- Local browser smoke passed on the working build using generated `playwright-synthetic` data. Checked focus, diagnostics, shortcuts, filter reset, invalid and inclusive ranges, decoded JSON, hex bytes and light mode. The zero ID and six-byte bounds matched `inspect`. Observed only local GET requests and no browser errors. Mobile Lighthouse no longer flagged the Session control.
- With `view --live` and generated `keyboard-live-synthetic` data, the closing burst reached sequence 105, the minimum size filter reached 104 and paused following stayed on 1. All three verified without moving the search focus. Reopening started at the first row.
- The exact revision for the clean `web-check` build is the commit adding this record. Resolve it with `git log -1 --diff-filter=A --format=%H -- docs/audits/AUDIT-0329-viewer-accessibility.md`. Repeat the browser checks on that stamped build before pushing.

## Limits and follow-up

Chromium viewport emulation covers 320 through 1440 pixels and the narrow desktop split. Physical devices, Firefox, WebKit and screen readers remain untested. These checks do not establish accessibility conformance. No Minecraft client or public server was involved. For a network smoke check, follow an authorized disposable server capture through closure, compare the last matching packet with `inspect` and review the locally retained console and manifest if the status diverges.

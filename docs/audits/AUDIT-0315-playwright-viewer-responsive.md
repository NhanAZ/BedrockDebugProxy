# AUDIT-0315 - Fix filter layout in narrow viewer panels

- Commit subject: `Fix responsive viewer filters in narrow panels`
- Change type: `runtime`
- Runtime impact: `yes`

## Intent

Fix clipped filter controls when the resizable event stream panel is narrow, and add browser-level coverage for this layout and the existing event inspection flows.

## Scope

Use a filter-bar container query to switch between two and four selector columns based on the panel width. Allow the Flow and Channel values to shrink inside their buttons. Pin Playwright Test as a frontend development dependency, add an end-to-end test server that builds a temporary synthetic capture and serves it through the real Go viewer handler, cover narrow and desktop viewport layouts and blob inspection, add a Chromium job to the quality workflow, and document the local command. Capture format, API behavior, protocol behavior, and product CLI remain unchanged.

## Evidence and provenance

The existing viewer switches from stacked stream and inspector panes below 1024 pixels to resizable columns at 1024 pixels and above. The attached screenshot showed that a wide window can still have a narrow stream panel after resizing. The prior build used four filter columns at the panel's 32-percent minimum. A new Playwright assertion reproduced that layout before the CSS fix and now verifies two columns and contained controls. The test fixture is synthetic, exists only in a temporary directory during the test, and is removed when the server stops. Playwright Test 1.66.0 is a development-only dependency and is not bundled into the viewer.

## Validation

- Automated checks: `pass` - `npm ci` reported zero vulnerabilities; `npm run build` passed; `npm test` passed 14 tests; `npm run typecheck` passed; `npm run test:e2e` passed three Chromium flows, including widths 320, 390, 768, 1024, and 1440 and a 32-percent desktop panel, with no console errors; `tools/format.ps1` passed; `tools/quality.ps1` passed with zero static-analysis findings and no Go vulnerabilities; `git diff --check` passed.
- Browser build: the embedded production assets were rebuilt from the frontend source at repository base `0480687d8df1078aaf19d6f06575c423afd5f00f` and exercised through the real loopback Go viewer handler. Manual Chrome inspection at a 1451-pixel viewport with the stream panel at its 32-percent minimum showed a contained two-column filter layout and a fully readable Channel control. The Playwright console checks found no browser errors.
- Live validation: `not_observed` - no Minecraft client or server session was involved.
- Capture or report: `none` - the browser tests generate and remove their own synthetic fixture.

## Limitations and follow-up

The browser job covers Chromium viewport emulation. Physical mobile devices and Firefox/WebKit were not tested. GitHub Actions has not run for this unpushed working tree and must be checked after the change is pushed.

`npm run build` emitted Vite/Rolldown warnings that `inlineDynamicImports` is ignored with code splitting disabled and that the minified bundle exceeds 500 kB. The build succeeded.

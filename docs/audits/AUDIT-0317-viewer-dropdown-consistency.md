# AUDIT-0317 - Use shared menu styling for viewer dropdowns

- Change type: `runtime`
- Runtime impact: `yes`
- Commit subject: `Fix inconsistent viewer dropdown styling`

## Intent

Audit every viewer dropdown and make the Blob Bytes wire-field chooser match the shared viewer controls.

## Scope and evidence

The component scan found one native `<select>` in `SearchableHex`. Direction, channel, rows per page, and traffic group already use the shared Radix Select. Packet and kind use the searchable Command Popover. The differing native menu was limited to choosing a wire field for byte highlighting.

Replace that control with the shared Select while preserving its placeholder, field labels, current selection, and reset behavior. Extend Playwright to open every shared selector, both searchable filter popovers, the Exact Filters panel, and the Marked Events panel through the real Go viewer handler with a synthetic capture. The wire-field response data is synthetic and added by the test only. The test selects a field and confirms both hex and ASCII views highlight it, then asserts that no native `<select>` is rendered.

## Validation

- `npm run build`: passed. Vite reported the existing chunk-size warning and ignored `inlineDynamicImports` setting; build completed successfully.
- `npm run test:e2e`: passed, 4 Chromium flows. Coverage includes the dropdowns and popovers, a synthetic wire-field highlight menu, event/blob inspection, and responsive viewports from 320 to 1440 pixels.
- `tools/format.ps1`: passed.
- `tools/quality.ps1`: passed. The Go suite, build, static analysis, vulnerability scan, embedded JavaScript syntax check, asset tests, and whitespace check completed successfully with zero static-analysis findings and no Go vulnerabilities.
- Mobile Lighthouse: Accessibility 100, Best Practices 100, SEO 91, and Agentic Browsing 100. It reported a visible-label/access-name mismatch on the unrelated session overview button and a missing meta description. Neither finding concerns a dropdown.
- Local viewer: the updated synthetic page returned HTTP 200. Playwright reported no browser console errors in the dropdown flow.

## Limitations

This check covers Chromium emulation, not Firefox, WebKit, or physical mobile devices. No Minecraft client or server session was involved. The unrelated Lighthouse findings remain outside this dropdown correction.

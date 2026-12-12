# AUDIT-0297 - Correct viewer highlights and stylesheet authorization

## Intent and evidence

Clean build `cfa3434f4fe1465eb46fb9aa7354eb976eb02f7c` passed the synthetic stamped BedrockPackArchive and MCP checks. In Chrome, a synthetic 3-byte match starting at offset 15 found the correct bytes but highlighted only three of the next row's four hex digits. Direction selection also produced console errors for two blocked styles. Their reported hashes matched the style text of Radix Select and the scroll lock helper. These are local presentation and integration defects. See [FIX-0188 and FIX-0189](../fix-history.md).

## Scope and provenance

Compute exclusive hex and ASCII spans separately. Attach a fresh cryptographically random style nonce to the document policy and embedded stylesheet link. Pass it to the viewport and the style singleton through its installed nonce API. Keep scripts and network requests self-only. Rebuild the embedded app. No change to captures, proxy, protocol or archive behavior.

The frontend already bundled `get-nonce` 1.0.1 through `react-style-singleton`. Its installed MIT license and existing entry in `assets/FRONTEND_LICENSES.txt` were checked. The viewer now declares that exact version directly. No additional package, version change, copied source or license change was needed. The package API, Radix viewport props and singleton style creation were inspected locally.

## Validation and limits

The new HTTP regression failed before the change. Node regressions exercise the one-byte and split-row cases. The TypeScript production build, ten Node tests and focused viewer tests passed. A local Chrome precheck observed two active nonced styles, no console errors when opening the direction menu and complete hex and ASCII matches across rows. Check the clean stamped build again and record it separately. Live server sessions and retail rendering were not exercised.

The first gate flagged a context-free test request. After switching it to the test context, tools/format.ps1 and tools/quality.ps1 -Race passed with zero lint or vulnerability findings.

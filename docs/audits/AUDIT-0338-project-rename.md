# Audit 0338. Bedrock Engineering Suite rename

Date: 2026-12-20

## Scope

The project branding changes from BedrockDebugProxy to Bedrock Engineering Suite. The Go module, command package, executable, Windows desktop archive, generated viewer, documentation, contribution references, license notices, and current GitHub links use the new name.

The desktop sidebar uses a two-line brand lockup. The first line reads "Bedrock" and the second line reads "Engineering Suite" without allowing the second line to wrap. A desktop regression test covers the two-line text and nowrap rule.

The Windows app-data directory changes to `%AppData%\\BedrockEngineeringSuite`. On first launch, the app moves the former `%AppData%\\BedrockDebugProxy` directory only when the destination does not exist. Existing destinations are preserved. The migration tests cover both cases.

Capture schema identifiers remain unchanged because they are serialized compatibility identifiers. New captures use `bedrock-engineering-suite` generator names. Readers and BedrockPackArchive continue to recognize the former generator names. The external GolemAgent PHP namespace remains unchanged because it is part of that plugin's integration contract.

The README light and dark previews were recaptured from the running desktop app with a local synthetic fixture. A direct Windows window capture produced the PNGs without Computer Use focus overlays. The fixture contains no live account or server data.

## Validation

- `go test ./...` passed.
- `npm run build` passed for the embedded viewer.
- `npm run test:desktop` passed all four Playwright desktop tests.
- `tools/build-desktop.ps1 -Version dev -Output bin/rebrand-preview` built the CLI, pack archive companion, and desktop app. The desktop CLI smoke tests passed.
- `tools/quality.ps1 -LowMemory` passed, including Go formatting, PowerShell parsing, embedded JavaScript syntax, module checks, license inventory, all Go tests, build, static analysis, vulnerability scan, artifact scan, and whitespace checks.
- Both README preview PNGs were inspected at 1920 by 1020 pixels. The light and dark themes render without capture overlays.

## Release status

The public repository is now `NhanAZ/BedrockEngineeringSuite`. Its description uses the new brand. All 15 historical release titles and descriptions use the new name and canonical repository links. Their existing asset names and checksums remain as published, and each description identifies them as pre-rename assets. No tags were moved and no new official release was created.

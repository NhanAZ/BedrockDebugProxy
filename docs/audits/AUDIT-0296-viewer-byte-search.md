# AUDIT-0296 - Search and interpret viewer byte previews

## Intent and scope

Extend the local viewer's Blob Bytes tab with exact overlapping hex or UTF-8 search, offset navigation, contextual highlights, match stepping and numeric reads in either byte order. Changes cover the React component, typed viewer logic, Node tests, rebuilt embedded assets, analysis guide and changelog. No HTTP response, capture format, recording path, dependency or preview limit changed.

## Evidence and provenance

The [tooling comparison](../research/bedrock-tooling-2026-12.md) and [viewer decision](../decisions/0008-loopback-capture-viewer.md) support local byte inspection. The work adds missing preview operations independently. No third-party implementation was copied. Existing pending decode classification and the difference between empty and absent blobs remain intact.

## Validation

`tools/format.ps1`, `tools/quality.ps1 -Race` and staged whitespace checks passed. The gate ran viewer asset and HTTP tests, both executable builds, static analysis with zero findings and the vulnerability scan with no findings.

The new Node tests initially failed because the search and numeric functions were absent. All nine viewer tests then passed. An independent seeded Node comparison checked 2000 cases against Buffer byte search and numeric reads. TypeScript and the production frontend build passed. Vite reported the existing single bundle size warning and ignored inlineDynamicImports with code splitting disabled.

## Limits and follow-up

Use the clean stamped build for a browser check of the Blob Bytes tab, filter reset, selected event details, keyboard navigation, byte offsets, byte order and the browser console. Record that result against the exact code revision in the follow-up validation audit. Live server traffic is unnecessary for this offline preview operation. A number displayed at an arbitrary byte position does not establish a protocol field definition. The viewer sees only the existing preview. Full blob search is available through the CLI.

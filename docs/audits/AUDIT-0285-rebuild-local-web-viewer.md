# AUDIT-0285 - Rebuild the local web viewer

- Commit subject: `Rebuild the local web viewer`
- Change type: `runtime`
- Runtime impact: `yes`

## Intent

Replace the legacy local capture viewer interface with the maintainer's rewritten React-based inspection workbench while preserving its read-only capture APIs and local-only serving model.

## Scope

Added the React and TypeScript source under `internal/viewer/web/` and updated the embedded browser assets under `internal/viewer/assets/`. Updated the Go asset routes and viewer tests, frontend license collection and notices, `.gitignore`, the viewer changelog entry, and `docs/analysis-and-export.md`. Removed the obsolete embedded Minecraft font and glyph assets. Capture schema, recorder behavior, and viewer HTTP API semantics remain unchanged.

## Evidence and provenance

The maintainer supplied the rewritten viewer in the working tree. Review covered the frontend source, generated embedded assets, Go serving routes, viewer tests, license files, changelog, and viewer documentation. A local synthetic closed capture contained a decoded packet with nested fields and blob bytes, a decode error, and a resource-pack archive event.

## Validation

- Automated checks: `.\tools\quality.ps1` passed, including Go tests, build, static analysis, license checks, and capture/whitespace checks. `govulncheck` reported no vulnerabilities in imported packages and one module-only advisory.
- Live validation: `pass` for the local browser preview using the synthetic capture. Checked event filtering and reset, decoded details, raw JSON, and blob previews in hex and UTF-8. No live Bedrock session or real capture was used.
- Capture or report: synthetic capture was generated in the operating-system temporary directory; no capture is committed.

## Limitations and follow-up

Validation used synthetic data only. After pushing, inspect required GitHub Actions for the exact commit and wait for all jobs to finish.

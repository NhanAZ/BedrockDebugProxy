# AUDIT-0336 - Bundle release validation reports as JSON

- Commit subject: `Bundle release validation reports as JSON`
- Change type: `tooling`
- Runtime impact: `no`

## Intent

Replace six or fewer separate validation report assets on each GitHub release with one machine-readable `validation.json` file. Preserve the original report facts and route names so agents can download one asset without losing the distinction between reports.

## Scope

Add `tools/create-validation-bundle.ps1`, allow that packaging-only tool in the documented release evidence equivalence gate, and update the agent guide, release guide, validation guide and changelog. Replace the report assets and references on every existing GitHub release from v0.1.0 through v0.9.1.

The bundle contains the actual report count for each release. It does not synthesize missing historical reports or change the existing per-server report schema. Runtime binaries, tags and live validation evidence remain unchanged.

## Evidence and provenance

The existing public releases contained five or six sanitized JSON report assets using `bedrockdebugproxy.validation.v1`. The v0.2.1 release includes two Mineville Zeqa reports with the same `target_server`, so the bundle records each original filename with its report object.

## Validation

- Automated checks: `tools/quality.ps1` passed. The bundle generator produced and parsed all 15 release bundles. Downloaded assets matched their generated SHA-256 values, and every embedded report object matched its source report. Release descriptions and JSON asset inventories matched the reviewed files.
- Live validation: `not_observed`
- Capture or report: 88 public sanitized report objects are retained in the 15 corresponding release bundles

## Limitations and follow-up

No runtime behavior changes. Historical releases retain the exact reports and outcomes that were already published. v0.1.0 and v0.2.0 have five reports each. The other 13 releases have six reports each. Release tags, source and binary assets are unchanged.

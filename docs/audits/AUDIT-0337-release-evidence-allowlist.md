# AUDIT-0337 - Align release evidence instructions

- Commit subject: `Align release evidence instructions`
- Change type: `documentation`
- Runtime impact: `no`

## Intent

Clarify that the documented docs-only release equivalence also permits the two packaging-only release tools named in `docs/validation.md`.

## Scope

Update the release stewardship instructions in `AGENTS.md` to match the exact allowlist enforced by `tools/check-release-readiness.ps1`.

## Evidence and provenance

The release checker permits Markdown release documentation, `tools/check-release-readiness.ps1` and `tools/create-validation-bundle.ps1` after a validated runtime revision. It rejects other non-documentation paths.

## Validation

- Automated checks: `pending`
- Live validation: `not_observed`
- Capture or report: the v0.9.1 report set remains tied to runtime revision `19a01d20ac4c33f69c689de517e489f7693e084d`

## Limitations and follow-up

No runtime impact. Any runtime-affecting or non-allowlisted candidate change still requires fresh live evidence.

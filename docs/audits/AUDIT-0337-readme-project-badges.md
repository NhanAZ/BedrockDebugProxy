# AUDIT-0337 - Add project badges to the README

- Commit subject: `Add project badges to the README`
- Change type: `documentation`
- Runtime impact: `no`

## Intent

Give README visitors a quick view of the quality workflow, latest release, Go module version, and project license.

## Scope

- `README.md` adds badges for the active GitHub Actions quality workflow, latest stable release, Go version from `go.mod`, and `GPL-3.0-or-later` license.

No runtime behavior changed.

## Evidence and provenance

The quality badge uses the existing `quality.yml` workflow. The release, Go version, and license badge values come from the public repository's release metadata, `go.mod`, and project license declaration.

## Validation

- Automated checks: `git diff --check` passed. All four badge URLs returned HTTP 200. The release badge displayed `v0.9.1`, the Go badge displayed `v1.26.0`, and the license badge displayed `GPL-3.0-or-later`.
- Live validation: `not_observed`
- Capture or report: `none`

## Limitations and follow-up

The quality badge updates with the workflow status on `main`. The release and Go version badges update from repository metadata. No runtime impact.

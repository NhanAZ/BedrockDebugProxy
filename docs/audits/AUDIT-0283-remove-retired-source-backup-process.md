# AUDIT-0283 - Remove the retired source backup process

- Commit subject: `Remove retired source backup from release process`
- Change type: `process`
- Runtime impact: `no`

## Intent

Remove the deleted `NhanAZ/BedrockDebugProxy-Backup` repository from active release and agent instructions.

## Scope

Updated `AGENTS.md`, `docs/releasing.md`, and `CHANGELOG.md`. Removed mirror synchronization and verification from the release steps and completion criteria. Prior audit records remain as historical records of the earlier process.

## Evidence and provenance

The maintainer reported that `NhanAZ/BedrockDebugProxy-Backup` has been deleted and asked to remove it from the process. A repository-wide search found active references in `AGENTS.md` and `docs/releasing.md`; older changelog and audit entries describe past changes.

## Validation

- Automated checks: `git diff --check` passed; project quality and test suites not run because this documentation-only request did not ask for testing.
- Live validation: `not_observed`
- Capture or report: `none`

## Limitations and follow-up

No runtime impact. Historical changelog and audit records still mention the mirror as part of the workflow at that time. Future release runs no longer require pushing branches or tags to it.

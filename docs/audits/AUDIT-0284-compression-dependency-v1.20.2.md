# AUDIT-0284 - Update the compression dependency to v1.20.2

- Commit subject: `Document the compression dependency security update`
- Change type: `dependency security maintenance`
- Runtime impact: `yes`

## Intent

Record the dependency update from pull request #13 and its relevant upstream fixes.

## Scope

The Dependabot commit updates `github.com/klauspost/compress` from v1.18.7 to v1.20.2 in `go.mod` and `go.sum`. This commit adds the user-facing changelog entry and this evidence record. No application source, packet definitions, capture schema, CLI, or resource-pack behavior changed.

## Evidence and provenance

- Upstream [v1.20.2 release](https://github.com/klauspost/compress/releases/tag/v1.20.2), commit `7f5d8528720c895a6106f201719f87eb030a565d`, includes an S2 LZ4 block conversion fix for writing past the destination buffer.
- The upstream [GHSA-fpmh-frq8-7rj8 advisory](https://github.com/klauspost/compress/security/advisories/GHSA-fpmh-frq8-7rj8) identifies the zstd decoder issue and marks v1.20.2 as patched.
- BedrockDebugProxy's vendored gophertunnel compression code uses the dependency's S2 and flate packages. [AUDIT-0267](AUDIT-0267-minimal-spawn-release-validation.md) records that the production code does not use the affected zstd decoder path.
- Pull request [#13](https://github.com/NhanAZ/BedrockEngineeringSuite/pull/13) changes only the indirect module version and checksums.

## Validation

- Automated checks: `tools/quality.ps1` passed on runtime revision `bf193a7063f28d3ae824fa270c10e8209ce4b948`, including tests, build, static analysis, and `govulncheck` with no vulnerabilities. GitHub's Quality gate and Windows compatibility checks also passed on that revision. `tools/build.ps1 -Version dev` stamped the same revision.
- Focused live flow: `not_observed`; the exact-revision packs-only session remains required before merge.
- Capture or report: none.

## Limitations and follow-up

The zstd advisory was module-only for this project because the production code does not call zstd. The S2 dependency is used by the runtime and its upstream fix is relevant. Do not merge until the applicable focused pack-flow evidence is recorded.

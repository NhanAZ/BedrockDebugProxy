# Contributing

This file is the shortest path from a local change to a merge-ready pull request. It links to the detailed rules only when they are needed.

## Before changing code

1. Read `AGENTS.md` for the project boundaries.
2. Trace the affected code path, its callers, existing helpers, tests, and relevant documentation.
3. Keep the change focused. Do not combine a bug fix with unrelated cleanup or protocol updates.
4. Search [`docs/fix-history.md`](docs/fix-history.md) for the reported symptom and inspect its linked evidence before coding. Classify the issue as a known fix, regression, limitation, duplicate, or new root cause.
5. For protocol work, follow [`docs/protocol-updates.md`](docs/protocol-updates.md) and record evidence before coding.

## Before opening a pull request

1. Format and run the complete automated gate.

   ```powershell
   .\tools\format.ps1
   .\tools\quality.ps1
   ```

2. Review `git diff`, `git diff --check`, and `git status`. Do not include captures, credentials, build outputs, resource packs, or unrelated files.
3. Update documentation in the same change when behavior, CLI use, capture fields, or a research assumption changed.
4. For a user-visible, protocol, CLI, compatibility, capture, security, or release-process change, update the `Unreleased` section of [`CHANGELOG.md`](CHANGELOG.md). Do not add entries for internal-only tests, formatting, or audit records.
5. Add exactly one commit audit record under [`docs/audits/`](docs/audits/) for the authored commit. Include intent, scope, evidence, automated checks, live validation status, limitations, and follow-up work. Use the stable change ID from the audit template rather than trying to predict the commit hash.
6. Commit the coherent change. A runtime validation build must come from a clean committed revision.
7. Decide whether manual validation is required.

   - Documentation, comments, and formatting-only changes may be exempt.
   - A retail Minecraft client session is not required for a pull request. For one focused runtime commit, use `run --packs-only` when the changed behavior is exercised during upstream login or resource-pack exchange. Use The Hive as the general baseline, and select a target that exercises the affected transport for protocol-specific changes.
   - Changes outside the packs-only boundary need focused automated, fixture, or loopback coverage for the affected flow. Use `golem network` for direct Bedrock protocol sessions. Use [`golem --data`](docs/golem.md) to simulate players and test server behavior on a disposable local server. Do not treat a packs-only connection as proof of spawn, gameplay, transfer following, or another unobserved behavior. Official releases use the authenticated six-server protocol-client matrix. Retail-client testing is optional and is only for explicit rendering or gameplay claims.
   - Any change that can affect the local web viewer must include the viewer asset and HTTP tests plus the JavaScript syntax check in the same change. Presentation or interaction changes must also be opened in a browser from the clean committed build, with the affected controls exercised and browser console errors checked. Follow [`docs/web-validation.md`](docs/web-validation.md).

8. For a runtime change, build the exact commit and validate it before calling the pull request merge-ready.

   ```powershell
   .\tools\build.ps1 -Version pr
   .\bin\bedrock-engineering-suite.exe version
   ```

   Follow the packs-only capture and report steps in [`docs/validation.md`](docs/validation.md). Its report is expected to say `incomplete` because it does not spawn a player. Upload the sanitized report as a pull request artifact or provide it through the review system without adding it to the candidate commit. Keep the raw capture local.
9. Push the branch and open the pull request using the repository template. State what changed, what did not change, automated results, manual results, and any remaining uncertainty.

## Review comment style

Pull request comments are public maintainer communication. Post from the maintainer account only when the maintainer has explicitly authorized it, and write in a natural, respectful first-person voice that matches the evidence reviewed. Dependabot pull requests are bot-authored maintenance proposals, so routine comments should be brief and should state the decision and its main reason. Do not address the bot as a human contributor with greetings, thanks, or other social language. Use a longer explanation only when audit or debugging requires it. Prefer complete sentences, periods, or `and` over semicolons, and avoid label-style fragments such as `Status: explanation`.

## Dependency update pull requests

Dependabot checks the root Go module and GitHub Actions weekly. It does not manage the local `third_party/gophertunnel` or `third_party/go-raknet` modules because those trees contain reviewed project patches. Review every dependency update as a proposed change, not as an automatic approval.

1. Inspect the upstream release notes, supported protocol versions, license changes, and the complete dependency diff.
2. Run the formatting, quality, build, and CI checks for the exact pull request revision.
3. Treat updates to Go modules, transport, protocol, authentication, resource-pack, or capture dependencies as possible runtime changes. Use the development validation scope and any affected flow-specific automated coverage described in [`docs/validation.md`](docs/validation.md). Retail-client validation is reserved for releases.
4. Do not merge a Dependabot PR while required validation is pending or while a local replacement would overwrite a project patch. Update a local fork deliberately and document its provenance instead.

## After opening a pull request

1. After every push, open the Actions page and inspect the run for the exact commit. Wait for both GitHub Actions jobs to finish. A local quality pass is not a CI result.
2. If a job fails, inspect its logs, classify the failure, make a focused fix with a new audit record, push again, and repeat. Do not declare the change complete while the exact pushed commit is pending or failing.
3. Confirm the pull request template identifies the validation impact.
4. For a focused runtime change, confirm the packs-only report identifies the exact pull request head commit and records the observed login or pack flow. Its `incomplete` result is expected because it does not spawn.
5. Confirm each changed flow is covered by the packs-only capture or focused automated evidence. `not_observed` for the changed flow means the pull request is still awaiting validation.
6. Address review findings with focused commits. Do not hide unrelated refactors in a review fix.
7. If code changes after validation, rebuild and repeat the affected scoped checks. A report for an older commit is not evidence for the new head.
8. Re-run `tools/quality.ps1` after the final change.

A pull request is merge-ready only when scope and provenance are clear, automated checks pass, required live reports match the head revision, review findings are resolved, documentation is current, and no unexplained protocol or decode anomaly remains.

## When a live test fails

Record the result as `fail` or `incomplete` and investigate before changing code. Check the capture, packet definitions, optional fields, packet ordering assumptions, transport, authentication, and whether the server behavior is valid. Do not add a server-specific workaround only to make the gate pass.

The detailed report schema, sensitive-data boundary, and pass criteria are in [`docs/validation.md`](docs/validation.md). Use [`docs/server-targets.md`](docs/server-targets.md) for the active endpoint catalog and server-policy disclaimer. CubeCraft is a release target tested through the normal read-only path. Its public policy may still reject, kick, or ban the connection, and the workflow does not add a separate repeated acknowledgement gate. The release process is separate and documented in [`docs/releasing.md`](docs/releasing.md).

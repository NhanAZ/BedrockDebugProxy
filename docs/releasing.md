# Release workflow

This is the required path from a release candidate commit to an official Bedrock Engineering Suite release. `docs/validation.md` defines the evidence in detail. This file defines the order of operations.

## Maintainer and AI agent handoff

When the maintainer says "I want to release", the AI agent should drive this document rather than returning the whole checklist as homework.

1. The agent audits the commits since the latest release, proposes or confirms the version, checks the working tree, documentation, licenses, provenance, known limitations, CI, and unresolved review findings.
2. The agent runs the automated quality gate and builds the exact stamped candidate.
3. The agent runs the live six-server matrix with the authenticated Go `golem network` client, the approved cached account, and `--decrypt-resource-packs` on every release session. The client completes the offered packs, reaches lobby spawn and closes immediately. It does not move, select lobby forms or items, or enter minigames. Use [server-side player simulation](golem.md) separately for tests on a disposable local server. A retail Minecraft client is not required for release. CubeCraft is included in the matrix without a separate repeated confirmation step. This does not bypass technical gates or allow packet mutation, replay, or anti-cheat evasion.
4. The agent inspects each closed capture, verifies its exact revision, authentication, pack exchange, decryption of every encrypted offered pack, spawn, bidirectional decoded traffic, errors, and artifacts, then generates the sanitized report. The maintainer does not need to run report scripts.
5. After all required sessions, the agent runs the release gate, prepares the checksum and release notes, and reports any exact blocker. A candidate that adds only allowed Markdown documentation after the matrix may use the documented docs-only equivalence with the original validated runtime revision. The reports themselves must not be edited.
6. If the maintainer explicitly requested a release, the version is settled, every gate passes, and signing or GitHub access is available, the agent creates and pushes the tag, publishes the release assets, and verifies the result. It must not publish from an incomplete or mismatched validation set.
7. After verifying the published release, the agent follows the [snapshot handoff](archive-handoff.md) and keeps operator inputs and evidence private.
8. After the release and private handoff are complete, the agent removes local captures and derived decrypted resource-pack artifacts. Sanitized reports and release assets remain available. Raw captures and decrypted third-party content do not.

The remaining sections retain the complete manual procedure so another developer can reproduce and audit what the agent performs.

## 1. Choose the candidate

1. Decide the semantic version, such as `0.1.0`, and set it for the commands below.
2. Confirm the intended release commit is on `main`, all required pull requests are merged, and the working tree is clean.
3. Review user-visible changes, protocol support, known limitations, license notices, and documentation. Do not mix a last-minute refactor or protocol update into release preparation.
4. Review [`CHANGELOG.md`](../CHANGELOG.md). Confirm that `Unreleased` covers every user-visible change since the latest release, then move those entries into a dated version section for the candidate. Keep every version in this one root file. Do not create a separate changelog file for each release. Leave a new empty `Unreleased` section for subsequent work. Use commit audits to verify the summary.
5. Match the version and release date in [CITATION.cff](../CITATION.cff) to the new changelog entry. Check the README compatibility line and verify the archive companion accepts the new producer version.

```powershell
$version = "0.1.0"
git switch main
git pull --ff-only
git status --short
git log -1 --oneline
```

Do not continue if `git status --short` prints anything.

## 2. Run the automated gate

```powershell
.\tools\quality.ps1
$revision = (git rev-parse HEAD).Trim()
.\tools\build.ps1 -Version $version
.\bin\bedrock-engineering-suite.exe version
```

The printed binary commit must equal `$revision`. Keep this exact binary for all six live tests. Do not rebuild from a different commit between servers.

If the candidate can affect the local web viewer, complete the automated and browser checks in [`web-validation.md`](web-validation.md) from this clean revision before starting the six-server matrix. A release candidate with an untested page, missing embedded asset, JavaScript error, or unexplained browser-console error is not ready for publication.

For Windows releases, run `npm ci --prefix internal/viewer/web` and `./tools/build-desktop.ps1 -Version $version -Race -Output bin/release-desktop` in a clean checkout. Use its stamped CLI for the matrix and take both standalone downloads from that directory. Substitute `bin/release-desktop` for `bin` in the remaining binary paths. Keep the exact tested bytes. Package the three programs, LICENSE, THIRD_PARTY_NOTICES.md and the three generated license bundles at the root of `BedrockEngineeringSuite-desktop-windows-x64.zip`. Include only `tools/create-validation-report.ps1` under `tools` for Golem validation. Add the ZIP and its SHA-256 file to the release assets below. Verify every extracted file against its build input. Check the GUI revision with `go version -m`. Run the desktop browser checks with `npm run test:desktop` from the frontend directory.

## 3. Validate the six-server baseline

Use the stamped Go network client for every release session. It authenticates directly to the selected Experience, completes the offered packs, reaches lobby spawn and immediately executes `quit`. The release gate does not require a retail Minecraft client and makes no claim about retail rendering, UI, input, or gameplay.

The first successful device login creates the selected default account cache, so later server runs normally do not require another device code. If the machine has multiple profiles, select the intended account with `bedrock-engineering-suite use NAME` before starting the stamped binary. The Go network client uses that approved cached Microsoft account and does not start a local proxy listener.

Transfer following is enabled by default in `golem network` so server-directed hops needed to finish joining the selected Experience are captured in the same session. For CubeCraft, do not select any minigame. For Enchanted, leave its automatically sent Hub form unanswered and close at spawn.

| Report label | Upstream target | Required live flow |
| --- | --- | --- |
| `The Hive` | `experience:The Hive` | Connect, complete packs, reach lobby spawn, then close immediately |
| `Galaxite` | `experience:Galaxite` | Connect, complete packs, reach lobby spawn, then close immediately |
| `Lifeboat` | `experience:Lifeboat` | Connect, complete packs, reach lobby spawn, then close immediately |
| `Mineville Zeqa` | `experience:Mineville Zeqa` | Connect, complete packs, reach the joined lobby spawn, then close immediately |
| `Enchanted` | `experience:Enchanted [Skyblock]` | Complete Hub packs, reach Hub spawn, close immediately without answering the automatic form |
| `CubeCraft` | `experience:CubeCraft` | Complete lobby packs, reach spawn, close immediately without entering a minigame |

Use the [minimal spawn scenario](decisions/0018-minimal-spawn-release-validation.md) with a single `{"op":"quit"}` operation. Use the selector shown in the matrix and replace only the value after `--server` for each run. The `experience:` selector resolves both Featured and Creator Experiences through Minecraft services. CubeCraft follows the same owner-controlled, read-only path without a separate repeated risk confirmation. Its public policy boundary still applies. Do not add bypass, mutation, replay, or anti-cheat evasion behavior to the release command.

```powershell
.\bin\bedrock-engineering-suite.exe `
    golem network `
    --server "experience:The Hive" `
    --auth device `
    --decrypt-resource-packs `
    --capture .local\validation\the-hive `
    --validation-report validation\local\<REVISION>\the-hive.json `
    --server-label "The Hive" `
    --validation-result pass `
    --timeout 90s `
    --input .local\validation\quit.jsonl
```

Create `.local\validation\quit.jsonl` with this single line.

```jsonl
{"op":"quit"}
```

`golem network` reaches spawn before it reads the scenario input. Do not add a wait or stability operation.

Before or alongside the public matrix, the agent may use `golem --data DIRECTORY` on a disposable local development server to exercise plugin commands, forms, inventories, movement, events, and other server-side behavior. Keep that simulation journal separate from Go network-client captures. The authenticated Go `golem network` sessions are the public-server protocol reports used by the release matrix.

For every server, confirm all of the following before recording `pass`.

1. Device authentication and Experience resolution succeed when applicable.
2. The Golem client completes the join flow, reaches spawn, and closes immediately.
3. No movement, lobby item or form selection, or minigame entry occurs.
4. Client-to-server and server-to-client traffic are present.
5. Decoded packets are present.
6. Offered resource packs complete without an unexplained error.
7. No unexplained decode, protocol, authentication, signaling, or connection error appears.
8. Client closure lets the proxy finish its capture and artifacts, and the verifier succeeds.

If a server cannot be tested, create an `incomplete` report. If an anomaly occurs, create a `fail` report and investigate. Neither result passes the release gate. When a release command encounters an error, the agent must diagnose and correct it. Inspect the earliest divergent event, patch the smallest justified cause, run focused tests, rebuild a new stamped binary, and rerun every affected report. Ask the maintainer only when the next action requires unavailable authority, an ambiguous product decision, or a human-only interaction.

For every offered encrypted pack, the release capture must contain a successful derived decrypted archive and no decryption error. Add `resource_pack_decryption=pass` to the report checks whenever the server offers encrypted packs. A missing content key, unsupported encryption variant, or partial decryption is a release failure, not a reason to accept the encrypted archive as sufficient evidence. The original encrypted archive remains local evidence until cleanup.

For Enchanted, the automatically sent Hub form is captured, but no entry is selected during release validation. The report does not require a form inventory or child-route matrix. Explore child routes separately when collecting the server packs.

The CubeCraft report uses the normal read-only path. Do not ask for a separate repeated rejection, kick, or ban confirmation and do not require `risk_acknowledged` in the report. The readiness command still requires an authenticated session, successful pack decryption, spawn, bidirectional decoded traffic, and verified artifacts. The lack of a separate confirmation is not permission or a policy exception.

## 4. Generate one report per server

Use the exact capture directory printed by the matching run. The following example is for The Hive.

```powershell
.\tools\create-validation-report.ps1 `
    -Binary .\bin\bedrock-engineering-suite.exe `
    -Capture .\captures\<THE-HIVE-SESSION> `
    -Server "The Hive" `
    -Result pass `
    -Check @("cli_session=pass", "authenticated_upstream=pass", "experience_resolution=pass", "resource_pack_decryption=pass") `
    -Output ".\validation\local\$revision\the-hive.json"
```

For the other reports, set `-Server` to one of `Galaxite`, `Lifeboat`, `Mineville Zeqa`, `Enchanted`, and `CubeCraft`. Add `resource_pack_decryption=pass` when encrypted packs were offered. Add a focused manual check when a release specifically changes a flow. Never place raw captures, tokens, addresses, resource-pack keys, private discussions, or third-party assets in a report.

Review each JSON file before using it. Then run the matrix gate.

```powershell
.\tools\check-release-readiness.ps1 -Revision $revision
```

The command must print `pass` for all six servers. This gate verifies report structure, client mode, authentication, spawn and capture evidence, encrypted-pack decryption, and revision matching. It does not replace agent review of local captures. Retail reports use `normal_session=pass`. The required path uses `cli_session=pass` and `authenticated_upstream=pass`.

## 5. Create the release

Before tagging, confirm the candidate revision and validation mode. If product code, tools other than the release checker and validation bundle generator, workflows, configuration, generated files, or another non-approved path changed after testing, start again from step 2. For a docs-only delta, set `$runtimeRevision` to the exact revision whose binary produced the reports and run the equivalence gate. Review the allowlist output explicitly rather than assuming that a documentation commit is safe. Candidate reports and their bundle live under the ignored `validation/local/` directory so they do not change the tested Git tree.

### Release description template

Use this format for every GitHub release. Draft the English body in `validation/local/release-notes.md` so it stays outside the tagged source. Use the reviewed version section of `CHANGELOG.md` and the evidence for this release. Follow the [project punctuation rules](../AGENTS.md#punctuation) in the description and generated validation prose.

Replace every angle-bracket field with verified content. Keep the HTML details and summary tags. Use the actual GitHub heading anchor and the preceding published tag. Write a one-sentence overview and two to four short highlights about what users can do or what changed. Keep failures, retries and material limitations visible in Validation.

````markdown
# Bedrock Engineering Suite v<version>

[Changelog](https://github.com/NhanAZ/BedrockEngineeringSuite/blob/v<version>/CHANGELOG.md#<version-anchor>) | [Changes since v<previous>](https://github.com/NhanAZ/BedrockEngineeringSuite/compare/v<previous>...v<version>)

**Minecraft Bedrock <bedrock-version>** · Protocol `<protocol-id>` · Windows x64

<Overview sentence>

## Highlights

- <User-facing change>
- <User-facing change>

## Validation

<Describe the client, server results, pack handling and session boundary.>

<State limitations and any failed or repeated checks.>

## Windows downloads

- Desktop app and both CLI programs | [Portable ZIP](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/BedrockEngineeringSuite-desktop-windows-x64.zip) | [SHA-256](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/BedrockEngineeringSuite-desktop-windows-x64.zip.sha256)
- Proxy, viewer, and Golem MCP | [`bedrock-engineering-suite.exe`](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/bedrock-engineering-suite.exe) | [SHA-256](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/bedrock-engineering-suite.exe.sha256)
- Pack import and collection | [`bedrock-pack-archive.exe`](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/bedrock-pack-archive.exe) | [SHA-256](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/bedrock-pack-archive.exe.sha256)

Extract the entire ZIP to a trusted folder and open `BedrockEngineeringSuite.exe`. The desktop app requires the Microsoft Edge WebView2 Runtime. Golem validation reports also require PowerShell 7 and the included `tools` directory. See the [desktop guide](https://github.com/NhanAZ/BedrockEngineeringSuite/blob/v<version>/docs/desktop.md).

The release includes a machine-readable [`validation.json`](https://github.com/NhanAZ/BedrockEngineeringSuite/releases/download/v<version>/validation.json) bundle with the sanitized per-server reports. Keep captures, credentials, and extracted packs private.

<details>
<summary>Test coverage, build revisions, and SHA-256</summary>

<Name the tested servers and distinguish protocol sessions from retail observations.>

<Summarize automated checks, link the verified CI run and explain any inherited live evidence.>

| Revision | Commit |
| --- | --- |
| Release tag | `<tag-commit>` |
| Windows builds | `<build-commit>` |
| Live tests | `<tested-revision>` |

**BedrockEngineeringSuite-desktop-windows-x64.zip**

```text
<desktop-zip-sha256>
```

**bedrock-engineering-suite.exe**

```text
<proxy-sha256>
```

**bedrock-pack-archive.exe**

```text
<archive-sha256>
```

</details>
````

Check the compatibility line against the stamped binary. Read each executable's build revision with `go version -m` and compare it with the tag commit and each report's `tested_revision`. Use full commit IDs. Combine rows only when the revisions match. Split the builds if they differ. For documentation-only equivalence, identify the tested runtime and explain why its reports apply.

Use the exact asset filenames and one lowercase 64-digit SHA-256 per binary. Match each digest to its checksum file. Preview the rendered Markdown before publication. Check headings, links, the expanded table, the report bundle and the absence of template fields or private data. Never copy counts, revisions or compatibility claims from a previous release.

### Tag and publish

```powershell
$revision = (git rev-parse HEAD).Trim()
$runtimeRevision = "<validated-runtime-40-character-commit>"
if ($revision -eq $runtimeRevision) {
    .\tools\check-release-readiness.ps1 -Revision $revision
} else {
    .\tools\check-release-readiness.ps1 -Revision $revision -ValidatedRevision $runtimeRevision
}
git status --short
git tag -s "v$version" $revision -m "Bedrock Engineering Suite v$version"
git push origin "v$version"
```

Use a signed annotated tag when signing is configured. If it is not configured, stop and make an explicit maintainer decision before using an unsigned annotated tag.

Use the companion from the same clean desktop build. Run its [stamped producer checks](../cmd/bedrock-pack-archive/README.md#compatibility-checks). Include both Windows executables and a SHA-256 file per binary. Verify the dependency license inventory covers both. For the proxy, create a checksum and third-party license bundle, then create the GitHub release from that exact tag. In docs-only mode, the sanitized reports come from `$validationRevision` and the notes must state that live evidence was inherited from `$runtimeRevision`. Do not describe the candidate binary as having been run in those sessions. Include concise release notes, the supported Bedrock and protocol version, important limitations, automated check status, the six-server validation result, the candidate binary and checksum, the project license and notices, the generated dependency license bundle, and one `validation.json` asset containing every sanitized per-server report. Do not attach raw captures or captured third-party content.

```powershell
$binary = (Resolve-Path .\bin\release-desktop\bedrock-engineering-suite.exe).Path
$desktop = (Resolve-Path .\bin\release-desktop\BedrockEngineeringSuite-desktop-windows-x64.zip).Path
$checksumFile = "$binary.sha256"
$hashLine = "{0}  {1}" -f `
    ((Get-FileHash -Algorithm SHA256 -LiteralPath $binary).Hash.ToLowerInvariant()), `
    (Split-Path -Leaf $binary)
[System.IO.File]::WriteAllText($checksumFile, $hashLine, [System.Text.Encoding]::ASCII)
$validationRevision = if ($revision -eq $runtimeRevision) { $revision } else { $runtimeRevision }
$licenseBundle = ".\validation\local\$validationRevision\THIRD_PARTY_LICENSES.txt"
.\tools\collect-third-party-licenses.ps1 -Output $licenseBundle
$validationReportDirectory = ".\validation\local\$validationRevision"
$validationBundle = Join-Path $validationReportDirectory "validation.json"
.\tools\create-validation-bundle.ps1 `
    -ReleaseTag "v$version" `
    -ReportsDirectory $validationReportDirectory `
    -Output $validationBundle
$companion = (Resolve-Path .\bin\release-desktop\bedrock-pack-archive.exe).Path
$companionHash = (Get-FileHash -Algorithm SHA256 -LiteralPath $companion).Hash.ToLowerInvariant()
[System.IO.File]::WriteAllText("$companion.sha256", "$companionHash  bedrock-pack-archive.exe", [System.Text.Encoding]::ASCII)
$releaseAssets = @(
    $desktop
    "$desktop.sha256"
    $companion
    "$companion.sha256"
    $binary
    $checksumFile
    (Resolve-Path .\LICENSE).Path
    (Resolve-Path .\THIRD_PARTY_NOTICES.md).Path
    (Resolve-Path $licenseBundle).Path
    (Resolve-Path $validationBundle).Path
)
gh release create "v$version" `
    @releaseAssets `
    --repo NhanAZ/BedrockEngineeringSuite `
    --title "Bedrock Engineering Suite v$version" `
    --notes-file .\validation\local\release-notes.md
```

The release notes file must be reviewed and must not contain credentials, server addresses that are meant to remain private, captured payloads, or claims that live validation proves universal compatibility.

## 6. Verify the published release

1. Confirm the GitHub release points to the intended tag and commit.
2. Download the published binary or build from the tag and run `version`.
3. Compare the published body from `gh release view "v$version" --repo NhanAZ/BedrockEngineeringSuite --json body --jq .body` with the reviewed Markdown, allowing only line-ending differences. Inspect the rendered page and expand the technical details.
4. Follow the changelog, comparison, CI and download links. Confirm both downloaded executables match the published SHA-256 values and checksum files. Download and parse `validation.json`, confirm its release tag and report count, and verify every report retains its server, result and tested revision. Verify the license assets.
5. Confirm the README quick start matches the released CLI.
6. Record any external outage, known limitation, or pending compatibility investigation in the release notes instead of silently omitting it.

A release is not complete until the published tag, binary metadata, reports, release notes, private handoff, and cleanup identify the candidate revision and, when docs-only equivalence is used, the separately stated validated runtime revision.

## 7. Verify the snapshot handoff

Follow the [snapshot handoff](archive-handoff.md) after verifying the release and assets. Reconcile the approved inputs, collection coverage, private storage and retained evidence. A successful release matrix only covers lobby spawn. Any additional collection or upload needs its own authorization.

Keep private details outside release notes, public reports, logs and chat. Record a public-safe completion summary. If required inputs, access or verification are unavailable, mark the handoff pending and preserve the affected artifacts. The published release remains available.

## 8. Clean local release artifacts

After the published release and private handoff are verified, remove local raw captures and derived decrypted resource-pack artifacts. Keep sanitized reports under `validation/local/<REVISION>/`, the release assets, Git history, and public-safe audit records. Do not remove a capture before any required private archive or release asset has been independently verified.

Use explicit paths and inspect the resolved targets before deletion:

```powershell
$projectRoot = (Resolve-Path .).Path
$captureRoot = (Resolve-Path (Join-Path $projectRoot "captures")).Path
if ([IO.Path]::GetFullPath($captureRoot) -ne [IO.Path]::Combine($projectRoot, "captures")) {
    throw "Refusing to clean the unexpected capture path $captureRoot."
}
Remove-Item -LiteralPath $captureRoot -Recurse -Force

$tempRoot = [IO.Path]::GetTempPath()
Get-ChildItem -LiteralPath $tempRoot -File -Filter "bedrock-engineering-suite-decrypted-pack-*.mcpack" |
    ForEach-Object { Remove-Item -LiteralPath $_.FullName -Force }
```

The second cleanup removes only stale temporary files created by the documented decryption path. If a process is still running, stop it and rerun cleanup. Never delete the entire temporary directory or the ignored `validation/local/` directory.

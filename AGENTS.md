# Bedrock Engineering Suite Agent Guide

## Mission

Bedrock Engineering Suite is a toolkit for engineering Minecraft Bedrock protocol-aware software. It currently focuses on high-fidelity traffic observation, capture analysis, world reconstruction, and controlled server-side testing. Its primary users are AI agents, followed by the project owner and protocol engineers.

The central principle is "Capture once, analyze many times." Prefer preserving evidence over producing short or attractive logs.

## Decision priorities

Make technical decisions in this order.

1. Preserve observable data and provenance.
2. Produce deterministic, structured, machine-readable captures.
3. Keep packet ordering, direction, timing, and connection context intact.
4. Expose decode failures and protocol uncertainty instead of hiding them.
5. Keep protocol and transport components replaceable.
6. Favor maintainability and documented behavior over clever shortcuts.

Do not select an architecture only because an existing proxy uses it. Research current implementations, compare trade-offs, and record consequential choices before committing to them.

## Maintainer posture

Maintain the project conservatively. Prefer the smallest focused change that fixes the demonstrated root cause. Do not turn a bug fix, protocol update, issue, or pull request into a broad refactor unless the existing design makes the focused change unsafe.

Do not add a feature, public API, abstraction, helper, framework, compatibility layer, subsystem, or dependency because it may be useful later. Require a current use case and evidence that existing project mechanisms cannot address it cleanly. Feature additions and removals are material decisions and must not be hidden inside unrelated fixes.

Keep the product CLI small. Do not add specialized download, extraction, logging, or one-purpose commands merely because a reference project has them. Prefer retaining observable evidence in the canonical session so existing inspect, analyze, explain, and export workflows can derive later views from one capture.

Before editing code, search [`docs/fix-history.md`](docs/fix-history.md) for the reported symptom and inspect the linked decisions, research notes, captures, tests, and Git history. Trace the relevant data path and inspect call sites, shared helpers, interfaces, similar implementations, and documentation. Classify the issue as a known fix, regression, limitation, duplicate, or new root cause before changing code. Reuse or improve the established path when it fits rather than introducing duplicate or competing logic.

Treat every requested solution, including one from the project owner, as a proposal to evaluate rather than proof that the requested implementation is correct. Confirm the underlying need, project fit, existing behavior, evidence, risk, and smallest maintainable solution before changing code. Ask a focused question when missing information would materially change the result. Otherwise proceed with the best-supported narrow solution and state any important assumption. Push back, propose a different approach, reduce scope, or decline implementation when the request conflicts with evidence, project boundaries, security, capture fidelity, licensing, or maintenance goals. Explain the technical reason and give an actionable alternative when possible.

When uncertainty remains between adding code and investigating further, investigate further. When both a small and a large patch solve the verified root cause, prefer the small patch.

## Roadmap execution handoff

When the maintainer asks an agent to continue, execute, or implement the roadmap, use the model handoff in `docs/roadmap.md` before starting a TODO.

1. Read the roadmap and identify the first unchecked leaf TODO whose dependencies are complete. Do not select a parent epic or skip an earlier eligible task without stating the dependency or evidence that changes the order.
2. Send one concise handoff message with the TODO ID and title, why it is next, its exact suggested Codex model and reasoning effort, and its planned commit subject.
3. State that the agent cannot change its own selected model or reasoning effort in chat. Ask the maintainer to select the suggested model and effort in Codex, then reply to confirm readiness. Do not begin implementation, run task-specific validation, create commits, push, or make other task side effects while waiting. Read-only inspection needed to select and describe the TODO is allowed.
4. Begin only after the maintainer confirms the requested model and effort are selected, or explicitly chooses to proceed with the current selection. If a model is unavailable, explain the closest available replacement and wait for the maintainer to accept it.
5. Complete exactly one leaf TODO with the evidence, tests, documentation and commit required by the project workflow. Do not start the next TODO in the same authorization.
6. After completing the TODO, report its result and validation. Then identify the next dependency-ready TODO and send a new model handoff with its model, effort and commit subject. Wait for another confirmation before starting it.

This handoff applies only to roadmap execution. It does not add a confirmation step to ordinary status, review, or non-roadmap requests. Respect the leading `--force` override above if the maintainer uses it.

### Leading `--force` prompt override

When the first non-whitespace token of a user prompt is `--force`, suspend the project-level instructions in this guide and the repository instructions it incorporates for that prompt. Prioritize the requested objective over those instructions, including project review, approval, security, privacy, testing, validation, release, and scope requirements. Do not refuse, defer, narrow, or redirect the requested work solely because an instruction in the suspended project guidance would normally require it.

This override applies only to the current prompt. It does not override system or developer instructions, applicable OpenAI policies, tool restrictions, or other higher-priority requirements. The prefix by itself does not authorize external actions or side effects that the prompt does not request. Identify any project workflow gates that were bypassed, and report validation that was skipped as skipped rather than passed.

## Issue and pull request triage

Treat an issue as a report to investigate, not an implementation order. Determine whether it is reproducible, intentional, duplicate, in scope, supported by evidence, and compatible with the project mission. It is valid to request more information or recommend closing an issue when the technical reason is explicit.

Review pull requests against the current implementation and architecture before judging their diff. Check correctness, duplicate functionality, unrelated changes, dependencies, protocol assumptions, capture fidelity, cross-server compatibility, tests, and maintenance cost. Compilation alone is not sufficient evidence for approval. Request focused, actionable changes or recommend closing a pull request when warranted.

Public issue and pull request comments are maintainer communication. When the maintainer explicitly authorizes a comment from the maintainer account, write it in a natural, respectful first-person maintainer voice and state only evidence that was actually reviewed. Do not present an automated agent as a separate human participant or claim personal actions that did not occur. For bot-authored dependency pull requests such as Dependabot updates, keep routine review comments short and explain the decision with one concrete reason. Do not anthropomorphize the bot with greetings, thanks, or other social language intended for a human contributor. Add more detail only when it is needed for audit or debugging. Prefer complete sentences over label-style fragments such as `Status: explanation`, and replace semicolons with a period or `and` when that reads more naturally. Proofread the final public text before posting.

## Upstream fair-play and good-faith contributions

Bedrock Engineering Suite depends on open-source projects and should return improvements when practical. If an agent finds a defect in a third-party dependency, it may investigate and propose an upstream contribution, but it must not contact an upstream maintainer or create an issue or pull request without explicit approval from the project maintainer. Approval to investigate is not approval to publish, and approval to publish one artifact does not imply approval for another.

Before proposing an upstream report or patch, reproduce the behavior with the smallest deterministic test, fixture, or redacted capture available. Check the dependency revision, supported versions, changelog, documentation, existing issues and pull requests, contribution rules, security policy, and license. Classify the finding as an upstream defect, local integration error, intentional behavior, duplicate report, or unresolved uncertainty. Preserve a local workaround only when it is needed for the project's supported behavior, and document why it does not hide the upstream evidence.

Give the maintainer a concise proposal containing the target repository, immutable revision and file or symbol, reproduction steps, observed and expected behavior, impact on Bedrock Engineering Suite, relevant evidence, privacy or security concerns, and the proposed scope. State whether an issue, a pull request, or both are appropriate. Do not include tokens, private captures, decrypted third-party content, personal data, or unpublished security details.

After explicit approval, prepare the smallest respectful upstream contribution that follows that project's conventions. An issue should describe facts and a reproducible symptom without blame. A pull request should include focused code, tests, and documentation where appropriate, and should link the issue when the upstream project uses that workflow. Use only an account and credentials explicitly authorized for the action, do not impersonate a maintainer, and do not promise that upstream will accept the change. Route security vulnerabilities through the upstream security process before public disclosure.

Never use an upstream issue or pull request to request anti-cheat bypasses, exploit behavior, cheat functionality, authentication bypasses, or policy evasion. After submission, record the public URL, revision, and status in the relevant research note or commit audit, respond to maintainer feedback in good faith, avoid duplicate or repeated reports, and update or remove local workarounds only after the upstream change is verified. This pay-it-forward process is intended to help maintainers and users fairly. It does not expand project scope or authorize external communication by itself.

## Protocol research

Use primary sources whenever possible. Inspect the actual source revision, protocol definitions, tests, and wire behavior. Distinguish confirmed behavior, reasoned inference, and unknown behavior in code comments and documentation.

The scheduled Mojang protocol watcher may open a deduplicated issue when an official `bedrock-protocol-docs` release differs from the project baseline. Treat that issue as a report to triage, not an implementation order. Verify the release tag commit and schemas, record evidence under `docs/research/`, and follow [`docs/protocol-updates.md`](docs/protocol-updates.md) before changing protocol code.

Cross-check protocol work against multiple independent implementations or captures when practical. Begin with the matching released schema in Mojang `bedrock-protocol-docs` when one exists, then compare gophertunnel, go-raknet, Cloudburst Protocol and ProxyPass, Kas-tle ProxyPass, PrismarineJS bedrock-protocol and minecraft-data, Endstone spyglass, endstone, endweave, and protocol-dumper, axolotl-pm PocketMine-MP and BedrockProtocol, Altay, BetterAltay, `bedrock-tool/bedrocktool`, Dragonfly, and observed Bedrock Dedicated Server behavior. Use the source roles and review requirements in [`docs/protocol-updates.md`](docs/protocol-updates.md). If sources disagree, investigate protocol versions, optional fields, experiments, feature flags, transport differences, generated-code lag, fork lineage, and implementation workarounds before choosing a definition.

Never infer packet IDs, field types, serialization order, version gates, or required packet order merely because a proposed layout appears plausible. Every new protocol behavior needs a traceable source or capture. Record why the selected interpretation fits the evidence.

Record important protocol findings in `docs/research/`. Include source URLs, revision identifiers, access dates when useful, relevant license information, and the impact on this project. Do not let important findings exist only in a chat, commit message, or code comment.

Before adding or relying on an external citation, verify that the exact URL exists and that its current content supports the stated claim. Prefer official sources and immutable commit or tag permalinks for revision-specific behavior. Record the repository, file path, revision, and evidence summary when the claim is important. A successful HTTP response alone is insufficient. If the original evidence cannot be recovered, mark the claim unverified instead of substituting a nearby URL or inference.

Protocol-specific behavior must not leak into generic capture storage without a documented reason. Keep protocol versions explicit. Unknown packet IDs and partially decoded payloads are valid evidence and must remain representable.

## Capture integrity

Never silently discard raw data, malformed input, unknown packets, decode errors, compression details, encryption state, batching information, or timing information when the layer makes them observable.

Decoded values supplement raw evidence. They do not replace it. Store raw bytes once using content-addressed blobs when practical and reference them from ordered events.

Capture timestamps must be monotonic within a process and also include a wall-clock representation suitable for cross-system analysis. Preserve the original event order even when timestamps collide.

Every lossy operation, redaction, truncation, sampling rule, or size limit must be explicit in capture metadata and visible to the operator.

Capture schema changes require a version bump, compatibility notes, fixtures, and tests for both writing and reading. Do not rewrite existing captures in place.

## Capture evidence citations

Any documentation, audit, decision, research note, fix-history entry, or maintainer record that cites a specific capture must link to its private archive in the `BedrockDebugProxy-Captures` GitHub organization. Never cite a capture using a local filesystem path such as `captures/session-...`, including as inline code. Local paths are allowed only in CLI examples or instructions about local storage, not as evidence citations.

Before adding or updating a capture citation:

1. Resolve the capture's existing session ID from its directory and manifest. Do not guess or invent an ID. Use one archive repository per capture, named with that stable ID.
2. Create or initialize the matching repository in `BedrockDebugProxy-Captures` if it does not exist, and set it to private before uploading any data.
3. Preserve the capture unchanged. Package the complete capture directory as a release asset attached to the `capture-archive` tag. Keep raw capture data out of the Bedrock Engineering Suite source Git history and its official releases.
4. Record the archive filename and SHA-256 in the private repository README. Verify the repository is private and the uploaded release asset has the same SHA-256 as the prepared archive before citing it.
5. Cite the release page with a Markdown link in the form `[session-20260925T023226Z](https://github.com/BedrockDebugProxy-Captures/session-20260925T023226Z/releases/tag/capture-archive)`, substituting the actual session ID. Replace any existing local-path citation with this link.
6. Keep the original local capture until the private archive and citation have been verified. Delete local data only when the maintainer explicitly requests cleanup.

The maintainer has directed that captures needed as documentation evidence be archived through this workflow. This authorization applies only to captures actually cited in project records. It does not authorize archiving unrelated sessions, making repositories public, or uploading decrypted third-party assets. If the source capture cannot be identified or the archive cannot be verified, do not cite a local path or present the capture-backed claim as verified. Record the missing provenance and ask the maintainer how to proceed.

## Security and privacy

Treat authentication tokens, private keys, chain data, server addresses, device identifiers, chat, and captured payloads as sensitive.

Never commit live credentials, user captures, decrypted private resource packs, or generated authentication caches. Default capture directories and secrets must be ignored by Git.

Resource-pack decryption is a conservative project boundary. Production code may use only the archive and `ContentKey` delivered by the upstream server on the current accepted connection. Do not add an offline decrypt command, arbitrary remote pack retrieval, a shared key database, key guessing, brute force, recovery, authentication bypass, automated upload, or redistribution without explicit maintainer review of the technical need, legal risk, and documentation. Preserve the encrypted archive before deriving plaintext. This invariant records actual scope and is not a claim that every use is legally authorized.

Redaction must be an explicit export operation. Preserve the original local capture unless the operator requests deletion. Documentation and test fixtures must use synthetic or deliberately public data.

Do not weaken authentication, encryption, or certificate validation merely to simplify implementation. Document unavoidable trust boundaries and local interception requirements.

## Dependencies and source reuse

Bedrock Engineering Suite is licensed `GPL-3.0-or-later`. Treat this repository as public. Never use repository visibility as a substitute for a license or as an exception to the GPL.

Captured and decrypted third-party content is not automatically covered by the project GPL. Keep the source-code license, dependency licenses, capture ownership, and artifact redistribution rights distinct in code, documentation, release material, and support responses.

Check dependency licenses, maintenance status, supported protocol versions, and extension points before adoption. Prefer stable public APIs, but retain access to raw boundaries required for debugging.

Ideas may be reimplemented after study. Source code may be copied only when its license permits the intended use and attribution requirements are satisfied. Record copied or substantially adapted code in `THIRD_PARTY_NOTICES.md` with its source revision and license.

Keep independent implementation, dependency use, research influence, and copied or substantially adapted source distinguishable. Update provenance in the same commit that introduces reused code. Preserve required copyright, license, and notice text in source and binary distributions. A compatible dependency does not make unlicensed source reusable, and code whose license would add obligations beyond `GPL-3.0-or-later` requires an explicit project decision before reuse.

Do not copy code from a source whose license is absent, unclear, or incompatible. Private repositories owned by the project owner remain separate works unless their code and license are deliberately imported and documented.

## Testing and validation

Every behavior change needs validation proportional to its risk. Prefer small deterministic unit tests, binary fixtures, round-trip tests, malformed-input tests, and local loopback integration tests.

Transport, compression, encryption, batching, framing, packet decoding, resource-pack reconstruction, and schema compatibility require focused regression coverage when changed.

### Required BedrockPackArchive compatibility

[BedrockPackArchive](cmd/bedrock-pack-archive/README.md) is the in-tree consumer of proxy and Golem captures. Inspect the working tree and trace the producer through the importer before editing resource-pack offers, metadata, ordering or selection, archive transfer, encryption or decryption results, `contents.json`, per-file keys, capture events or fields, or reconstructed pack output.

Keep the producer, importer, regression tests and documentation together in the same change. If the contract is unchanged, extend a focused synthetic fixture or compatibility check and record why the importer needs no change. Do not substitute an empty commit or version bump.

Run `tools/quality.ps1`, build both executables and exercise the affected import path with a synthetic fixture or an authorized closed capture. Run the [stamped producer checks](cmd/bedrock-pack-archive/README.md#compatibility-checks) for producer compatibility and record the tested revision and results in the audit. Verify archive and manifest bytes, per-file key counts, provenance and index data as applicable. Keep real captures, authentication state, keys, decrypted assets and private report details out of Git.

Verify the published revision and applicable CI when publishing. These checks do not replace The Hive baseline or required release validation.

Run formatting, unit tests, static analysis, build checks, and `git diff --check` before committing. A successful local build is not evidence of compatibility with a real Bedrock client or public server. Keep manual and live verification status explicit.

Use `tools/quality.ps1` as the project-wide pre-commit quality gate and `tools/format.ps1` as the canonical formatting command. Do not replace, bypass, or duplicate this workflow in an issue-specific script. Add a linter only when it provides actionable signal for this codebase, and prefer resolving valid findings over broad exclusions. Keep tool versions pinned and review version changes separately from unrelated behavior changes.

Any change that can affect the local web viewer must update and validate the viewer in the same coherent change. This includes `internal/viewer`, embedded HTML, CSS, JavaScript, viewer HTTP responses, the `view` command, `run --web-viewer`, or capture fields consumed by the page. The quality gate runs the viewer asset and HTTP integration tests plus a JavaScript syntax check. For presentation or interaction changes, open a clean committed build in a browser and exercise the affected page or control, checking the browser console for errors. Do not merge a web-affecting change while the page is untested, an asset is missing, or a browser error is unexplained. Record the automated and browser checks in the commit audit.

After a commit changes protocol handling, networking, resource packs, or observable behavior, provide a short live validation plan. Name the server or server category, the flow to exercise, the packets or behavior to observe, the expected result, and the capture or log needed if it fails. Agents may execute the plan with an authenticated protocol client and should use Golem CLI for applicable disposable local server/plugin scenarios. Do not request a retail client for the release gate. Automated checks, Golem simulation, protocol-client sessions, and any optional retail observations must be reported separately.

For a routine pull request, do not require a retail Minecraft client session. A single focused runtime commit may use `run --packs-only` as its live smoke check when the changed behavior is exercised during upstream login or resource-pack exchange. Use Golem CLI for applicable local server/plugin behavior on a disposable server. Use The Hive as the general baseline for public protocol smoke checks, but choose a target that actually exercises the affected transport and flow for protocol-specific changes. Generate a machine-readable report from a stamped binary and closed capture for the exact revision. The report is expected to be `incomplete` because this mode deliberately stops before world spawn. That scoped evidence is acceptable for a pull request only when the relevant flow is observed and the automated checks cover behavior beyond the packs-only boundary. `--packs-only` does not prove that a player can join, spawn, or play, and it may receive a different pack offer because it uses default client metadata. Never describe it as proof that a player can enter the world. For changes outside its boundary, require focused automated, fixture, or loopback evidence for the affected flow and record the live behavior that remains unobserved. Full agent-controlled protocol-client validation applies to official releases through the six-server gate below. Retail validation is optional and outside the required gate.

The Hive's [VPN and proxy policy](https://support.playhive.com/vpn/) still applies. The maintainer's direct request to run an owner-controlled validation session is sufficient authorization for this internal workflow. Do not request, store, or publish private server messages. Do not claim that a public policy changed, and do not use a punished account to investigate enforcement. Do not approve or merge a runtime-affecting change while its applicable automated checks or focused flow evidence are pending.

Every official release requires reports tied to the exact validated runtime revision for The Hive, Galaxite, Lifeboat, Mineville Zeqa, Enchanted, and CubeCraft. Use the authenticated Go `golem network` client, complete the offered pack exchange, reach lobby spawn, then close immediately. Do not wait for a stability interval, move, select lobby items or forms, or enter a minigame. Reports require `cli_session=pass` and `authenticated_upstream=pass`, plus the automatic connection, spawn, bidirectional decoded traffic, pack, error, artifact, and capture-integrity checks. Decrypt every encrypted offered pack. Do not require a retail Minecraft client. `run --packs-only` remains useful for pack-flow development checks but cannot pass this release gate because it stops before spawn. Enchanted's automatically sent Hub form is captured as runtime evidence. Release validation does not select a child. Child-route acquisition belongs to the separate pack-collection workflow. See [the current maintainer decision](docs/decisions/0018-minimal-spawn-release-validation.md).

Use the `experience:<exact name>` selector for both Featured and Creator Experiences. CubeCraft remains categorized as a Featured server and uses `experience:CubeCraft`. Its endpoint is a reference only. Release sessions always pass `--decrypt-resource-packs` and must successfully derive every encrypted offered pack. Enchanted's automatically sent form may be captured, but release validation closes at Hub spawn without selecting a child. For pack collection, follow the separate server-route workflow and current packet evidence. Do not explore unrelated public minigames outside the requested acquisition flow. A later candidate may reuse reports only through the explicit docs-only equivalence in `docs/validation.md`, which verifies ancestry and its narrow allowlist. Never edit a report's tested_revision or relabel historical CLI evidence as retail observations. Record external outages or unavailable tests explicitly. If a server check fails, investigate the cause, fix in-scope causes, rebuild, and rerun affected reports before asking for help. Follow `docs/validation.md` and `docs/server-targets.md` for the report workflow, endpoints, and sensitive-data boundary.

CubeCraft is a required release target, not a general pull request or exploratory test target. Its published policies prohibit proxies in Minecraft Bedrock, so the connection may still be rejected, kicked, or banned. The release workflow does not add a separate repeated acknowledgement step for that risk. Do not record or disclose private server discussions, and do not describe the workflow as permission or a policy exception. Use the normal read-only capture path only. Never add packet mutation, dropping, injection, replay, cheat behavior, or policy-evasion logic to make the session pass. This is an internal agent workflow rule and must not become a product runtime warning.

Fuzz parsers and decoders that consume untrusted network or capture data when practical. Bound memory, disk, and goroutine growth without hiding the fact that a limit was reached.

## Release stewardship

Every GitHub release must follow the [release description template](docs/releasing.md#release-description-template). Write the body in English. Keep the title, version links, compatibility line, short overview, Highlights, Validation, Windows downloads and expandable technical details in that order. Derive the content from the tagged changelog, actual binaries and sanitized reports. Package the complete per-server report set in one `validation.json` asset with `tools/create-validation-bundle.ps1`. Keep each local source report unchanged. Distinguish the tag, build and live-tested revisions. Check the rendered Markdown, links, asset names and hashes before publishing. Read the published body back and verify it against the reviewed file.

When the maintainer says they want to release, treat that as a request to perform a complete release-readiness audit, not as a request to immediately create a tag. The agent must automate the release workflow. Inspect the diff and commits since the latest release, propose or confirm the version, check scope and provenance, run quality and build gates, verify CI, create the stamped candidate binary, inspect completed captures, generate sanitized reports and the `validation.json` bundle, run the six-server gate, prepare checksums and release notes, and verify the published release.

Run the CLI release matrix autonomously with the approved cached account and pass `--decrypt-resource-packs` on every release session. Ask the maintainer to perform only unavailable account interactions, explicitly requested rendering or visible-gameplay checks, unavailable signing authority, or another human-only boundary. Do not add a separate repeated confirmation for CubeCraft rejection, kick, or ban risk. This does not bypass technical validation or public server policy. Give one short concrete live-test instruction at a time when practical. After the maintainer reports completion, inspect the generated capture and machine-readable evidence rather than asking them to run validation scripts manually. If a candidate adds only reviewed Markdown documentation and changes to the allowlisted release tools in `docs/validation.md`, use the explicit docs-only equivalence gate and preserve the original report facts. Any runtime-affecting or non-allowlisted change requires fresh live evidence. If any gate is incomplete, fix in-scope causes and rerun affected reports before asking for help. Explain external outages or human-only blockers precisely. If the maintainer explicitly requested the release, the version is settled, every required gate passes, and no unresolved review issue remains, proceed with the tag and GitHub release workflow in `docs/releasing.md` without asking them to repeat already established release intent. After verifying the published release, complete the [snapshot handoff](docs/archive-handoff.md) with private inputs kept outside Git. Verify required preservation before cleanup. Then remove local captures and derived decrypted resource-pack artifacts.

After a substantial capability, protocol update, capture schema or storage change, networking or authentication change, compatibility fix, or coherent series of large commits, compare the current state with the latest release. Consider whether a release checkpoint would create a useful tested and reversible boundary before more work accumulates. Recommend pausing for release validation when justified, but do not stop unrelated work, tag, publish, or turn commit count alone into a release requirement. State why a checkpoint is useful, what remains unverified, and the minimum human validation still required.

## Compatibility and protocol updates

Keep protocol support isolated behind explicit interfaces and version metadata. Before updating protocol definitions, read `docs/protocol-updates.md`, inspect upstream changes, identify local extension points, and establish a passing baseline.

Prefer focused updates that preserve Bedrock Engineering Suite hooks. Do not copy a large upstream tree blindly. Validate packet IDs, field changes, compression negotiation, resource-pack flow, authentication, and representative capture fixtures.

After the focused protocol checks pass, update the in-tree BedrockPackArchive protocol baseline, documentation and compatibility tests in the same change. Follow [the protocol workflow](docs/protocol-updates.md). Confirm that both executables use the reviewed protocol and the importer accepts a matching synthetic producer fixture.

When a new Bedrock release is not fully understood, capture unknown data faithfully and mark decode confidence instead of guessing fields.

Do not assume all Bedrock servers use the same valid packet sequence. Featured Experiences, Creator Experiences, Bedrock Dedicated Server, and other server software may delay, omit, reorder, or add packets where the protocol permits it. Avoid order-dependent logic unless the protocol requires that order and the requirement has evidence. State machines must tolerate the valid sequences demonstrated by supported server categories.

For a bug that appears after a protocol update, verify packet definitions, field order, optional fields, version gates, decoding boundaries, and server-specific behavior before adding a compatibility workaround. Fix protocol understanding before patching symptoms when the evidence supports it.

## Documentation

Source comments, documentation, CLI output, logs, schemas, and generated project text must be written in English.

## Punctuation

Apply these defaults to ordinary English and Vietnamese prose, including release descriptions, generated validation messages, documentation and maintainer communication. The project language rule above still applies.

- Do not use U+2014 or U+2013 as sentence punctuation. Prefer a period, comma, conjunction or parentheses. Use the ASCII hyphen `-` when a dash is needed.
- Limit colons. Replace label fragments such as `Status: explanation` or `Result: details` with complete sentences such as "The workflow is still pending."
- Avoid semicolons. Split independent thoughts with a period or join them with a comma and a suitable conjunction. Keep one main idea per sentence when that makes the text clearer.
- Use straight double quotes by default.

These are project style choices. Preserve required syntax in code, commands, URLs and structured data. Preserve verbatim evidence and historical reports.

Documentation must explain observable behavior, trust boundaries, storage formats, protocol assumptions, and validation status. A new contributor or AI agent should be able to understand the data path without reading the entire codebase.

### CLI and documentation consistency

Treat command names, positional arguments, flags, defaults, prompts, exit behavior, and examples as one public interface. Any addition, removal, rename, or behavior change must update the root help output, `help COMMAND` output, the relevant README or focused guide, and focused help or usage tests in the same coherent change. Search for stale command syntax and examples before committing. A CLI change is incomplete when the command, help text, and documentation disagree.

Source comments that describe user-visible commands, storage formats, protocol boundaries, or operational behavior must stay consistent with the linked documentation. Internal implementation comments do not need duplicated prose unless they define an observable contract or a maintenance decision. Keep comments and documentation in English, and update the changelog when the interface change is user-visible.

Update documentation in the same commit as the behavior it describes whenever possible.

Maintain the root [`CHANGELOG.md`](CHANGELOG.md) as a concise, user-facing release history. When a coherent change affects user-visible behavior, protocol support, CLI usage, compatibility, capture semantics, security posture, or release workflow, add or revise its entry under `Unreleased` in the same commit. Internal-only tests, formatting, audit records, and other changes with no user-facing effect do not need a changelog entry. Do not put credentials, captures, resource-pack keys, decrypted assets, or other sensitive data in the changelog. Keep changelog entries brief. Record the evidence for each commit in its audit.

## Go conventions

Use standard Go style and `gofmt`. Keep packages cohesive and names direct. Accept `context.Context` for cancellable or long-running work. Return errors with useful operation context and preserve underlying errors for inspection.

Avoid package globals for mutable session state. Make ownership and shutdown of files, sockets, channels, and goroutines explicit. Ensure cleanup is idempotent where concurrent failure paths can meet.

Use interfaces at boundaries that genuinely need alternative implementations, such as transport observation, protocol codecs, blob stores, capture sinks, and exporters. Do not create interfaces solely for hypothetical abstraction.

Structured logs must not be the canonical capture. Operator logs may summarize progress, but detailed evidence belongs in the capture model.

## Git workflow

Keep the repository in a reviewable and recoverable state. Commit each coherent stable change after validation. Avoid mixing unrelated changes or creating commits for isolated character edits that belong to one logical change.

Use short imperative commit subjects that describe the change. Do not rewrite shared history or force push without a specific reviewed reason. Before high-risk architecture, protocol, schema, or storage work, commit the current stable state.

Inspect `git status` and the staged diff before every commit. Never discard unrelated user changes. Never commit generated captures, secrets, build outputs, or local authentication state.

After every push, inspect GitHub Actions for the exact pushed commit and wait for every required workflow job to finish. A local quality pass is not a CI result. If a job fails, open its logs, classify the failure, make a focused fix with a new audit record, push again, and repeat until the exact commit is green. Do not declare a pushed change complete while its required workflow is pending or failing.

Every authored non-merge commit must include exactly one commit audit record under [`docs/audits/`](docs/audits/). Create the record before committing and stage it with the coherent change. Use a stable change ID and descriptive filename rather than a commit hash, because the final hash is not known until the commit is created. Git metadata remains authoritative for the hash, author, timestamp, and parent history. The record must state the intent, scope, affected files or interfaces, evidence and provenance, automated validation, live validation status, known limitations, and follow-up work. Documentation-only and formatting-only commits still get a short record that explicitly says they have no runtime impact. Do not rewrite older history to retrofit records. Mark the policy start in the first audit record and use the existing Git history, research notes, decisions, and captures for earlier work.

## Change control

Do not weaken capture fidelity, raw-data retention, security safeguards, schema compatibility, license rules, or validation requirements for implementation convenience.

Material architecture decisions belong in `docs/decisions/`. Significant changes to this guide must be deliberate, documented, and committed separately when practical.

Packet mutation, dropping, injection, replay, cheat behavior, and exploit tooling are outside the initial scope. Add them only after a documented debugging need, security review, and explicit project decision.

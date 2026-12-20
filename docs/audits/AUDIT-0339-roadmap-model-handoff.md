# AUDIT-0339 - Add model handoff for roadmap execution

- Commit subject: `docs: add roadmap model handoff`
- Change type: `documentation`
- Runtime impact: `no`

## Intent

The maintainer wants roadmap work to proceed one TODO at a time after choosing the recommended Codex model and reasoning effort. Agents must present the next eligible TODO and wait for confirmation before implementation. After finishing a TODO, they must present the next handoff and wait again.

## Scope

- `docs/roadmap.md` lists a model and reasoning recommendation for every unchecked leaf TODO. It explains the recommendation levels and adds the one-TODO handoff rule.
- `AGENTS.md` makes the model handoff mandatory for roadmap execution, states that agents cannot switch their own selected model in chat, and requires confirmation before implementation or task side effects.
- The handoff applies to roadmap execution only. Ordinary status, review and non-roadmap requests do not gain a confirmation gate.

## Evidence and validation

The current Codex model list was checked with the available model listing tool. All 113 unchecked leaf TODOs were tagged. No completed TODO was tagged. `git diff --check` passed. No runtime tests were required because the change only updates documentation and agent instructions.

## Limits

The selected model and effort cannot be verified from project files. The agent relies on the maintainer's confirmation after the maintainer changes the Codex selection.

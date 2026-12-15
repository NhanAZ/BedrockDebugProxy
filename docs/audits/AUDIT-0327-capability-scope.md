# AUDIT-0327 - Describe server simulation and shared client workflows

## Intent and scope

The README presented testing a PocketMine-MP plugin as the purpose of GolemAgent. Describe the supported actions first and keep the plugin requirements in the setup guide. The new example inspects two simulated players without a separate gameplay plugin.

Updated the README, command reference, Golem guides, authentication, viewer and pack instructions, contributor and validation guidance, citation abstract and changelog. The CLI changes in `main.go` affect help text only. Updated the corresponding tests and account store comments. No command behavior, authentication policy, packet handling, viewer code, capture format, pack contract or release requirement changed.

## Evidence and provenance

Reviewed the project at `431ed76d873c62a63e131bcd71a90bd377e51b9a` and the CLI consistency entries FIX-0123 and FIX-0124. This was a documentation issue. No external implementation was imported.

- [Interactive control](AUDIT-0216-golem-personalities-interactive-control.md) and the [Axolotl-PM tests](AUDIT-0217-golem-real-plugin-validation.md) distinguish player simulation from an individual plugin test. [The CLI](../../cmd/bedrock-debug-proxy/golem.go) accepts one request, a file or stdin. [MCP](../../cmd/bedrock-debug-proxy/golem_mcp.go) exposes simulation separately from capture queries and network actions.
- [The network client](../../cmd/bedrock-debug-proxy/golem_network.go) reads requests after spawn and shares the selected account with [the proxy](../../cmd/bedrock-debug-proxy/main.go). The proxy checks the local cache age on connection. Account selection alone does not establish identical cache policy.
- [Live viewing](../../internal/viewer/viewer.go) follows the capture format. It can read direct Golem recordings. The network CLI can also request pack decryption with capture enabled. Public release validation remains a separate use of the network client.

## Validation

Ran `tools/format.ps1`, focused help tests, a local CLI build, `tools/quality.ps1 -Race` and `git diff --check`. All passed. Checked root, simulation, network, MCP and account selection help. Checked local Markdown destinations and headings, parsed JSON examples and verified that only the abstract changed in the parsed citation metadata.

Exercised the README request and the six-step simulation example through a temporary synthetic mailbox. Verified request order, arguments, generated IDs and matched responses through `--request`, `--input` and stdin.

## Limitations and follow-up

The mailbox test checks the client contract. It does not establish gameplay outcomes. No PHP server, public server or retail client was started for this change. Check `capabilities` on the installed companion before relying on a specific action. Preserve server names in setup guidance and in records of actual tests.

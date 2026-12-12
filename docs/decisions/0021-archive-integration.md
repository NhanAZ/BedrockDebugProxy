# Maintain the archive command and handoff in BedrockDebugProxy

## Decision

Keep BedrockPackArchive as the second executable in this Go module.
Build it from `cmd/bedrock-pack-archive` with the same pinned transport
and packet libraries as the proxy. Keep existing fetch and archive
invocations working. Use the in-tree capture verifier for standalone
offline imports. Fetch still runs the operator-selected proxy for login,
pack exchange and any permitted decryption. Keep new captures by default.

The two former checkouts had different module pins and required a
particular directory layout. A nested module would leave the consumer
outside the normal test and analysis gate. Adding archive actions to the
proxy CLI would also change its public surface and break existing scripts.
One checkout with two entry points removes the build dependency on a
sibling and keeps the process boundary for authenticated sessions.

## Provenance and privacy

The maintainer authorized the archive code and a sanitized workflow for
GPL-3.0-or-later distribution. Import a reviewed snapshot including the
local MCP compatibility test. Keep historical Git objects, operator
instructions, private mappings, batch inventories and historical releases
outside this source tree. Do not import unrelated tags or rewrite published
history. See [the source review](../research/archive-integration.md).

The public [snapshot handoff](../archive-handoff.md) describes validation
and reporting. It grants no permission to acquire, upload or redistribute
assets. The public source license does not cover captured content.

# Archive integration source review

Reviewed on 2026-12-12. The existing producer and importer already agreed
on schema v1. This was a maintenance and distribution gap. The importer
needed its own checkout, dependency pins and private instructions even
when the producer contract was unchanged.

## Revisions and redistribution

- BedrockDebugProxy `d10917957adcfe0edc9bbf01937dd9e9e1ce8be5` provided
  `internal/capture`, the two producer identities and Golem MCP. The
  [previous paired check](../audits/AUDIT-0287-golem-mcp-validation.md)
  established the synthetic baseline.
- `NhanAZ-Tools/BedrockPackArchive` at local
  `3b7569e8b15338604ef64d6cc900edd4a9df281d` included the MCP regression
  beyond the remote tip `a05cd6654634e51f493c28b7571e39364597c8b0`.
  The maintainer authorized redistribution of its Go implementation and
  tests under GPL-3.0-or-later. The source had no standalone license.
  See [provenance](../../THIRD_PARTY_NOTICES.md).
- The internal operations profile at
  `a5927ea765d35c2ff6e40dec4ce9bd4b23d18d42` had no standalone license.
  Only a newly written, sanitized [handoff procedure](../archive-handoff.md)
  was authorized for publication. The original text, operational records,
  private identifiers and historical evidence remain outside the project.

The local migration retained Git bundles and source snapshots, plus the
former archive utility's release assets and checksums, outside Git.
Importing either complete history would expose material outside the approved
scope and mix two independent release tag series.

## Source mapping

| Former material | Maintained location |
| --- | --- |
| Archive entry point, four route files and six Go tests | [Companion command](../../cmd/bedrock-pack-archive/) |
| README, compatibility notes and navigation guide | [Build and verification](../../cmd/bedrock-pack-archive/README.md) and [routes](../../cmd/bedrock-pack-archive/NAVIGATION.md) |
| Module files and sibling replacements | Root Go module and existing local transport forks |
| Ignore rules and change history | Root ignore rules and changelog for new work. Historical versions remain in the backup. |
| Operating procedure | [Private snapshot handling](../archive-handoff.md) with public-safe examples only |

The old module selected mathgl 1.1.0 and Go toolchain 1.27.4. The root
selects mathgl 1.2.0 and toolchain 1.27.5. Both use the same local
gophertunnel and RakNet sources. No new dependency or wire definition is
needed. See the [integration decision](../decisions/0021-archive-integration.md).

## Producer contract

A full verification must succeed before reading pack data. The cursor
preserves ordered events and hop context. The importer associates
`resource_pack.decrypted_archive` and `resource_pack.contents_manifest`
with `resource_pack.archive` by parent sequence. The encrypted source
remains in the capture. The archive index refers to the selected ZIP.
A changed ZIP, a missing derived blob or a damaged original must never
be silently accepted as an equivalent observation.

The tests exercise both producer names, current and older metadata,
first and later hops, nested and root manifests, language display names,
key counts, unsafe extraction and local client routes. These fixtures
cannot establish current account access, server menus or live coverage.

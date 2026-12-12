# AUDIT-0288 - Integrate the resource-pack archive companion

## Scope and provenance

Bring the archive client, importer and tests from BedrockPackArchive
`3b7569e8b15338604ef64d6cc900edd4a9df281d` into
`cmd/bedrock-pack-archive` under the owner's GPL-3.0-or-later permission.
See the [source review](../research/archive-integration.md) and
[decision](../decisions/0021-archive-integration.md). The new handoff
guide is a public-safe workflow. Original private records stay outside Git.
Root documentation, change history, notices and ignored outputs reflect
the new executable.

The companion uses the existing capture verifier and cursor. Offline imports
no longer need another executable. Retain fetch captures by default and
preserve compatibility with an explicit verifier. No producer, schema,
viewer, protocol, dependency or decryption change. The migration replaces
cross-checkout maintenance. The original checkout remains intact.

## Validation

- Ran the original consumer tests with the stamped Golem MCP producer
  `afcc0b24616604ec31250b1b94840f7bf3161d99` and ran Go vet.
- Verified both source bundles by restoring Git objects and checking
  integrity. Compared exact source ZIP entries with all 27 source blobs
  and checked historical release assets against their recorded digests.
- Ran `tools/format.ps1`, `tools/quality.ps1 -Race`, `go vet ./...` and
  staged whitespace checks. Tests exercise local form and transfer clients,
  both producer identities, archive and contents bytes, per-file key counts,
  indexes, help, malformed paths and verification of a corrupted original
  before index updates.

## Limits and follow-up

Rebuild the committed producer with a revision stamp and rerun the external
verifier and MCP checks. No public server, retail client or release gate
was exercised. A future authorized The Hive packs-only smoke should compare
the offer, selected archive, contents events and index with the retained
closed capture. Preserve the private capture and diagnostics on failure.
Use separate route-specific evidence for child transfers.

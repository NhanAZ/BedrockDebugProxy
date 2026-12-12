# AUDIT-0289 - Maintain producer and archive checks together

## Scope

Documentation only. No runtime impact. Update AGENTS.md, the protocol
checklist, the release workflow and the changelog to use the in-tree
consumer and [sanitized handoff](../archive-handoff.md). The original
sources and private Git history remain separate. No paired push or
operational access to the retired repositories is required.

## Evidence

The [integration](AUDIT-0288-archive-integration.md) at
`49564ef6dbd779c969869d48f78aa1bf97d10a6d` includes the consumer from
`3b7569e8b15338604ef64d6cc900edd4a9df281d`. The
[source review](../research/archive-integration.md) records the approved
scope for the operations profile at
`a5927ea765d35c2ff6e40dec4ce9bd4b23d18d42`.

- Stamped Windows producer SHA-256
  `4897b1a09d57eefafc0b0a5385cca2b62ceaa8dcb0b3ea3c8e229731144df334`.
  The binary reported the integrated revision, Bedrock 1.26.70 and protocol 2259.
- Windows archive executable SHA-256
  `45bf070b80e641f5a1d801a7c380e0ea569066a6ed13d076947a9540589724d2`.
- Ran the full companion package tests with the stamped producer and
  `BPA_TEST_GOLEM_MCP=1`. Verified offer metadata and withholding through
  MCP, then the external verifier, archive, manifests, per-file key count
  and index on synthetic fixtures.
- Ran the executable twice on one synthetic plaintext pack with built-in
  and external verification. Confirmed identical rows, reused output and
  preserved manifest bytes. A one-byte corruption failed with exit code 1
  and left the index unchanged.
- Rechecked the root race quality gate, local documentation links and
  staged whitespace. Reviewed active instructions for external dependencies.

## Limits

No public sessions, private asset processing, publication, remote CI or
release validation. The live plan remains in AUDIT-0288. Before a release,
review the producer version range, test the intended binary distribution
and run the required six-server validation separately.

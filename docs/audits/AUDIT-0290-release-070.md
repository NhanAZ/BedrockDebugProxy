# AUDIT-0290 - Prepare BedrockDebugProxy 0.7.0

## Scope and evidence

Review the changes since v0.6.2 through 46b0606. The new MCP interface
and archive companion warrant a minor release. The archive adapter rejected
the candidate's own version. Accept 0.7.x and keep the next minor version
outside the reviewed range. Update CLI help, tests, changelog, README,
release packaging and validation documentation. No wire or schema changes.

The maintainer explicitly reinstated [decision 0018](../decisions/0018-minimal-spawn-release-validation.md).
Use quit immediately at spawn. The report generator and readiness checker
already allow that scenario. Preserve the optional stability operation and
all prior reports. Follow the [protocol review](../research/protocol-1.26.70.md)
and [archive provenance](../research/archive-integration.md).

## Validation and limits

The formatting script and quality gate with race detection passed locally.
Tests cover the candidate version, rejection of 0.8.0 and release help.
The companion's compiled Go modules are a subset of the proxy inventory.
Checked staged whitespace. No source or dependency was imported here.

Before tagging, check CI and the committed Windows build, run the external
import and MCP fixtures, and exercise the viewer using synthetic events.
Validate each of the six Experiences with the stamped Golem client.
Review each closed session for authentication, offered archives, successful
decryption, decoded traffic in both directions, spawn and verified output.
Keep failure evidence private. No live, retail or post-spawn stability
claim is made by this candidate preparation commit.

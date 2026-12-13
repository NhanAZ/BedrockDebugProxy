# ADR 0022 - Import external observations into a separate session

## Context

The [tooling review](../research/bedrock-tooling-2026-12.md) identified two formats our readers could not open. This is a missing capability. A separate file parser in every command or browser route would multiply validation paths. A conversion that drops the source would lose header encoding, original JSON and opaque cache bytes. The recorder already supports streaming content-addressed blobs and an observation clock.

## Decision

Add one offline import command and two independent container readers. Preflight a regular file, identify it by SHA-256, require a new destination and preserve the entire file as the first observation. Check that the source copy matches the preflight digest. Derive events from that copy. Use the existing recorder, v1 envelope, current packet header reader and verifier. Only the imported event data depends on the container. Do not decode a foreign protocol with the current packet pool.

Keep imported sessions distinct from native proxy and Golem producers. They cannot certify gameplay or archive provenance. Preserve source order and original timestamps, making any backwards clock adjustment explicit. No inferred receive and send pairs. Retain the foreign pack cache as opaque source bytes without unpacking it. Never replay packets or open a network connection.

## Consequences

The original file and normalized packet bodies cost additional local disk space. The session and its exports carry the entire sensitive input. Readers can use ordinary filters, byte search, traffic charts and selected exports. Reject invalid container framing before creating output. Report malformed packet headers as evidence in otherwise readable containers. See the [format evidence](../research/offline-import.md).

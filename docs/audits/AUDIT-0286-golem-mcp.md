# AUDIT-0286 - Add headless Golem MCP control and packet queries

## Intent and scope

Expose AI control over stdio using the existing simulation and Go client.
The CLI registers separate network, simulation and capture-reading modes.
The shared network startup preserves the existing JSON Lines flow and
capture v1 producer. The Go client projects observed hotbar slots.
A bounded reader in internal/capture handles live tails, backward scans,
identity checks and verified blob reads. The viewer, forwarding, pack
exchange and importer contract are unchanged.

## Evidence and provenance

See [decision 0020](../decisions/0020-golem-mcp.md) and the
[reference review](../research/golem-mcp.md). The Go SDK dependency
and transitive graph are recorded in go.mod, go.sum and third-party
notices. The private BedrockPackArchive compatibility change is
`3b7569e8b15338604ef64d6cc900edd4a9df281d`. It reads synthetic
offer metadata over MCP before importing the same fixture and checks
that manifest and event bytes do not change. No importer code change
was needed.

## Validation

- Ran tools/format.ps1 and tools/quality.ps1 -Race. The final run passed
  tests, module and license checks, viewer syntax, build, lint, vulnerability
  scan and repository checks. Five consecutive focused MCP runs with the
  race detector passed.
- The first connection timeout fixture created a Minecraft listener
  without calling Accept. Closing it raced with delivery to the incoming
  channel in the pinned gophertunnel listener. The timeout test now holds
  a silent loopback UDP socket. The successful form and chat test still
  accepts a real RakNet connection. The dependency was not modified.
- Stdio tests cover initialization, tool separation and schema errors,
  live and closed queries, timeouts, failed connection evidence,
  redaction, form selection, chat, shutdown and capture verification.
  Cursor tests cover partial lines, invalid sequences, replacement,
  shrinkage, cancellation and tampered blobs.
- A local development build ran simulation with GolemAgent
  `1089042e2510cdd3020e688508cc185564649260` and the pinned Golem
  runtime. Axolotl-PM 5.51.3 rejected network protocol 2259. A disposable
  Axolotl-PM 5.53.0 server completed the network test through the proxy.
  Both MCP processes observed the test message and both captures verified.
  No private capture is cited or committed.
- The consumer's full Go tests, vet, build and whitespace checks passed
  with the development producer. Repeat the synthetic checks and loopback
  scenario after stamping the committed binary.

## Limits

No authenticated public-server, retail rendering or release claims.
The host must trust the configured mailbox and any enabled private packet
data. Recheck the listener shutdown case separately before generalizing
the test finding to production.

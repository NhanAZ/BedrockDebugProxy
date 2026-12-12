# AUDIT-0287 - Record paired Golem MCP validation

## Scope and provenance

This documentation-only commit records the stamped local tests for
[AUDIT-0286](AUDIT-0286-golem-mcp.md). No runtime impact.

- BedrockDebugProxy `afcc0b24616604ec31250b1b94840f7bf3161d99`
- Private BedrockPackArchive `3b7569e8b15338604ef64d6cc900edd4a9df281d`
- Windows dev build SHA-256 `dbafe4a5b03fa5a51379b1c5975102caed78e065c8bf2fe6b0332541d1ebcc0c`
- Bedrock 1.26.70 and protocol 2259
- Disposable Axolotl-PM 5.53.0 PHAR SHA-256 `b10e85ef153927a1170aad5aedc224b754a0eda07fad15f9aaed0f3bd33e4b36`

## Checks and results

The producer passed tools/quality.ps1 -Race before the clean stamped build.
The private consumer passed go test -count=1 ./..., go vet ./..., build and
git diff --check with BPA_TEST_GOLEM_MCP=1 and BPA_TEST_BEDROCK_DEBUG_PROXY
pointing to the stamped executable. Its synthetic current-protocol cases
queried the pack offer in both generator formats at hops 1 and 2, then
checked unchanged event and manifest bytes and imported the original
fixture. Archive hashes, manifest selection, contents.json, four per-file
keys and index provenance passed. The importer contract is unchanged.

The isolated simulation exercised capabilities, spawn, state, chat and
reset through MCP. A separate network MCP process connected to the local
proxy and reached spawn on the disposable server. A second MCP reader
watched the live proxy stream. Both observed outbound Text after a local
test action. Quit finalized the session. Both captures passed verify.
The server logged unexpected optional login properties during the offline
handshake and accepted the connection. No real user data or capture is
included in this record.

## Limits and follow-up

No public-server session, retail game, release matrix or remote CI was
run. To repeat the local test use the [two-process instructions](../golem-mcp.md).
Check both manifests and the ordered packet events on failure. Keep
private data local. Publication requires both matched repositories and
their applicable CI checks.

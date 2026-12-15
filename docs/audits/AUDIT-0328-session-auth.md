# AUDIT-0328 - Enforce the selected account age across network clients

## Intent and scope

Fix [FIX-0195](../fix-history.md#fix-0195---enforce-account-cache-age-across-network-clients). The proxy, packs-only mode, direct Go client and MCP network mode now check the same local age policy before target resolution. The CLI still accepts `--max-age` on `login`. It displays configured limits in `accounts`. MCP uses cached authentication only and can retry a local setup failure in the same process.

Changed session setup, help and tests in `cmd/bedrock-debug-proxy`, account selection, token source options and tests in `internal/authcache`, the README, changelog and related guides. The [interface review](../research/session-auth-interfaces.md) covers the viewer, CLI, MCP, SDK and API choices. No dependency, credential format, capture field, pack offer, viewer asset or MCP tool schema changed.

## Evidence and provenance

- At `182d4b53605562017f2f8bd79aaf8498addc8034`, Golem passed only a path to `authcache.New`. The proxy passed `ForceDevice` after checking the account age. Empty registry selection returned a synthetic account without the error that Golem expected. Reviewed FIX-0120, FIX-0167, [ADR 0017](../decisions/0017-go-network-client-golem.md) and [ADR 0020](../decisions/0020-golem-mcp.md).
- The regression failed twice before the fix. The network CLI attempted to decode an expired malformed fixture. MCP returned a generic startup failure and consumed its only attempt. The new path leaves invalid local setup outside the attempt and keeps the one-attempt rule once target resolution starts.
- The companion's `fetch` uses the producer's proxy or network CLI. The local simulation mailbox and offline capture tools have no Microsoft login. No third-party code was copied.

## Validation

- Ran the focused account, help, network and MCP tests twice after the fix. Checked expiry before, at and after the boundary, malformed stored durations, empty and legacy stores, account selection, fresh and unlimited policies, offline mode, cached refresh, failed refresh and interactive fallback.
- Exercised a built CLI with a temporary configuration, synthetic tokens and an empty Experience selector. The selector stops resolution before service access. Checked `run`, packs-only, `golem network`, `golem join`, `--upstream` and MCP over stdio. Confirmed rejection of an expired cache, unchanged cache bytes and timestamp, a retry after simulated renewal and the single attempt after resolution began.
- Ran `tools/format.ps1`, `tools/quality.ps1 -Race` and `git diff --check`. The quality gate passed including builds, race tests, license checks, viewer checks, static analysis and vulnerability scanning.

## Limitations and follow-up

No live Microsoft login, public server or retail session was used. For a live check, use a dedicated account with a short age limit and an authorized test server requiring Microsoft authentication. Confirm a cached join within the limit. After expiry, check that MCP stops before creating a capture, renew in a terminal and retry. Confirm that the proxy and direct CLI request sign-in on separate expirations and reach login and pack exchange after renewal. On failure retain the local exit code, redacted diagnostic and any private capture generated after setup. Never include device codes or tokens in a report.

# Account status across the CLI, MCP and capture viewer

Reviewed on 2026-12-15 against BedrockDebugProxy `182d4b53605562017f2f8bd79aaf8498addc8034` and the changes in [AUDIT-0328](../audits/AUDIT-0328-session-auth.md). The review follows one task across interfaces. An operator needs to understand why a session requires sign-in and how to resume it without exposing credentials.

## Where can the operator recover?

| Surface | Observed behavior at the baseline | Decision |
| --- | --- | --- |
| [Account CLI](../../cmd/bedrock-debug-proxy/main.go) | `accounts` showed an absolute deadline. Repeating `login` without specifying a duration could clear the policy. | Show the configured duration in a form the operator can reuse with `login --max-age`. Keep account management in the terminal. |
| [Network CLI](../../cmd/bedrock-debug-proxy/golem_network.go) | The proxy checked the selected account age. Golem used the cache directly. Scenario consumers expect JSON Lines. | Check the same policy before either connection. Send sign-in instructions to stderr and preserve scenario stdout. |
| [MCP](../../cmd/bedrock-debug-proxy/golem_mcp.go) | The host could get a generic startup failure and lose its single attempt before resolving a target. A failed refresh could initiate a device prompt. | Return a tool error with recovery instructions. Allow retry after local setup. Keep the one-attempt rule once target resolution starts. Never ask the host for a token, device code or account path. |
| [Web viewer](../../internal/viewer/web/src/components/HeaderBar.tsx) | The header reads an optional label from a recorded manifest. The [diagnostics panel](../../internal/viewer/web/src/components/SessionDiagnosticsSheet.tsx) exposes recorded options. Both can refer to an old or imported session. | Keep the viewer read-only. A historical label cannot tell the operator which account is currently selected or when its local cache expires. Do not expose the account store over viewer HTTP. |
| SDK and API | The [pinned Go SDK](../../go.mod) already supports a failed tool result over stdio. The existing connection tool has no credential parameters. | Keep the tool schema, transport and capture format. A new login API or desktop credential manager would add another place to handle secrets without solving the local policy defect. |

## Interaction and accessibility checks

The MCP [stdio transport specification](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports) allows a host to forward or ignore stderr. The [tool error model](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) supports actionable failures through `isError`. Therefore the host must be able to identify the next step from the tool result alone. The SDK regression exercises the result, a retry and the subsequent connection limit. A terminal remains necessary for device sign-in.

The [event stream](../../internal/viewer/web/src/components/EventStream.tsx) already exposes status text through a polite live region. The [verification banner](../../internal/viewer/web/src/components/VerificationBanner.tsx) uses an [alert](../../internal/viewer/web/src/components/ui/alert.tsx) on failure. The W3C [status message guidance](https://www.w3.org/WAI/WCAG22/Understanding/status-messages.html) describes announcing changes without moving focus. Keep sign-in prompts out of these verification messages. They concern evidence integrity. On the next viewer interaction review, check keyboard access to diagnostics at narrow widths and whether frequent progress updates obscure the final result with a screen reader. This source review does not establish assistive technology compatibility.

The linked specifications informed design choices only. No external source code or assets were incorporated. See [authentication](../authentication.md#local-cache-age) for the operator workflow.

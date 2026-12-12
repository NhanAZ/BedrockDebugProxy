# Headless Golem control and packet queries over MCP

## Decision

Serve MCP over standard input and output in a dedicated Golem mode. Use
the official Go SDK for negotiation, cancellation, schema validation and
framing. The JSON Lines scenarios stay available. The operator selects
one local capture, a fixed destination with a fresh capture, or a disposable
simulation mailbox at launch. Only a network configuration can connect.
Keep the control path separate from the read-only proxy.

Reuse the Go client, scenario actions, capture writer and offline evidence.
Index by canonical sequence. Raw and decoded observations need not correspond
one to one. A filtered view must never remove observations from the source.
Only the operator can enable packet details. Exclude session credentials
and pack payloads. A simulation journal stays separate from packet evidence.

## Alternatives and limits

Client hooks would require a running Windows game and build-specific code.
A second proxy or log format would duplicate existing session handling.
The browser viewer already indexes events, but its HTTP handlers expose
private details and its full row index grows with the capture. Use a bounded
streaming reader for tools. Keep stdout exclusively for MCP and open no
MCP network listener. The SDK adds dependencies but avoids implementing
a second RPC protocol and its lifecycle by hand.

See the [source review](../research/golem-mcp.md). This is a new interface
for headless workflows. It does not provide retail UI or rendering evidence.

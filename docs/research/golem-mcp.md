# Headless development tool review

Reviewed on 2026-12-12. The fix history and decisions 0013 and 0017 describe
existing simulation, direct connection and capture paths. No earlier MCP
interface was found. This is a capability gap.

- [PresentKim/BedrockMCP tool descriptions](https://github.com/PresentKim/BedrockMCP/blob/b9f13932f784bf724c3f7746aed2f80b6362afb7/src/payload/tool_descriptions.cpp)
  at `b9f13932` (MIT) describe packet filtering, detail, waiting and session
  ranges. Reuse the workflow with canonical event sequences. Its client
  screenshots, UI runtime, client-side decode stack and input hooks require
  a game process. Golem cannot observe them.
- [altayofficial/ProxyPassPHP SessionLogger](https://github.com/altayofficial/ProxyPassPHP/blob/4f28c659e66a98f77ecb02c4ac59091f3b6013b9/src/logging/SessionLogger.php)
  at `4f28c659` (GPL-3.0) filters ignored packet names before logging.
  BedrockDebugProxy already records both directions in its proxy and separates
  downstream and upstream observations. Apply filters only at query time.
- [Official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk/tree/v1.9.1)
  v1.9.1 provides typed tools and bounded newline framing. Its LICENSE
  describes the MIT to Apache-2.0 transition. Preserve both notices through
  the release inventory. This is a Go dependency. Neither reference
  application contributed code.

The existing proxy records bridge decodes, raw events on each connection
and library failures which can lack a packet ID. Direct Golem records its
upstream observations. Both use capture v1. A query must retain these
distinctions and cannot infer a matching raw payload by proximity.

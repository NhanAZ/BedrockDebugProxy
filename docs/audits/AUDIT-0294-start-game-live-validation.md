# AUDIT-0294 - Record StartGame compatibility validation

## Scope and provenance

This documentation-only record follows [AUDIT-0293](AUDIT-0293-start-game-block-limit.md) and clarifies the Dimension Clash route limitation in the archive guide. No runtime impact.

The tested runtime revision was `994f5f160bfe6eff39df9c14ea7133781972c00e`. The Windows development binary had SHA-256 `a3ce7f3287b8263850827fefd94d0744b4f1e9808c02f693cc4320871ea9fc1a` and reported protocol 2259. The archive package tests passed with the stamped producer and Golem MCP enabled.

## Validation

Authenticated direct Golem sessions for Farm It! and SoulSteel completed their offered packs, decoded StartGame, reached spawn and closed. Both captures passed the verifier without issues and contained no error events. The in-tree archive importer verified and imported three and seven packs respectively using the stamped producer. The checks do not establish retail rendering, gameplay, or child-route coverage.

The collection attempt for Dimension Clash captured and verified the initial offer but did not observe a 3vs3 transfer before the route deadline. Its previously stored child-route data must remain available. This is a route observation, not a claim that every current child is unreachable.

## Follow-up

Review the committed runtime and CI before publishing code changes. Investigate Dimension Clash route behavior with current packet evidence. Keep private capture content and server data outside source control.

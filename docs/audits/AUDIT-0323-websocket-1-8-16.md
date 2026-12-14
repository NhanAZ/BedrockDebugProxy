# AUDIT-0323 - Update the signaling WebSocket dependency

Integrate Dependabot PR #14 at 63ce0d2795bdc9d21e22f2825f60facb51c4efef. The root go.mod and go.sum select github.com/coder/websocket v1.8.16. Align THIRD_PARTY_NOTICES.md with the module's ISC license. The upstream comparison with v1.8.15 includes handshake parsing, failed upgrade handling, status errors and close frames. Both signaling paths in internal/experience use the existing Dial, JSON and Close APIs. No capture schema, authentication policy, protocol definition or resource pack contract changes.

Both PR checks passed. Local legacy and JSON-RPC signaling loopback tests passed under the race detector. Module verification and license inventory passed. For a live check, join an authorized NetherNet Experience and verify signaling, pack exchange and spawn. Retain a private closed capture on failure. Public server behavior and retail rendering were not tested.

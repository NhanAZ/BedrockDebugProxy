# AUDIT-0332 - Add a Windows desktop workspace for BedrockDebugProxy

## Scope

The project had a CLI and a read-only viewer. A new Windows host runs the packaged CLI tools through structured arguments and embeds the existing viewer. See [ADR 0026](../decisions/0026-windows-workspace.md) for the trust boundary. The desktop module, UI build, packaging and tests are separate from the browser distribution. Existing protocol, recorder, authentication, pack exchange, importer and command-line interfaces are unchanged.

## Evidence

- The Windows build compares the form catalog to the command lists, option names and inspection formats in both built executables. It accounts for the server alias, computed recording path, packs-only mode and fixed producer path. This detects drift in public help. It cannot establish every combination of option values.
- Desktop Go tests cover the command boundary, bounded task output, no-replace publication, a synthetic manifest and read-only API, and a console-free loopback proxy run. The test starts the listener, opens the live viewer, signals Ctrl+C, waits for clean shutdown and opens the resulting capture. It also exchanges MCP initialization and tool discovery over stdio, verifies output, checks failure cleanup and invokes archive help.
- On Windows the development build displayed the synthetic library, opened LevelChunk in the embedded packet viewer and exposed the expected six bytes in Blob Bytes. Build details ran the adjacent CLI and finished. The documentation screenshot uses the compiled UI with a synthetic browser test bridge. No account information or user capture appears in the image.
- A browser trace showed the menu check clicking Kind just after closing Packet. The check now waits for the trigger to regain focus. All eight viewer checks and five additional runs of the menu check passed. Two desktop Chromium checks exercised the embedded viewer with the fixture server, dropdowns, navigation, small windows, theme switching, proxy options and ordered world overlays. Desktop type checking and viewer type checking passed.

## Checks and limits

The project formatting script and quality gate with race detection passed. The standalone desktop build with race detection, module verification, vet, lint and vulnerability checks passed. The build collected licenses for 53 desktop modules, 45 proxy modules and 37 archive modules, plus the embedded asset groups. See the [notices](../../THIRD_PARTY_NOTICES.md) for dependency provenance.

No public server, retail client, account change or live pack acquisition was used. For a live check, choose an authorized test server, start the proxy from Dashboard, join through its local listener and compare the first bidirectional events in Live viewer with the verified closed session after Stop. On failure retain the private capture, build information and task diagnostics locally. Run the normal release matrix before publishing a release.

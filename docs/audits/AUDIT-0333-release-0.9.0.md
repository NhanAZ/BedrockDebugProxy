# AUDIT-0333 - Prepare the Windows desktop and archive tools for 0.9.0

## Review

Reviewed the seven changes from v0.8.0 through d4f0416, the desktop implementation and the [original viewer logo fix](../fix-history.md#fix-0030---use-favicon-package-logo-in-viewer-brand-mark). The release adds the Windows workspace, improves keyboard navigation and diagnostics, aligns cache expiry and clarifies the two CLIs. Bedrock 1.26.70, protocol 2259 and capture v1 remain unchanged.

The desktop host previously used a fixed initial size and relied entirely on the system caption. The reported scaled window showed no visible window buttons. Wails v2.17.2 provides window management through its embedded runtime. Its Windows frontend checks OnBeforeClose on Quit. Use that path from both headers, constrain the initial size to the available screen area and retain the existing busy-task guard. The original logo comes from the same asset as the viewer. The monochrome pattern is original SVG and the grid is independent of the landscape bounds. No new dependency or external artwork was introduced.

The production dependency graph excludes the Wails development server and Echo. The pending development dependency update is separate from this runtime change. The new packaging path enumerates the programs, licenses and Golem report script explicitly. The previous portable build lacked the script that the network command resolves from its working directory. It stamps the proxy through the existing clean-tree builder.

## Compatibility

As in [the previous release](AUDIT-0325-release-0.8.0.md), the archive tool rejected the next producer minor version. The focused test failed on 0.9.0 and 0.9.1 before the fix. Both now pass and 0.10.0 stays outside the reviewed range. The synthetic current-protocol import fixture uses 0.9.0. The offer, transfer, archive, decryption, manifest, key count and index contracts are unchanged.

## Checks

- On Windows, Maximize changed to Restore, Restore returned to normal, Minimize minimized the preview, and Close exited the preview from a verified synthetic packet session. No personal capture was used for the screenshot.
- The desktop race tests exercised a console-free loopback run, live and closed inspection, graceful stop, MCP discovery, verification, file publication and archive help. The new file test imported a synthetic ProxyPass session, compared raw export bytes to the input, ran analysis and explanation, and opened the exported archive.
- Four desktop Chromium tests covered navigation, controls, branding, small windows, mode isolation, saved servers and ordered overlays. All eight viewer browser checks passed. The UI tests use a synthetic bridge and the real viewer fixture handler. The 21 command checks compare desktop options with the packaged CLI help and exercise argument selection.
- Project formatting, the quality gate with race detection, desktop vet, lint, module integrity and vulnerability checks passed. The release workflow repeats the stamped producer and browser checks from the committed build before live validation.

Release evidence belongs to the exact candidate and the six sanitized reports. Follow [the validation workflow](../validation.md) for each authenticated spawn and immediate quit. Keep captures and extracted assets private. These checks do not establish retail rendering or gameplay.

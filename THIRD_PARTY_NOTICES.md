# Third-party notices and provenance

## Project code

Offline [capture import](docs/research/offline-import.md) independently reads two external formats. It uses the S2 package in the already pinned github.com/klauspost/compress v1.20.2 module directly. The binary license collector includes the S2 package license as well as the module license.

The map pixel limit is a local change to the retained MIT gophertunnel fork. The [texture review](docs/research/map-textures.md) records the independent renderer and its research sources.

The StartGame custom block limit and its synthetic regressions are independent project changes to the retained MIT gophertunnel fork. The [source review](docs/research/start-game-block-limit.md) distinguishes protocol research from copied source.

The deferred resource-pack completion boundary in the retained MIT gophertunnel dialer and its synthetic regressions are independently written project changes. They add no copied upstream source. The [completion-order decision](docs/decisions/0014-defer-upstream-pack-completion.md) records the protocol sources, evidence, and scope.

The archive stream error correction in the retained MIT gophertunnel `minecraft/resource/pack.go` and its synthetic regressions are independently written project changes. They preserve the existing dependency license and add no copied upstream patch. The [capture failure review](docs/research/capture-failure-review-2026-10-18.md) records the local reproduction and scope.

Except where this file states otherwise, the source in this repository was written independently for Bedrock Engineering Suite and is licensed `GPL-3.0-or-later` under the root `LICENSE` file.

Reviewing another implementation, protocol definition, or packet capture does not by itself mean its source was copied. Research influences, source revisions, licenses, observations, and unresolved differences are recorded in `docs/research/`.

The legacy signaling portions of `internal/experience/signaling.go` are substantially adapted from [`bedrock-tool/bedrocktool`](https://github.com/bedrock-tool/bedrocktool) at commit `d7788b57acbdd3eb93ac1efdd4f1107b78aea9b0`. The upstream work is copyright its contributors and distributed under GNU GPL version 3. The adapted file is distributed under those terms. Bedrock Engineering Suite as a combined work may be distributed under GNU GPL version 3, which is permitted by the project's `GPL-3.0-or-later` choice. The JSON-RPC signaling path and integration hardening are project-owner code rather than copied bedrocktool code. Exact public source paths and behavioral evidence are recorded in [`docs/research/experience-routing.md`](docs/research/experience-routing.md).

The resource-pack decryption behavior was cross-checked against MIT, Apache-2.0, LGPL-3.0, and AGPL-3.0 implementations plus official NIST AES validation material. No source from those projects was copied or adapted. Exact revisions, file links, licenses, the resolved header-field discrepancy, and validation boundaries are recorded in [`docs/research/resource-pack-encryption.md`](docs/research/resource-pack-encryption.md).

## BedrockPackArchive

The eleven Go source and test files under `cmd/bedrock-pack-archive`
are adapted from the project owner's `NhanAZ-Tools/BedrockPackArchive`
at `3b7569e8b15338604ef64d6cc900edd4a9df281d`. The original project
had no separate license. Its owner expressly authorized distribution
of this code under `GPL-3.0-or-later` under the root license.
The integration uses the existing local protocol forks and Go dependencies.
The [migration review](docs/research/archive-integration.md) records the
source boundaries. No license to captured or extracted assets is implied.

## Optional Golem development runtime

The optional PocketMine-MP and Axolotl-PM GolemAgent adapter uses `achedon12/golem` 0.7.0 at revision `18c86ea25b1d67fa9ceb6079c46ade2f8f99fc31`, copyright (c) 2026 Achedon12, under MIT. The reviewed patch in [`integrations/golemagent/golem-0.7.0.patch`](integrations/golemagent/golem-0.7.0.patch) adapts `src/Runtime/Network/GolemSession.php` at that revision for the current Axolotl resource-pack response enum while retaining the legacy API. It also adapts scoreboard packet access for current and legacy server APIs. The complete upstream notice is in [`integrations/golemagent/GOLEM-LICENSE.txt`](integrations/golemagent/GOLEM-LICENSE.txt), and the source hash lock is in [`integrations/golemagent/runtime-lock.json`](integrations/golemagent/runtime-lock.json). The plugin PHAR includes both notices and the lock. See [the review](docs/research/golem-development-runtime.md).

FakePlayer and Specter are architectural references only. No source from them is copied into this implementation. GolemAgent itself is project code under GPL-3.0-or-later.

## Windows desktop

The optional [desktop module](desktop/go.mod) uses `github.com/wailsapp/wails/v2` v2.17.2 and `github.com/wailsapp/go-webview2` v1.0.22 under the MIT license. These are build dependencies of the Windows application. Their license texts and the other compiled module notices are included in `licenses-desktop.txt` by the desktop build. The application uses the installed Microsoft Edge WebView2 Runtime. The runtime is distributed separately from this project.

The desktop frontend uses the same locked libraries, UI components, fonts and packet viewer as the browser frontend. The dashboard illustration is original procedural SVG. No external game textures or third-party application source files were copied into the workspace.

## Embedded viewer assets

The local capture viewer is built with React, Radix UI primitives, Lucide icons, Tailwind CSS, `cmdk`, `react-resizable-panels`, and shadcn/ui component patterns in `internal/viewer/web/`, and embeds the compiled bundle and unmodified variable font files in `internal/viewer/assets/`.

The embedded fonts remain under the SIL Open Font License 1.1 and are not relicensed under the project GPL. Their copyright notices and full license text are preserved in [`internal/viewer/assets/fonts/OFL-1.1.txt`](internal/viewer/assets/fonts/OFL-1.1.txt) and in the generated binary release license bundle.

| Font file | Package | SHA-256 | Viewer role |
| --- | --- | --- | --- |
| `inter-latin-wght-normal.woff2` | `@fontsource-variable/inter` `5.3.1` | `3100e775e8616cd2611beecfa23a4263d7037586789b43f035236a2e6fbd4c62` | UI sans-serif typography (Latin subset) |
| `inter-vietnamese-wght-normal.woff2` | `@fontsource-variable/inter` `5.3.1` | `5c66f9e07e90c6d4ac4922cc68d60de26c17b1858e677fb5e603fce3952b3ff2` | UI sans-serif typography (Vietnamese subset) |
| `jetbrains-mono-latin-wght-normal.woff2` | `@fontsource-variable/jetbrains-mono` `5.3.1` | `18be452724bfdc236c074ca94a249a7f41a86752c7d04ab258ce9ed5651f6a7e` | Monospace packet IDs, JSON, and hex evidence (Latin subset) |
| `jetbrains-mono-vietnamese-wght-normal.woff2` | `@fontsource-variable/jetbrains-mono` `5.3.1` | `2288795da89dd97e648954b96e22b4501bd85dfc453264460b252f888b582ca2` | Monospace packet IDs, JSON, and hex evidence (Vietnamese subset) |

The bundled frontend JavaScript and CSS libraries (`react` `19.3.1`, `react-dom` `19.3.1`, `radix-ui` `1.8.4`, `lucide-react` `1.91.0`, `cmdk` `1.1.1`, `react-resizable-panels` `4.27.2`, `clsx` `2.1.1`, `tailwind-merge` `3.7.3`, `class-variance-authority` `0.7.1`, `tailwindcss` `4.3.5`, and `tw-animate-css` `1.4.0`) remain under their respective MIT, ISC, 0BSD, and Apache-2.0 licenses. Their complete notices are recorded in [`internal/viewer/assets/FRONTEND_LICENSES.txt`](internal/viewer/assets/FRONTEND_LICENSES.txt) and included in the generated binary release license bundle.

## Direct runtime dependencies

The Go module uses the following direct dependencies. Their source remains under their respective licenses and is not relicensed by Bedrock Engineering Suite.

| Module | Version | License | Role |
| --- | --- | --- | --- |
| [`github.com/coder/websocket`](https://github.com/coder/websocket) | `v1.8.16` | ISC | Minecraft signaling WebSocket transport |
| [`github.com/df-mc/go-nethernet`](https://github.com/df-mc/go-nethernet) | `v1.0.27-0.20261027203254-60826b5e5a8f` | MIT | NetherNet and WebRTC upstream transport |
| [`github.com/df-mc/go-playfab/v2`](https://github.com/df-mc/go-playfab) | `v2.0.3` | MIT | Minecraft services authentication |
| [`github.com/df-mc/go-xsapi/v2`](https://github.com/df-mc/go-xsapi) | `v2.0.3` | MIT | Xbox Live session used for service authentication |
| `github.com/df-mc/goleveldb` | `v1.1.9` | [BSD-2-Clause](https://raw.githubusercontent.com/df-mc/goleveldb/e85415c04dab8522f9f67f66e1d25511478c1769/LICENSE) | Bedrock LevelDB writer for offline MCWORLD archives |
| [`github.com/go-gl/mathgl`](https://github.com/go-gl/mathgl) | `v1.2.0` | BSD-3-Clause | Vector and matrix types used by the Bedrock protocol model |
| [`github.com/google/uuid`](https://github.com/google/uuid) | `v1.6.0` | BSD-3-Clause | UUID parsing and values |
| [`github.com/modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk/tree/v1.9.1) | `v1.9.1` | Apache-2.0 and MIT during the upstream licensing transition | Golem MCP stdio transport, lifecycle and tool schemas |
| [`github.com/sandertv/go-raknet`](https://github.com/Sandertv/go-raknet) | `v1.15.2-0.20260705184311-0d1fd09e2cf6` plus the upstream handshake-cache mutex and local GUID, repeated-acceptance recovery, and cancellation-stage diagnostic patches | MIT | RakNet transport |
| [`github.com/sandertv/gophertunnel`](https://github.com/Sandertv/gophertunnel) | Declared `v1.61.0`, with reviewed merged `v1.62.0` maintenance code, selected 1.26.70 protocol support, 1.26.70 metadata, and local patches | MIT | Bedrock sessions, protocol, authentication, and resource packs |
| [`golang.org/x/oauth2`](https://github.com/golang/oauth2) | `v0.37.0` | BSD-3-Clause | Authentication token source API |
| `golang.org/x/sys` | `v0.50.0` | BSD-3-Clause | Windows console interrupt regression test |
| `golang.org/x/term` | `v0.48.0` | BSD-3-Clause | Terminal detection and window dimensions |

The complete direct and transitive module graph and exact checksums are recorded in `go.mod` and `go.sum`. `tools/collect-third-party-licenses.ps1` verifies that every module compiled into the product has root license material and creates the deterministic license bundle used by binary releases. Distributions that include dependency source or compiled dependency code must preserve the license and notice material required by those dependencies.

The [world save review](docs/research/world-save.md) records LevelDB dependency use. The generated license bundle covers both the writer and the indirect Snappy module. No Dragonfly server code or runtime palette is distributed with the proxy.

The go-nethernet update is dependency use, not copied source. The selected immutable revision is `60826b5e5a8f13498de588eacbbabefcc9402883`, whose SDP candidate formatter fix resolves The Hive signaling rejection caused by a duplicated `candidate:` prefix. The root and in-tree gophertunnel module graphs select it with its required Pion versions. See the [1.26.62 protocol review](docs/research/protocol-1.26.62.md), the [1.26.60/1.26.61 protocol review](docs/research/protocol-1.26.60-1.26.61.md), and the [2026-10-05 maintenance review](docs/research/protocol-maintenance-2026-10-05.md) for source review, identity-validation boundaries, and test scope.

The in-tree copy under [`third_party/gophertunnel`](third_party/gophertunnel) uses Sandertv gophertunnel `v1.61.0` at commit `283a5a97dfe65da94bcc0b401807f6aefa9e72ee` as its stable base. Reviewed Bedrock 1.26.50 source is merged from the upstream feature branch through `481f3bd138766304a73d7a0412a47a87acec15ed`, together with the required `ClientboundUpdateSoundData` correction from master through `b8bd7357c24fcba3e32f940d1afb1d3b4e43b96d`. The final upstream merge is `v1.62.0` at `7a556a07335b663744b50d38062636ad8283f314`. Its `709768d` height-map correction is represented in the in-tree source, while the `d564b7d` packed `Hand` correction was already present locally. The selected 1.26.60 protocol source comes from upstream `8c30047d86617a56e1f1871e3a1d47ec4f670d99`, with single-port NetherNet login validation from `531fd12d9a67985af5fa9552e88745350da87bfb` and packet-layout corrections from `d4836105abdc5de0496cf62b69413a591af5f8fb`. Stable 1.26.70 / protocol 2259 support is ported from MIT gophertunnel revision [`50defa730ee5f2e77ad2bf3973d3bdc9a3ac05ba`](https://github.com/Sandertv/gophertunnel/commit/50defa730ee5f2e77ad2bf3973d3bdc9a3ac05ba). The wire-name `StringEnum` helper used by the new string-valued audio and music enums comes from MIT gophertunnel revision [`9a1b0b460a14a052c8900ba929db14c700f352e0`](https://github.com/Sandertv/gophertunnel/commit/9a1b0b460a14a052c8900ba929db14c700f352e0), `minecraft/protocol/io.go`. The result retains the project-specific compatibility and observation changes described in [`third_party/gophertunnel/BEDROCKENGINEERINGSUITE_PATCH.md`](third_party/gophertunnel/BEDROCKENGINEERINGSUITE_PATCH.md), including the raw VoxelShapes path, and excludes the upstream resource-pack exemption addition. See [`docs/research/protocol-1.26.70.md`](docs/research/protocol-1.26.70.md). The existing upstream MIT license is retained.
The upstream resource-pack request-window behavior was researched against [gophertunnel PR #509](https://github.com/Sandertv/gophertunnel/pull/509), which is an open MIT-licensed upstream discussion. The project implementation is an independent narrow adaptation in `minecraft/conn.go` and `minecraft/resource_pack_queue.go`. The PR's source was not copied into the vendor tree. The research note records the source state, scope, and unresolved server-specific behavior.

The fixed-width NBT array length validation is copied from MIT gophertunnel revision [`398154f44e601be70335de0d739c78890e4b6a1c`](https://github.com/Sandertv/gophertunnel/commit/398154f44e601be70335de0d739c78890e4b6a1c), `minecraft/nbt/reader.go`, `minecraft/nbt/encoding_big_endian.go`, and `minecraft/nbt/encoding_little_endian.go`. The synthetic regression tests are project-authored. The existing upstream MIT license is retained.

The empty resource-pack download-request guard is copied from MIT gophertunnel revision [`e86a90de9b1087c17952d1d123b175a89c214d5d`](https://github.com/Sandertv/gophertunnel/commit/e86a90de9b1087c17952d1d123b175a89c214d5d), `minecraft/conn.go`. The existing MIT license is retained, and the synthetic producer and consumer regression fixtures are project-authored.

The in-tree copy under [`third_party/go-raknet`](third_party/go-raknet) is based on the selected go-raknet revision above and retains its MIT license. It contains the documented `Dialer.ClientGUID`, `Dialer.clientGUID`, `Conn.ClientGUID`, and connection-state propagation needed to preserve RakNet identity across featured-experience transfers, the documented recovery for repeated `CONNECTION_REQUEST_ACCEPTED` packets during dial setup, and a cancellation-stage diagnostic for the acceptance wait. See [`third_party/go-raknet/BEDROCKENGINEERINGSUITE_PATCH.md`](third_party/go-raknet/BEDROCKENGINEERINGSUITE_PATCH.md).

The mutex protecting the first connection-request payload cache is copied from MIT upstream revision [`0667bace52851f53ca3f1c916689620db017e7a3`](https://github.com/Sandertv/go-raknet/commit/0667bace52851f53ca3f1c916689620db017e7a3), `internal/message/open_connection_request_1.go`. This focused backport preserves the original source base and local transport extensions. The regression test is project-authored.

## Development tools

`tools/quality.ps1` invokes pinned releases of golangci-lint and govulncheck through `go run`. They are development tools, not runtime dependencies and are not added to the Bedrock Engineering Suite module graph.

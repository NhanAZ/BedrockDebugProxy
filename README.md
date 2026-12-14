# BedrockDebugProxy

A Minecraft Bedrock debugging proxy with structured captures, a local web viewer, and headless Golem control through MCP.

Supports **Bedrock 1.26.70 / protocol 2259**. Download the Windows binaries from [Releases](https://github.com/NhanAZ/BedrockDebugProxy/releases), or build from a clean checkout with the Go toolchain declared in `go.mod`.

```powershell
.\tools\build.ps1 -Version dev
```

## Capture traffic

Replace `<UPSTREAM>` with `HOST:PORT` or `experience:<exact name shown in Minecraft>`.

```powershell
.\bin\bedrock-debug-proxy.exe run --listen 0.0.0.0:19132 --upstream "<UPSTREAM>" --auth device
```

1. Complete Microsoft device authentication when prompted.
2. Wait for `Listening on`, then connect Minecraft to the proxy computer's address on port `19132`.
3. Reproduce the behavior, press `Ctrl+C`, and wait for capture verification.

The terminal prints the capture directory. It retains ordered traffic in both directions, raw packet bytes, decoded fields, errors, connection metadata, and resource-pack archives. Convenience files appear under `artifacts/`. See the [session folder guide](docs/session-artifacts.md).

Use a trusted network and firewall. `0.0.0.0` exposes all reachable interfaces. Use `127.0.0.1:19132` for local connections. Downstream Xbox authentication is required by default. See [authentication](docs/authentication.md) for account management and trusted-LAN options.

| Option | Behavior |
| --- | --- |
| `--web-viewer` | Open the local viewer during capture. |
| `--follow-transfers` | Keep subsequent server hops in the same capture. Requires a concrete, reachable address in `--listen`. |
| `--decrypt-resource-packs` | Derive plaintext pack archives using keys supplied by the current server connection. |
| `--packs-only` | Capture login and pack exchange without Minecraft, then close before spawn. |

Run `help run` for all options. See [resource-pack behavior](docs/resource-packs.md) for delivery and decryption limits.

## Inspect a capture

Replace `<CAPTURE>` with the printed capture directory.

```powershell
.\bin\bedrock-debug-proxy.exe verify "<CAPTURE>"
.\bin\bedrock-debug-proxy.exe view "<CAPTURE>"
.\bin\bedrock-debug-proxy.exe inspect --kind packet.decoded --packet PlayerSkin --limit 5 "<CAPTURE>"
.\bin\bedrock-debug-proxy.exe inspect --kind packet.raw --channel upstream --format stats --interval 1s "<CAPTURE>"
.\bin\bedrock-debug-proxy.exe analyze "<CAPTURE>"
```

The viewer provides filters, decoded fields, raw JSON, and blob previews. Use **Exact filters** to isolate a packet ID, connection, hop, stage, decode status, sequence range or blob size. Open **Traffic** to explore packet counts, byte totals and size distributions across all matching pages, then jump to an event. Use `view --live` for an open session. Use `help inspect` for field and byte searches, CSV, selected raw bytes and Wireshark PCAPNG output. See [analysis and export](docs/analysis-and-export.md) for examples and binary export precautions.

Use the bookmark beside a sequence to keep up to 512 marks in the current page session. Open **Marked** to compare two events, download the marked JSON Lines or copy the `--sequences` argument for `inspect`. **Exact filters** can also hide packet IDs and a connection.

Combine event predicates in **Exact filters > Display filter** or use `inspect --display-filter 'failed or (received and frame.len >= 1024)'`. See the [expression reference](docs/analysis-and-export.md#display-filters).

Select a field in **Blob Bytes** to highlight its original bytes or use [`inspect --format fields`](docs/analysis-and-export.md#wire-fields) for machine-readable offsets.

Use [`inspect --format frames`](docs/analysis-and-export.md#raknet-message-reassembly) to recover observed messages and trace split payloads to their datagram offsets.

Use [`inspect --format world`](docs/analysis-and-export.md#observed-block-layers) to reconstruct observed block layers, mobile and block entities, inventories, equipment, attributes, dropped items, [actor metadata, passengers, effects and inventory transactions](docs/analysis-and-export.md#actor-relationships-and-transactions), custom block declarations and standard-dimension biomes at a sequence, including sparse changes, cache provenance and unresolved inputs.

Add [`--block-palette FILE`](docs/analysis-and-export.md#block-states-and-block-entities) to the world view to resolve observed IDs using a local network NBT palette.

Export a [Bedrock world snapshot](docs/analysis-and-export.md#bedrock-world-save) with `inspect --format mcworld --block-palette FILE`. Use a matching local palette and one flow per capture. To overlay observations from the same world in order, use `inspect --format mcworld --block-palette FILE FIRST_CAPTURE SECOND_CAPTURE > merged.mcworld`. Large terrain selections use private temporary disk storage. [Supported custom permutations and traits](docs/analysis-and-export.md#resolving-custom-blocks) use raw and decoded StartGame with a standard palette. You can also provide a combined palette. Matching packs are still needed in the game.

Use [`inspect --format maps`](docs/analysis-and-export.md#observed-map-textures) to reconstruct captured map tiles with PNG coverage masks from native proxy or Golem sessions.

### Import an existing packet file

Use an existing parent folder and a new private destination. The original file is preserved inside the new session, including any identifiers, keys and embedded assets. The converter never replays packets. See [supported formats and limits](docs/analysis-and-export.md#offline-import).

```powershell
.\bin\bedrock-debug-proxy.exe import proxypass input.jsonl .\captures\converted-proxy
.\bin\bedrock-debug-proxy.exe import pcap2 input.pcap2 .\captures\converted-btcp
.\bin\bedrock-debug-proxy.exe view .\captures\converted-btcp
```

## Headless control and pack archives

- [Golem MCP](docs/golem-mcp.md) lets AI agents control network sessions, run disposable simulations, and query packets from proxy or Golem captures. Packet details require explicit opt-in.
- [Golem CLI](docs/golem.md) tests plugins on disposable PocketMine-MP or Axolotl-PM servers.
- [BedrockPackArchive](cmd/bedrock-pack-archive/README.md) imports verified captures offline and collects packs from selected Experiences.

```powershell
.\bin\bedrock-debug-proxy.exe golem mcp --capture "<CAPTURE>"
.\bin\bedrock-pack-archive.exe archive --capture "<CAPTURE>" --output .\out
```

Build the archive companion with `go build -trimpath -o bin/bedrock-pack-archive.exe ./cmd/bedrock-pack-archive`, or download it from Releases.

## Limits and responsible use

Captures and exports can contain credentials, identifiers, chat, keys, and third-party content. Keep them private. Captured assets retain their owners' rights. See [security and responsible use](docs/legal-and-responsible-use.md).

Add `--raknet-datagrams` to `run` or `golem network --capture DIRECTORY` to retain private RakNet UDP payloads, including pre-authentication traffic. This can increase disk use and backpressure. See [datagram observations](docs/capture-format.md#raknet-socket-observations). Protocol-client validation covers observed traffic and does not establish retail rendering or gameplay. See [validation](docs/validation.md) and [protocol research](docs/research/protocol-1.26.70.md).

Servers may prohibit proxies and may reject, kick, or ban connections. Check their rules before use. BedrockDebugProxy is independent software and is not approved by Mojang or Microsoft.

## Development

Use `tools/format.ps1` for Go formatting and `tools/quality.ps1` for tests, builds, static analysis, and vulnerability checks.

See [CONTRIBUTING.md](CONTRIBUTING.md), [AGENTS.md](AGENTS.md), [capture format](docs/capture-format.md), [protocol updates](docs/protocol-updates.md), and [releasing](docs/releasing.md).

## License

[GPL-3.0-or-later](LICENSE). Dependency licenses and source provenance are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

Copyright (C) 2026 NhanAZ.

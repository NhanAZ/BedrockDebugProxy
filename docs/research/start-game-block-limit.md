# StartGame custom block count

## Evidence and classification

The protocol 2259 [Mojang StartGame schema](https://mojang.github.io/bedrock-protocol-docs/1.26.70/packets/start-game-packet/) describes Block Properties as a variable-length array of server block properties. The in-tree `packet.StartGame.Marshal` used the generic 1,024-element bound for `Blocks`. That bound is an implementation safeguard, not a documented protocol maximum.

During the 2026-12-12 pack collection, two owner-controlled sessions retained raw StartGame payloads and reported decode failures at 1,121 and 2,056 entries. A local diagnostic decoded both payloads completely with generic limits disabled and found those counts in `Blocks`. The payloads remain private and are not cited here as archived evidence. No public fixture contains server data.

The independent [PocketMine BedrockProtocol StartGame reader](https://github.com/pmmp/BedrockProtocol/blob/8eb5a390a8d913ee54b97ac71f42899ecbb5c419/src/StartGamePacket.php) reads a variable-length block palette and iterates its entries. Its source is LGPL-3.0-or-later. It was reviewed for protocol interpretation and no source was copied.

This is a local compatibility limitation caused by a generic safety limit. The protocol schema does not establish that all arbitrary sizes are safe. Apply a local bound of 8,192 only to this field, leaving all other bounds unchanged. The number is an operational allocation limit, not an inferred protocol limit. Payload length and NBT limits still apply. Counts above the limit remain explicit decode errors and raw packets remain available.

## Validation boundary

Synthetic round trips cover 1,121, 2,056, and 8,192 entries, plus rejection at 8,193. The archive consumer retains its synthetic import regression because StartGame decoding does not change the capture or archive contract. Re-run the affected real sessions with the committed revision and inspect capture integrity, decoded StartGame, spawn, pack artifacts, and any subsequent errors. A successful round trip does not establish behavior on all servers.

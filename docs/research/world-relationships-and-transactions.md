# Actor relationships, effects and inventory transactions

Reviewed 2026-12-14 for protocol 2259. This extends the [offline item reducer](world-items-and-permutations.md) and [composition policy](../decisions/0025-world-composition.md). FIX-0012 addressed alignment of a packed item-use action. Reuse the corrected reader. This work covers data previously outside the derived view.

## Wire evidence

Mojang bedrock-protocol-docs v1.26.70, c4d38cbcd57c2428306073643a07278142021f0f, Minecraft EULA reference. Reviewed the following schemas under json against the MIT gophertunnel adapter in this checkout.

- StartGamePacketPayload and AddPlayerPacketPayload expose local and remote runtime IDs. SerializedAbilitiesData and protocol/ability.go provide the remote unique ID. Keep the player view separate from persistent actors. Use MovePlayerPacketPayload for server movement. Keep explicit actor links separate from movement hints.
- AddActorPacketPayload, SetActorDataPacketPayload, ActorLink, ActorLinkType, SetActorLinkPacketPayload and SetPassengerOfBlockPacketPayload distinguish actor IDs from runtime IDs and block passengers. See protocol/entity_link.go, entity_metadata.go and reader.go for endpoint order and typed values. Allow a link to precede its endpoints. Maintain a single vehicle per rider and invalidate stale references on removal or replacement. A block ride has no verified save translation here.
- MobEffectPacketPayload and its Event enum describe add, update and remove operations. Keep the captured duration and estimate remaining duration only using comparable nonzero server ticks in that source. Client input ticks and wall time are unsuitable clocks.
- InventoryTransactionPacketPayload, InventoryAction, PlayerAuthInputPacketPayload, ItemStackRequest, ItemStackResponseInfo and ItemStackResponseSlotInfo distinguish proposed changes from server results. Use the existing protocol/inventory.go and item_stack.go codecs. The response has a stack ID and count without a full item. A positive ID, container identity and slot must select a unique nonempty stack before changing its count. Requests alone never determine save contents.
- AttributeData, AttributeModifier, AttributeOperands and AttributeModifierOperation expose a serializable flag, ID, amount, operation and operand. Neither the default nor the current value proves the disk base. Avoid inferring a base by reversing modifiers, especially after clamping.

## Save evidence and uncertainty

The [Bedrock NBT reference](https://bedrockwiki.com/books/mobs/page/entity-nbt-format) describes vehicle-side link records, owner fields and effects. The [Bedrock attribute reference](https://wiki.ronlab.site/content/minecraftwiki_en_all_maxi_2025-11/Bedrock_Edition_level_format/Other_data_format) lists modifier name, amount, operand, operation and UUID halves. These are community format observations. Cross-checked bedrock-tool/bedrocktool 6693a4efb524ea4bb0824ee46553ac4df2a2a4ac (GPL v3 text), handlers/worlds/entity/entity.go and handlers/worlds/packets.go for flags, metadata, effect primitives and LinksTag. No external code or assets imported.

Writing the rider first and retaining observation order for passengers is a seat assignment convention. LinksTag cannot express every packet field. OwnerNew is used only for an observed actor in the same source with no intervening ID reuse. Preserve explicit modifier UUIDs as two signed 64-bit bit patterns. Unknown IDs, duplicate UUIDs and transient modifiers do not become persistent. Independent readback checks representation, without establishing that every actor type keeps these fields after a game save.

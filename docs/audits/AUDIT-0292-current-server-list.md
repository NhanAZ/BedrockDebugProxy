# AUDIT-0292 - Record the current server list

## Scope and evidence

Update the server catalog and archive navigation guide with the server
names shown in the maintainer's screenshots and an authenticated discovery
catalog query on 2026-12-12. The query resolved `FarmIt! Beta`,
`Treasure Hunt`, and `Enchanted [Skyblock]`. It also listed `Colosseum Nova`,
which was not visible in the supplied screenshots. The exact displayed names
for Farm It!, Treasure Hunt and Enchanted were not found as selectors.

This documentation-only change does not alter network behavior, the
capture format, the release matrix or archive selection code. The archive
guide continues to describe the existing implementation order.

## Validation and limits

The current catalog was queried using the existing authenticated service
client. Treasure Hunt and FarmIt! Beta completed their initial pack
exchanges. Enchanted exposed an OP SMP route, but its traversal included
a failed Box PvP transfer. Colosseum Nova returned HTTP 400 when joining.
The catalog can change and the screenshots are a dated observation.
The root quality gate passed. Check staged whitespace before committing.

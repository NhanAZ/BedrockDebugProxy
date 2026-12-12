# Collection routes

Only requested `experience:NAME` selectors run. Duplicate names are
rejected after normalization. Known names run in the order below. Other
names follow in input order. `Enchanted` resolves to `Enchanted [Skyblock]`.
This is the implementation's order, not the current server catalog. The
[server catalog](../../docs/server-targets.md) records the names observed
on 2026-12-12, including `FarmIt! Beta` and `Colosseum Nova`.

1. The Hive
2. CubeCraft
3. MegaSMP
4. Mineville Zeqa
5. GALAXITE
6. Lifeboat
7. OneBlockOnline
8. Treasure Hunt
9. Dimension Clash
10. GenWars
11. SoulSteel
12. Mob Maze
13. Rob a Mob
14. Enchanted [Skyblock]

This is a scheduling list. Availability and reachability must be checked
for the current session. Treasure Hunt and Rob a Mob have independent
selectors. A related menu label alone cannot establish their coverage.

## What fetch can observe

Ordinary targets use the proxy's packs-only session and stop before spawn.
The exceptions below use the authenticated producer with a headless client.
Some routes interact with current server menus and can enter child sessions.
Review the selected target before running. Server rules still apply.
These collection flows are separate from [release validation](../../docs/validation.md).

| Target | Observation boundary |
| --- | --- |
| CubeCraft | Golem quits at lobby spawn. No menu actions. See the [server policy notes](../../docs/server-targets.md) before selecting this target. |
| OneBlockOnline | Golem waits 60 seconds after spawn for an automatic transfer. Keep initial-hop offers and report missing child observations separately. |
| Enchanted [Skyblock] | Explore eligible form buttons using current form IDs. Recheck fingerprints and labels on reconnect. Reject ambiguous changes. A timeout after the final choice can be a no-follow-up result. It does not prove a child transfer. |
| Mineville Zeqa | Discover routes from current forms. Preserve original option positions, exclude navigation and purchase controls, and revalidate choices on reconnect. The older lobby waypoint model remains covered by local tests. Fetch uses forms. |
| Dimension Clash | Check the expected splash and 3vs3 elements and stop on layout changes. An account with an unfinished interactive tutorial cannot complete this route headlessly. No tutorial automation is included. On 2026-12-12, the observed 3vs3 choice did not produce a transfer before the bounded wait expired. The Hub offer was captured separately. |

Enchanted and Mineville traversal each stop at 128 sessions, eight levels
or 64 options per menu. Filters are heuristic. Stop on unexpected account
actions or a changed menu. Confirm transfers through the current session.
Some route handlers can salvage verified pack events from a failed session.
Track its status separately. Standalone `archive` requires a closed session.

These descriptions document the imported implementation and synthetic tests.
They do not establish that a live server still presents those menus. See
[the source review](../../docs/research/archive-integration.md) and
[the snapshot procedure](../../docs/archive-handoff.md).

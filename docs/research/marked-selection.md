# Sparse packet selection and exclusions

The [pinned tooling review](bedrock-tooling-2026-12.md) records source revisions and licensing. Rechecked both default branch tips before implementation.

- EndstoneMC/spyglass at `229fef0959c9369ad05a51ff46478d4a3de00dc5`. `src/spyglass/overlay/export.cpp` handles marked packets as a distinct export selection. The existing viewer could select a single sequence or an interval, with no way to retain disjoint observations across pages.
- bedrock-crustaceans/gateway at `f29f2f69a5508c5335d51947d2abd621b635ce39`. `src/ui/filter.rs` has show, only and hide choices. Exact positive matches cannot hide a noisy numeric packet ID when raw packets have no name.

Use temporary sequence marks scoped to the viewer page. Do not write annotations to the capture or browser storage. Accept a bounded list of decimal sequences in the existing CLI and HTTP predicates. This gives the capture owner the existing binary and text exports for a disjoint selection. Exclude named connections and numeric packet IDs independently of text search. No packet or capture data is removed. All implementation is independent.

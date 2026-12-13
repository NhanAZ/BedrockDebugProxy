# Combining observation predicates

EndstoneMC/spyglass at MIT revision `229fef0959c9369ad05a51ff46478d4a3de00dc5`, `src/spyglass/overlay/filter.h` and `filter.cpp` expose comparisons and boolean logic across packet number, length, ID, name, unread count, failure and direction. Reviewed the source and checked the remote HEAD again on 2026-12-13. See the [tooling review](bedrock-tooling-2026-12.md).

The existing exact filters only intersect. They cannot combine decode failures with large inbound packets in one ordered selection. Use a small independently implemented predicate over the common CLI and viewer metadata. Parse once, bound the input and token count, and short circuit logical operations. No runtime evaluation of user code or regular expressions. The viewer validates with the same Go parser before replacing a working filter.

Frame number means the event sequence. Frame length is the observed blob size. Names are case sensitive with no inferred suffix or ID lookup. An absent name, packet or blob cannot satisfy a comparison against that missing field, including inequality. Unread is the stored packet counter with the schema default of zero. This does not establish what a retail client's decoder consumed. Never join adjacent raw and decoded events automatically. No external source was copied.

# AUDIT-0293 - Decode larger StartGame block lists

## Intent and scope

Permit custom block lists larger than the generic slice bound while retaining
a finite local limit. Apply the limit to the StartGame block field only.
The capture schema, raw evidence and archive contract remain unchanged.

The [source review](../research/start-game-block-limit.md) records the
official schema, independent implementation, diagnostic classification and
private evidence boundary. No external code was copied. The changelog, fix
history, fork patch note and provenance notice accompany the change.

## Validation

Synthetic round-trip tests cover 1,121, 2,056 and 8,192 entries, reject
8,193 and reject truncation. The archive compatibility test decodes a 2,056-entry synthetic packet
and imports the existing synthetic Golem capture fixture. A temporary local
diagnostic also decoded the two retained raw payloads completely with normal
limits after the change. The diagnostic and payloads are not committed.

The root race quality gate, focused race test, fork packet tests and staged
whitespace checks passed.
After committing, build a stamped producer and run the archive fixture with
MCP enabled. Exercise Farm It! and SoulSteel through authenticated Golem,
observe StartGame, spawn, pack events and clean closure, and verify the
capture and artifacts. Preserve private failure evidence if either fails.

## Limitations

The 8,192-entry cap is an operational safety bound, not a protocol maximum.
No retail client or release validation is claimed. Other server flows and
later protocol versions require their own evidence.

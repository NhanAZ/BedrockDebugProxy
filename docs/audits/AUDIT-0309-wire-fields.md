# AUDIT-0309 - Trace packet fields and RakNet byte ranges

[Attribution review](../research/wire-fields.md) explains the decision to measure the existing reader. Added a limited decoder and datagram walk, CLI fields output and help, detail response, Blob Bytes selector and highlight, rebuilt assets, focused regressions and guides. The full-read adapter and producer check are shared with map inspection. No packet layout, raw event, archive importer or dependency changes.

Formatting, tools/quality.ps1 -Race, focused lint, 14 Node tests and the production build passed. The existing frontend chunk size and inlineDynamicImports warnings remain. The span fuzzer ran 188494 executions over 15 seconds. Regressions cover a noncanonical varint, missing and trailing bytes, disabled packet types, split metadata, ACKs, span limits, CLI and HTTP. A development Chrome session showed the expected two-byte compression threshold and last recovery byte. The singular byte label was corrected and frontend and viewer checks repeated. Recheck on a stamped build including split headers and clearing selection.

Coverage is explicitly partial. The output shows linked byte counts and errors, stops before inventory operations and never treats foreign fields as local packet data. No retail decoder, authenticated server, CI or release checks.

The preceding clean build at 3d26688985470f779baa16f5fc8f710fc1f61952 and the archive companion built. Stamped producer and Golem MCP checks passed. A disposable Golem client spawned and captured 91 datagrams. Independent checks matched all bytes through TShark, directions, sequence numbers and ACK counts. Chrome Traffic reported 91 observations on the same filter. The first 16 preview bytes agreed with the blob and the console was clean.

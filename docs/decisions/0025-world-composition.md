# 0025 - Compose observed world state before writing the save

Use the existing reducer and verified local inputs. See [evidence](../research/world-actors-and-merge.md). Importing previous ZIPs would turn synthetic air into observations and lose sparse updates. Replaying all packets once per region would repeatedly parse unrelated data. Instead read large bodies on demand and page cold terrain through private temporary storage. Keep the capture immutable and independent of save limits.

Use explicit input order for overlays. Check identity hints and registry consistency before accepting a second flow. Apply complete replacements and individual observations at their original granularity. Isolate per-session runtime IDs and cache references. Report provenance, ambiguous data and omissions in the derivative. Different capture clocks are not a reliable ordering authority. Do not install profiles or packs.

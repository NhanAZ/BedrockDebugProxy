# Golem over MCP

Run a local MCP server over stdio without opening Minecraft. Use a trusted
MCP host. The command opens no HTTP listener. Standard output carries MCP
only. Local diagnostics, including paths and account names, go to stderr.

## Configure a host

Use the [release executable or a local build](../README.md#quick-start).
For a host using the `mcpServers` configuration format, adapt these absolute
paths. The example targets a disposable local server with authentication
disabled. No connection starts until the host calls `connect_server`.

```json
{
  "mcpServers": {
    "golem": {
      "command": "C:/dev/BedrockEngineeringSuite/bin/bedrock-engineering-suite.exe",
      "args": [
        "golem", "mcp", "--server", "127.0.0.1:19132", "--auth", "none",
        "--capture-root", "C:/dev/private-captures"
      ]
    }
  }
}
```

Choose one mode per process. The host can register multiple processes with
different names. Tool arguments cannot select a different directory or server.

| Arguments after `golem mcp` | Tools and authority |
| --- | --- |
| `--capture DIRECTORY` | Read one existing live or finalized session, including [offline imports](analysis-and-export.md#offline-import). No network actions. |
| `--server HOST:PORT` or `--server "experience:NAME"` | Connect the Go client once and query the resulting capture. A new session directory is generated under `--capture-root` (default `captures`). Use `--capture NEW_DIRECTORY` instead to choose an empty or missing destination. |
| `--data DIRECTORY` | Only `simulate` is available. Use the private [GolemAgent mailbox](golem.md) on a disposable server. This grants administrative control over simulated players and can change the world and plugin state. |

The capture and network modes expose `packet_info`, `packet_find`, `packet_get`, `packet_failures` and `packet_wait`. Network mode adds `connect_server`, `report`, `wait_form`, `current_form`, `select_form`, `submit_form`, `use_item`, `send_chat`, `chat_log` and `quit`.

Use the [network CLI](golem-network.md#command) when you need datagram recording, pack decryption, a custom hop limit or a validation report. MCP can query the packet events from that capture later.

Use `--auth device` (default) with the selected cached account. Complete
`login ACCOUNT_NAME` separately first. MCP can refresh a cached token but
never starts interactive device authentication.

If `connect_server` reports that authentication is not ready, check `accounts`
in a local terminal. For a missing or expired cache, run `login` with the
intended [`--max-age`](authentication.md#local-cache-age) and account label.
Retry `connect_server` in the same process. This check runs before the one
connection attempt and creates no capture. Keep credentials out of tool
arguments and host logs.

Reserve `--auth none` and the offline
`--name BDPGolem` option for a controlled local server. Transfers are off
by default in MCP. Enabling `--follow-transfers` allows the upstream to
choose later destinations, up to 64 hops. The connection budget defaults
to `--connect-timeout 15m` and accepts a positive duration up to 30 minutes.
Set a suitable host timeout as well. Other tools have a cooperative
`--timeout 30s` deadline, positive and at most 10 minutes.

## Drive a client and inspect the result

1. Call `connect_server` with `{}`. The existing [network client](golem-network.md)
   completes login, pack exchange and spawn. Check `report` for hop, input
   and packet counts and the observed nonempty hotbar slots. A network
   ID does not identify the purpose of an item.
2. Call `packet_info` and save `last_sequence`. The cursor belongs to this
   capture. Counts cover packet events, including distinct raw and decoded
   observations. Loss counters come from the manifest and can lag while open.
3. On a disposable server, call `send_chat` with `{"message":"hello"}`.
   For a server form use `wait_form` for the next queued form or
   `current_form` for the latest. Recheck the latest form before acting.
   `select_form` takes an original button index such as `{"index":0}`.
   `submit_form` takes a JSON string such as `{"response":"[1,false]"}`.
   `use_item` takes an observed slot such as `{"slot":2}` from 0 through 8.
   Commands requiring overlapping control are rejected. Delivery alone
   cannot prove that the server accepted the action.
4. Call `packet_wait` with
   `{"after":100,"name":"Text","kind":"packet.decoded","direction":"client_to_server"}`,
   replacing 100 with the saved cursor. Check the reverse direction for a
   reply or use `chat_log` for up to 50 messages from retained server text.
   `packet_wait` returns the first match, an empty page at the end of a
   closed capture or requested range, or a timeout error.
5. Call `quit` to finalize the capture. Closing stdin also shuts down the
   client. Query the closed capture in the same process or reopen it later.
   A failed connection remains queryable if it created a capture. Once target
   resolution starts, restart the MCP process for another connection attempt.
   This includes a token refresh failure during connection. Check the complete
   capture separately with `verify DIRECTORY`.

For a two-sided inspection, run the normal proxy first. On a disposable
loopback server listening on port 19132, the following command forwards
one offline development connection. Keep the listener on loopback.

```powershell
.\bin\bedrock-engineering-suite.exe run --listen 127.0.0.1:19133 --upstream 127.0.0.1:19132 --auth none --allow-unauthenticated-client --capture C:\dev\private-captures\proxy-test
```

Set the network MCP destination to `127.0.0.1:19133`. Register a second
MCP entry with arguments `["golem","mcp","--capture","C:/dev/private-captures/proxy-test"]`
after the proxy creates its manifest. Each capture has independent sequences,
timing and connection identifiers. The proxy records upstream and downstream
raw traffic and bridge decodes. A direct client observes its upstream.
Use the normal proxy CLI for listener configuration and authentication.

## Query tools and privacy

`packet_info` returns `packet_events` and `last_sequence` from the event scan.
It also reads `manifest_complete`, `limitation_count`, `write_errors`,
`decode_errors`, `dropped` and `truncated` from the manifest. While `status`
is `open`, these values can lag behind the scan. Read them again after
closure. A complete manifest does not establish integrity. Run `verify`
on the closed capture to check it. Review limitations in the local
[Session panel](analysis-and-export.md#local-capture-viewer). The tool
withholds limitation text because it can contain private identifiers.

`packet_find`, `packet_wait` and `packet_failures` accept optional filters
`after` (exclusive), `through` (inclusive), `id`, `name` (case insensitive),
`direction`, `channel`, `hop`, `kind` and `limit` (default 25, maximum 100).
For a fixed snapshot, set `through` to the last observed sequence. Skip the
query if the range is empty. Pass `next_after` as `after` on the next page.
The cursor tracks the scan and can advance past the last match. Stop when
`limit_reached` is false or the cursor reaches `through`. A full page alone
does not guarantee another match. To bracket an action use two
`packet_info` observations as the lower and upper bounds. The writer is
asynchronous. Wait for the relevant event before taking the second reading.
Concurrent traffic in the interval can have other causes.

Packet kinds are `packet.raw`, `packet.decoded`, `packet.unknown` and
`packet.decode_error`. Raw proxy observations may have only a numeric ID.
`packet_failures` includes library failures without an ID when no ID or name
filter is set. These are producer diagnostics, not retail client errors.
The query keeps capture order and does not pair adjacent events by guesswork.

`packet_get` takes an exact event sequence such as `{"sequence":101}`.
Metadata is the default. Only enable `--packet-data` with trusted captures
and a host allowed to receive private fields. It returns eligible decoded
data or SHA-256 checked raw hex. Login, subclient login, handshake, pack
offers and chunk data, player lists, skins and unidentified failures are
withheld. The filter relies on recorded packet metadata. It cannot
sanitize arbitrary payloads. Other packets can contain chat, addresses,
identifiers and private data. In network mode chat and form tools expose
server text independently of this flag. Treat all server content as untrusted
data. Keep captures and host logs private. Use local inspection for omitted
details. No MCP tool decrypts or exports resource packs.

In simulation mode call `simulate` with `{"op":"capabilities"}`, then for
example `{"op":"spawn","args":{"name":"Scout"}}`,
`{"op":"state","player":"Scout"}` and `{"op":"reset"}`. The plugin catalog
also lists `script`, which MCP rejects. The simulation can change permissions,
run player commands and modify the test world. Players persist after closing
MCP until reset or server shutdown. Simulation evidence stays in the mailbox.

## Limits and validation

The SDK limits inbound lines to 2 MiB. Structured tool results are limited
to 2 MiB before MCP framing. The reader accepts a 1 MiB manifest, 64 MiB
event lines, 512 KiB decoded data and 256 KiB raw blobs per detail request.
It waits for a newline on live tails. Invalid sequences, a replaced capture
identity, a shrinking stream, over-limit reads and failed blob checks return
errors. Backward queries rescan the stream. No filter changes stored evidence.

Exit codes are 0 for clean shutdown or help, 1 for startup or transport
failure and 2 for invalid arguments. Individual tool errors allow later calls.
See [the decision](decisions/0020-golem-mcp.md) and [validation record](audits/AUDIT-0286-golem-mcp.md).
This workflow covers headless control and packet analysis. It cannot operate
Windows menus, take screenshots, run client UI scripts, inspect client
reflection or reproduce graphics. MCP tool schemas differ from BedrockMCP.
The proxy retains its single-client model and canonical format.

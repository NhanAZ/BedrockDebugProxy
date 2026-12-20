# Golem network client

`golem network` joins a Bedrock server directly. You can enter requests in a
terminal, pipe JSON Lines from a program or run a scenario file. The client
uses the same pinned gophertunnel and go-raknet implementations as the proxy.
It runs without a game installation or server plugins.

Use `golem network --help` for the connection, capture and validation options.
Connection progress, capture paths and report locations go to stderr. After
spawn, read the `connect` JSON response on stdout before sending requests.

The client resolves a literal `HOST:PORT` or an `experience:NAME` selector,
authenticates when requested, completes the upstream login and resource-pack
exchange, calls `DoSpawn`, and then reads server packets into a bounded event
stream. It recognizes server text, forms, disconnects, and Transfer packets.
The `--connect-timeout` deadline applies independently to the initial
connection and every followed transfer hop, including that hop's login,
resource-pack exchange, and spawn.
Its direct dial uses the same per-connection bounded URL-pack cache as proxy
sessions, so offers that provide HTTPS pack URLs can complete before spawn.
Transfer following is enabled by default. RakNet hops preserve the previous
source address and client GUID when the transport exposes them. A NetherNet
transfer to a UUID with port zero reuses the signaling network from an
initial service NetherNet or NetherNet JSON-RPC target and dials the destination
ID directly. HTTPS NetherNet endpoint transfers still probe the advertised
endpoint and fall back to RakNet when that endpoint does not support the
transport.

After spawn, the client acknowledges a server `MovePlayer` packet when it
targets the current player's runtime ID and uses gophertunnel's `Teleport` or
`Reset` mode. The `PlayerAuthInput` response carries the server-provided
position and rotation, a new input tick, `HandledTeleport`, and `PersistSneak`.
It sets `VerticalCollision` when the packet reports `OnGround`. Other entity
IDs, ordinary movement, paused input, and a connection that is no longer
current do not trigger an acknowledgement. This supports server-directed
region changes without adding movement or transfer behavior.

For interactive AI hosts, [Golem MCP](golem-mcp.md) reuses this client
and adds live capture queries. Its fixed server mode requires an explicit
`connect_server` tool call and defaults to staying on the first server.

## Command

For an interactive session, choose an authorized `HOST:PORT` or `experience:NAME` and a new private capture directory. Use `login NAME` first for device authentication.

```powershell
.\bin\bedrock-engineering-suite.exe golem network --server "<TARGET>" --capture .\captures\interactive --follow-transfers=false
```

After the `connect` response, enter `{"op":"report"}` to inspect the session. Wait for the response before sending the next request. Finish with `{"op":"quit"}`. For a scripted spawn check, see [the one-line scenario](../README.md#connect-without-a-game-client).

| Option | Effect |
| --- | --- |
| `--server TARGET` | Required. `--upstream` is an alias. Use `--name` to change the offline name from `BDPGolem` on a controlled server. |
| `--connect-timeout` | Defaults to `15m` per hop. Use a positive duration up to `30m`. |
| `--follow-transfers=false` | Disables automatic transfer following. `--max-hops` counts the first connection and accepts 1 through 64, default 64. |
| `--input FILE` | Reads a scenario from disk. The default `-` reads stdin. Authenticate separately before piping input. |
| `--timeout` | Defaults to `30s` per operation. Use a positive duration up to `10m`. Allow more time than the requested wait or stability interval. |
| `--capture DIR` | Saves the packet stream. Required for `--raknet-datagrams` and `--decrypt-resource-packs`. |
| `--report FILE` | Saves a private summary with server text and forms. It cannot replace the capture. |
| `--validation-report FILE` | Invokes the repository report generator. Requires `--capture` and `--server-label`. |

For a file-based investigation, create a private scenario file and choose new output paths. This example uses Enchanted to illustrate a named Experience. The optional validation report requires a repository checkout and a stamped executable.

```powershell
.\bin\bedrock-engineering-suite.exe golem network `
    --server "experience:Enchanted [Skyblock]" `
    --auth device `
    --report .local\golem-network\enchanted.json `
    --capture .local\golem-network\enchanted-capture `
    --decrypt-resource-packs `
    --timeout 90s `
    --validation-report validation\local\Enchanted.golem.json `
    --server-label Enchanted `
    --validation-result incomplete `
    --input .local\golem-network\enchanted.jsonl
```

Use `--auth none` only for an operator-controlled local server with
authentication disabled. The default `device` mode checks the selected
account's [local cache age](authentication.md#local-cache-age) at startup,
just like `run`. An expired cache requires device authentication. Check
`accounts` before unattended scenarios. Authentication instructions go to
stderr. Keep them private and separate from JSON responses.

The report path must not already exist. Reports are created with mode `0600`
and include server-sent form JSON, so keep them private. Do not upload a report
or paste its form data into a public issue without reviewing it first.

## Scenario JSON Lines

After a successful connection the command writes a `connect` response,
then opens the scenario input. Check the file path before starting the
command. A missing input file can fail after login and spawn. Read the
JSON responses for executed operations and check the process exit code.
Blank lines are ignored. The client rejects unknown fields, oversized fields,
invalid JSON and unsupported operations before executing the request.

The example below assumes a test server that sends two successive forms.
Check the actual form and button indexes on your server before running it.
A session without forms can use `report` and `quit` alone.

```jsonl
{"op":"wait_form","id":"hub"}
{"op":"select_form","id":"choose-mines","index":0}
{"op":"wait_form","id":"nested"}
{"op":"select_form","id":"choose-hop","index":0}
{"op":"wait","duration":"5s"}
{"op":"stability","duration":"30s"}
{"op":"report"}
{"op":"quit"}
```

The client supports the following operations.

- `wait_form` waits for the next server-sent form and returns its bounded
  metadata, selectable buttons, and raw JSON. It reads both `buttons` forms
  and `elements` forms while retaining the server's original element indexes.
- `current_form` returns the latest form without consuming an event.
- `select_form` submits an original button index from the latest form. It is
  intended for menu forms and rejects indexes that do not identify an observed
  selectable button.
- `submit_form` submits a caller-supplied JSON response for the latest form.
  This is needed for custom and modal forms. The response is validated as JSON
  and capped at 1 MiB.
- `use_item` selects a nonempty hotbar slot from inventory packets already
  observed by this connection and sends a click-in-air item interaction. Slots
  are limited to 0 through 8. The operation does not move the player or click an
  entity. Inspect the current capture to identify the slot and item before
  using it.
- `chat` sends one client chat message. Server replies appear as later text
  events.
- `wait` lets the reader continue collecting events for a bounded duration.
- `stability` waits for a bounded post-spawn window while the client sends a
  stationary `PlayerAuthInput` heartbeat, then returns the report and fails if
  no client input packet was emitted.
- `observe` waits and returns the current report snapshot.
- `report` returns the current report snapshot immediately.
- `quit` closes the session and stops the scenario.

When `--capture` is provided, the command writes the canonical
`bedrockdebugproxy.capture.v1` directory. It retains post-transport Bedrock
packet payloads and decoded packet views in both directions, connection and
spawn lifecycle evidence, bounded GameData, and resource-pack archives. Add
`--decrypt-resource-packs` to derive a plaintext archive and `contents.json`
from supported encrypted offers using keys supplied on that connection.
The original encrypted archive remains the authoritative local evidence.
[Release validation](validation.md) requires this option and successful
decryption of every encrypted offer.

Run `--validation-report` from the repository root with `pwsh` on the path. It invokes
`tools/create-validation-report.ps1` after the capture closes. The command
automatically supplies `cli_session` and `authenticated_upstream` from
observed evidence. It adds `post_spawn_stability=pass` only when the scenario
explicitly completes the stability operation. Use repeated
`--validation-check` options for other review facts. The default result is
`incomplete`. `--validation-result pass` is rejected unless every required
automatic and manual gate passes. The release scenario can contain only
`{"op":"quit"}` because login, packs, and spawn finish before scenario input
is read. The binary must be built with `tools/build.ps1` so the capture
contains the exact Git revision required by the report generator.

## Enchanted workflow

Use the following steps only for a separate authorized route investigation. For [release validation](validation.md), close at Hub spawn with `{"op":"quit"}`. Do not select a child or wait for a stability interval.

The network client does not assume that Enchanted has a fixed child count or a
fixed hop count. A scenario should inspect the form returned after Hub spawn,
select an observed top-level entry, and inspect the next form if the selection
returns another form. When the server emits `Transfer`, the default client
follows it, completes the next login and resource-pack exchange, and emits a
new `session.spawned` event with the next hop number. A route-specific scenario
can then wait for another form or observe the terminal server.

The route matrix remains an agent responsibility. Return to Hub by starting a
fresh session before testing the next top-level entry. A maintenance/status
entry, a navigation entry, a direct route, and a selection without Transfer
are valid observed outcomes and must be classified from the returned events.

## Report boundary

The supplemental report schema is `bedrockdebugproxy.golem.network.v1`. It
contains bounded event counts, packet type counts, forms, transfers, text
messages, resource-pack count, hop count, spawn state, stationary
client-input count and rate, and errors. It intentionally does not contain
raw packet bytes, authentication tokens, or decrypted pack contents.

The canonical capture and validation-report options make the Go network
client a release-report producer. The release gate reviews the report and its
capture for authentication, completed pack exchange and decryption, spawn,
bidirectional decoded traffic, clean closure, integrity, and errors. It does
not require a post-spawn wait or lobby interaction. The client also provides a
stationary `PlayerAuthInput` heartbeat and scenario-driven forms, observed
hotbar item use, chat, and transfer following for separate investigations. It
does not claim full retail-client movement, inventory management, combat,
block interaction, or rendering gameplay.

## Security and limits

The client treats server form data, text, packet types, transfer targets, and
scenario JSON as untrusted input. It validates transfer host and port, except
for the narrowly scoped UUID plus zero-port destination on an already resolved
service NetherNet transport. It limits forms and messages, bounds retained
events, refuses an event-buffer overflow, limits transfer hops to 64, and never
constructs a shell command from scenario data. The client does not mutate,
replay, inject, or drop packets.

Use a disposable account and keep reports and local captures separate from
public source. `--auth none` is for local development only. Public-server
validation remains subject to the existing server policies and release
workflow.

## RakNet datagrams

Add `--raknet-datagrams` with `--capture` for private UDP observations, including ping and handshake traffic on supported RakNet hops. It is off by default. Additional writes can increase disk usage and affect timing. See [socket scope](capture-format.md#raknet-socket-observations).

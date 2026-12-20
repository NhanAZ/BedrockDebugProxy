# Golem CLI for server-side player simulation

Use `golem --data` to simulate one or more players on a disposable server. You can test gameplay rules, permissions, commands, forms, inventory transactions and interactions with the world. Tests can exercise built-in server behavior, plugins or both.

- [Control players interactively](#interactive-agent-control) and choose actions from the observed state.
- [Configure personalities and autonomy](#personalities-and-autonomy) to observe several players acting independently.
- [Run repeatable scenarios](#scenarios-and-assertions) and check outcomes with `assert` or `waitFor`.
- [Subscribe to events](#events-and-plugin-specific-tests) to see which actions reached the server and whether handlers cancelled them.

Simulated players run inside the server. Their [journal](#evidence-and-limits) records actions and results. Use [Golem network](golem-network.md) to observe a Bedrock connection, login and spawn. [Release validation](validation.md) uses the Go protocol client.

This is an administrative development tool. Use a disposable server and world. The companion can change player permissions, inventories, blocks and plugin state. Anyone who can write its data directory can control these simulated players and run trusted PHP tests with plugin-level authority. Keep that directory private. Normal proxy commands do not enable this facility.

[Golem MCP](golem-mcp.md) in simulation mode exposes `simulate` and excludes PHP script execution.

## Installation

Choose a test server that can load both plugins. The instructions below describe the Golem runtime patch for PocketMine-MP and Axolotl-PM. Check the plugin versions and run `capabilities` before relying on a particular action.

Use the PHP binary required by your server and install the standalone
[GolemAgent plugin](https://github.com/NhanAZ-Plugins/GolemAgent) alongside the
pinned Golem runtime. The plugin is maintained outside Bedrock Engineering Suite so
the Go protocol client and the optional PocketMine/Axolotl companion have
independent release lifecycles.

Build the two PHAR files from clean pinned checkouts. The output paths must
not already exist.

```powershell
New-Item -ItemType Directory -Force .local/golem-build | Out-Null
git clone https://github.com/NhanAZ-Plugins/GolemAgent.git .local/golem-agent
git clone https://github.com/achedon12/golem.git .local/golem-build/runtime
git -C .local/golem-build/runtime checkout --detach 18c86ea25b1d67fa9ceb6079c46ade2f8f99fc31
$patch = (Resolve-Path .local/golem-agent/golem-0.7.0.patch).Path
git -C .local/golem-build/runtime apply --check $patch
git -C .local/golem-build/runtime apply $patch
php -d phar.readonly=0 .local/golem-build/runtime/.github/scripts/build-phar.php .local/golem-build/Golem.phar
php -d phar.readonly=0 .local/golem-agent/build.php .local/golem-build/GolemAgent.phar
```

Copy both PHAR files into the disposable server's plugins directory and start it. GolemAgent verifies the runtime source against `runtime-lock.json`. A mismatch disables the companion with an error. The patch supports the current Axolotl resource-pack response enum and the legacy PocketMine constant. It affects only simulation, not network pack negotiation.

Find GolemAgent's data directory. With current server defaults it is `SERVER_DATA/plugin_data/GolemAgent`. Servers configured for legacy plugin data may use `PLUGINS/GolemAgent`. Successful startup creates `ready.json`, `requests`, `responses`, and `scripts` there. Use that directory for `--data`.

```powershell
go build -o bin/bedrock-engineering-suite.exe ./cmd/bedrock-engineering-suite
$data = 'C:/dev-server/plugin_data/GolemAgent'
bin/bedrock-engineering-suite.exe golem --data $data --request '{"op":"capabilities"}'
bin/bedrock-engineering-suite.exe golem --data $data --request '{"op":"spawn","args":{"name":"AgentOne"}}'
bin/bedrock-engineering-suite.exe golem --data $data --request '{"op":"chat","player":"AgentOne","args":{"message":"/help"}}'
bin/bedrock-engineering-suite.exe golem --data $data --request '{"op":"messages","player":"AgentOne"}'
```

Player names are case insensitive. Names belonging to online players, saved players or operators are rejected. Players persist across CLI invocations. `reset` disconnects all companion-owned players and removes operator status granted through the factory. A rejected or interrupted spawn also resets the companion-owned players to prevent a half-created session from leaking.

## CLI and JSON contract

```text
bedrock-engineering-suite golem --data DIRECTORY [--request JSON | --input FILE] [--timeout 30s]
```

Input defaults to stdin. `--request` supplies one JSON object. `--input` supplies a JSON Lines scenario. They are mutually exclusive. Blank lines are ignored. A scenario stops on the first failed response. Exit 0 means all submitted requests succeeded, exit 1 means a runtime, transport or assertion failure, and exit 2 means invalid CLI or JSON input. Check the resulting server state with assertions. A request can succeed even when a handler cancels the underlying interaction.

Each request has `op`, optional `id`, optional `player`, and an `args` object. Unknown top-level fields and action arguments fail. `capabilities` returns the exact action and argument catalog from the running server. Numeric booleans and string numbers are not coerced into typed arguments.

Each response contains schema `bedrockdebugproxy.golem.v1`, boot identity, transport request UUID, caller ID, `ok`, server `tick`, and either `result` or `error`. Stdout contains only these JSON responses. CLI diagnostics go to stderr. Use the optional ID to correlate requests and responses. The CLI generates a fresh transport UUID for each request and uses it as the caller ID when none is supplied.

The per-request wall-clock timeout defaults to 30 seconds and must be greater than zero and at most 10 minutes. Tick-based waits advance with the server scheduler and do not block the main thread. Requests are claimed once and never retried automatically. Expired, cancelled or previous-boot requests do not execute. An active timeout resets simulated players and cancels its coroutine. Effects already performed in the world or other plugins are not rolled back. A later completion cannot complete another request.

Only one request runs at a time. Multiple CLI processes may enqueue requests, but ordering between those processes is unspecified. Use one scenario for deterministic action ordering. Arbitrary trusted PHP code can block the server thread or perform irreversible actions, so its wall-clock deadline is cooperative. The CLI still exits at its deadline, but it cannot preempt PHP code running inside the server.

## Actions

Use `args.name` to spawn a player and `player` to target an existing player. Session operations such as `list` and `reset` apply across the simulation. Check `capabilities` for the arguments of each action.

| Family | Actions and arguments |
| --- | --- |
| Lifecycle | `spawn` with `args.name`, `list`, `isOnline`, `isAlive`, `quit` with optional `reason`, `disconnectReason`, `respawn`, `reset` |
| Chat and commands | `chat` with `message`, `command` with `command`, `messages`, `rawMessages`, `lastMessage` |
| Permissions and setup | `op`, `deop`, `grant` with `permission` and optional boolean `value`, `deny` with `permission`, `gamemode` with `mode` |
| Movement | `teleport` and `walkTo` with `x`, `y`, `z`, `walk` with relative `x`, `z`, optional `speed` for walking, `jump`, `sneak`, `sprint`, `look` with `yaw`, `pitch`, `position` |
| Blocks and entities | `breakBlock` and `interactBlock` with `x`, `y`, `z` and optional `face` for interaction, `useItem`, `attack`, `interactEntity` with a golem name or entity ID in `target` |
| Inventories | `give`, `hold` with parser `item` name and optional `count`, `setSlot` with `slot`, `item`, optional `count`, `inventory`, `window`, `waitForWindow` with optional `ticks`, `clickSlot` with `slot`, `closeWindow` |
| Forms | `formData`, `submitForm` with JSON `data`, `clickButton` with button index or label, `closeForm` |
| Player state | `state`, `health`, `hunger` with optional numeric `value`, `kill`, `respawn` |
| Output | `titles`, `subtitles`, `actionBars`, `popups`, `tips`, `toasts`, `scoreboard`, `bossBar`, `sounds`, `packets` with optional packet `class`, `clearInbox` |
| Tests | `assert`, `waitFor`, `wait`, `subscribe`, `events`, `script` |
| Interactive control | `move` with `x`, `y`, `z`, optional `speed`, `stop`, `placeBlock` with clicked block `x`, `y`, `z` and optional `face` |
| Personality | `personality` with optional `profile`, `seed`, `traits`, `autonomy` with optional `enabled`, `ticks`, `radius`, `combatTarget` |

`chat` uses the player chat path, including slash commands and chat preprocess behavior. `command` directly dispatches a command as the player. Choose `chat` to test typed command events. `give`, `setSlot`, `op`, `teleport`, health and hunger setters are test setup through server APIs. They do not simulate survival acquisition or a network client request. `clickSlot` executes a real server inventory transaction. Block, entity, movement and form operations use the runtime's Player methods and respect applicable plugin cancellation.

`walkTo` uses the runtime's simple collision and gravity model. Its target height is ignored, as documented upstream. It does not implement swimming, ladder climbing, or complete client physics. Entity interaction returns whether the entity handled it. A generic player target may legitimately return false.

## Interactive agent control

An agent can start `bedrock-engineering-suite golem --data DIRECTORY`, keep stdin/stdout open, write one JSON line, read its response, inspect the result and decide what to write next. Output is emitted for each request before the next input line is required. Each line must end with a newline. Requests are sequential. EOF ends the CLI but leaves owned players online. A later CLI process can list and control the same players. Errors end that CLI process without silently retrying a potentially completed action.

For example, send these requests individually, choosing the next one only after observing the response:

```jsonl
{"id":"join","op":"spawn","args":{"name":"Scout","profile":"curious","seed":42}}
{"id":"observe","op":"state","player":"Scout"}
{"id":"start-moving","op":"move","player":"Scout","args":{"x":260,"y":4,"z":256,"speed":3}}
{"id":"observe-moving","op":"state","player":"Scout"}
{"id":"take-control","op":"stop","player":"Scout"}
{"id":"speak","op":"chat","player":"Scout","args":{"message":"Ready for the next test."}}
```

Choose movement coordinates from the observed world. `move` starts movement and returns immediately. `state.behaviour.movement.status` is `pending`, `arrived`, `failed`, `cancelled` or `idle`. Failure details remain in `error` and the journal. Another `move` replaces the destination and `stop` cancels it. Completion of the old movement cannot complete the replacement. `walk` and `walkTo` continue to wait for arrival for sequential tests. A pending blocking request occupies the mailbox, so use `move` when observation or intervention must remain available during movement.

Direct actions take control from autonomous behaviour and cancel its pending movement. Reading state, events, output, forms or inventories does not pause it. `wait`, `assert` and `waitFor` also leave autonomy running. `personality` or `autonomy` without arguments reads configuration. A personality change stops autonomy. `stop` and `autonomy` with `enabled: false` stop controller-owned movement. Arbitrary trusted PHP code can manipulate Player state directly and is responsible for coordinating its own actions.

Once under manual control, chat, jump, sprint and interactions can run while a nonblocking manual move continues. A new movement destination, teleport, stop or lifecycle action replaces or cancels that movement. Sprint toggles player state. Use `move.speed` to choose the actual movement speed, since the underlying runtime does not infer it from the sprint flag.

`placeBlock` requires a block item in hand, supplied with `hold` or an inventory action. Coordinates identify the existing block clicked, and `face` selects its face, defaulting to UP (1). It uses the Player interaction path, so permissions, plugin cancellation and interactive blocks still apply. Sneak when the test requires placement against an interactive block. The returned boolean indicates accepted interaction. Assert the resulting world state with a trusted script when proving placement. It does not bypass the inventory or directly overwrite a world block.

## Personalities and autonomy

Every spawned Golem gets an independent seed and personality. `spawn` accepts optional `profile`, `seed` and `traits`. Available profiles are `balanced`, `calm`, `curious`, `bold` and `social`, also exposed by `capabilities`. An omitted seed is generated and recorded. An omitted profile is balanced. Each non-overridden trait varies by at most 0.1 around its profile baseline, using that seed, so actors are individually distinct. Traits are numeric from 0 to 1:

| Trait | Effect |
| --- | --- |
| `pace` | Walk speed, sprint preference and delay between decisions |
| `curiosity` | Exploration frequency and jumping after a blocked route |
| `sociability` | Greeting nearby owned Golems, limited to once per 200 ticks |
| `boldness` | Defend or retreat after damage. Low health always favors retreat |

```jsonl
{"op":"personality","player":"Scout","args":{"profile":"curious","seed":42,"traits":{"curiosity":0.9,"sociability":0.3}}}
{"op":"autonomy","player":"Scout","args":{"enabled":true,"ticks":400,"radius":8}}
{"op":"state","player":"Scout"}
{"op":"autonomy","player":"Scout","args":{"enabled":false}}
```

Autonomy is opt-in and runs on the server scheduler, not in the CLI. It defaults to 200 ticks with an 8-block home radius. The accepted ranges are 1-12000 ticks and 1-32 blocks. Closing the CLI does not stop autonomy before its deadline. It stops on expiry, death, disconnect, world change, reset, manual intervention or a behaviour error. Each decision and movement error is retained in the simulation journal. State includes the personality, home, deadline, last action, decision count and movement result.

The lightweight policy senses nearby owned Golems, damage, blocked movement and local terrain. It wanders in short segments, looks around, greets, jumps in place when blocked, retreats or responds to an attack. Proposed routes check loaded chunks, solid ground, headroom and liquid at the feet. It avoids unsupported ground instead of pathfinding through arbitrary obstacles. The home radius bounds proposed destinations, not external teleports, knockback or changes made by another plugin. This is a limited heuristic, not full Minecraft navigation or a human-level AI.

Autonomous combat is disabled unless `combatTarget` names another online companion-owned Golem. A sufficiently bold actor may retaliate against that specific attacker within three blocks. Other damage leads to avoidance. Autonomous behaviour does not break/place blocks or operate menus on its own. Direct CLI actions and trusted tests provide those interactions without uncontrolled world edits. Read-only status does not imply a world snapshot is frozen while autonomy runs.

The same profile, seed, trait overrides and sequence of observations produce the same personality choices. Complete world execution is not guaranteed identical when plugin timing, event order, peers or terrain differ. Record both the seed and journal. Changing only a profile or seed rebuilds traits from that profile. Explicit overrides are needed to preserve custom values across a change.

## Scenarios and assertions

Scenarios are optional. Use [interactive control](#interactive-agent-control) to choose each action after observing the server.

Save a scenario as `scenario.jsonl` and run it with `--input scenario.jsonl`. Start with a dedicated test session because `reset` disconnects all players owned by the companion.

This example inspects two players using built-in server operations. It requires no additional gameplay plugin. The companion repository also includes a two-player example in `examples/basic.jsonl`.

```jsonl
{"op":"spawn","args":{"name":"Scout"}}
{"op":"spawn","args":{"name":"Builder"}}
{"op":"list"}
{"op":"position","player":"Scout"}
{"op":"inventory","player":"Builder"}
{"op":"reset"}
```

For a test with assertions, the following example opens a plugin menu and checks the response. Adapt the command, button and expected text to the installed plugin.

```jsonl
{"id":"join","op":"spawn","args":{"name":"AgentOne"}}
{"id":"menu","op":"chat","player":"AgentOne","args":{"message":"/menu"}}
{"id":"form","op":"formData","player":"AgentOne"}
{"id":"choose","op":"clickButton","player":"AgentOne","args":{"button":"Confirm"}}
{"id":"check","op":"waitFor","player":"AgentOne","args":{"path":"messages","contains":"Confirmed","ticks":100}}
{"id":"cleanup","op":"reset"}
```

`assert` reads `state` and follows a dot-separated path, then checks `equals` or `contains`. `contains` means an exact array element or a substring of a string. `waitFor` repeats the same assertion each tick, defaulting to 100 ticks. `wait` pauses for a given number of ticks, defaulting to one. Use `clearInbox` deliberately between phases to avoid matching stale messages. If a scenario fails, its remaining steps, including reset, are not executed. Send a separate reset after inspecting evidence or use a trusted script with `finally` cleanup.

## Events and plugin-specific tests

Subscribe before the action under test. Custom autoloadable plugin event classes work too.

```jsonl
{"op":"subscribe","args":{"class":"pocketmine\\event\\block\\BlockBreakEvent"}}
{"op":"events","args":{"after":0}}
```

Subscriptions run at MONITOR priority and include cancelled events. The event response carries a monotonically increasing event sequence, concrete class, tick, cancellation state, and common getters when available. `after` is an exclusive cursor and `next` is the next cursor to use. This is a documented projection, not a dump of every private field. Overlapping parent and child subscriptions may observe the same event more than once. Use exact classes when counting events. A later MONITOR handler can still modify cancellation state, so the snapshot means state at this observer's position in the handler order.

For assertions on arbitrary custom fields, register a listener in a trusted PHP test and inspect the original event object. The same route exposes the complete Golem `player()` API, worlds, entities, inventories, effects, plugin services, scheduling and other server APIs without requiring a new JSON action for each plugin.

Place trusted PHP files in GolemAgent's `scripts` directory. Each returns a closure accepting `Agent $agent` and a params value. It may return JSON-compatible data, a Golem Deferred, or a generator yielding Deferred or PocketMine Promise values. `clock()->wait()` and `clock()->until()` provide cancellable-by-coroutine tick waits. The helper `golem(NAME)` returns the simulation object. Return a focused projection rather than a whole world or plugin object.

```php
<?php
use BedrockDebugProxy\GolemAgent\Agent;
return static function(Agent $agent, array $params): Generator {
    $golem = yield $agent->dispatch(['op' => 'spawn', 'args' => ['name' => 'Probe']]);
    try {
        $golem->chat('/your-plugin-command');
        yield $agent->clock()->wait(5);
        if (!$golem->player()->hasPermission($params['permission'])) {
            throw new RuntimeException('Expected plugin permission');
        }
        return ['passed' => true, 'messages' => $golem->messages()];
    } finally {
        $agent->dispatch(['op' => 'reset']);
    }
};
```

Invoke with `{"op":"script","args":{"file":"test.php","params":{"permission":"example.use"}}}`. Scripts are trusted plugin code, not sandboxed code. Their exact source and SHA-256 are retained in the simulation journal. Do not put credentials into tests. Path traversal and scripts outside the configured scripts directory are rejected.

## Evidence and limits

The companion retains claimed request files, response files and an append-only `journal-BOOT.jsonl`. Journal rows contain schema, boot, ordered sequence, UTC time, monotonic elapsed nanoseconds and server tick. They record runtime identity, explicit limits, requests, results, subscribed event projections and executed test source. They are simulation evidence and cannot be passed to the proxy's capture verifier or pack importer.

The limits are explicit. Requests, responses, and script sources are at most 1 MiB each. Each boot journal is at most 256 MiB. The companion allows 32 owned players, 256 event subscriptions, 16384 packets per player inbox and 4096 event projections in memory. An expired event cursor fails instead of silently returning a partial history. Complete subscribed event projections remain in the journal. Object views reject depth beyond 12 and collections beyond 16384 entries. Limits produce errors rather than successful truncated results. Reaching a runtime journal or inbox bound disables the companion and closes its players.

Inboxes and packet objects remain in runtime memory until `clearInbox`, `reset`, quit cleanup or shutdown. They are not automatically copied into the journal. Read the outputs you need before clearing them. `packets` results include synthetic server-encoded packet bytes in base64 alongside public fields. These bytes were encoded from simulation objects and were not received over a real network. Binary strings in other views are tagged base64. Large packet queries must be filtered or projected in a script.

There is no real Xbox handshake, client rendering, pack transfer, transport capture, or retail gameplay proof. PlayerPreLoginEvent is skipped by the runtime. The existing observation proxy is still the appropriate tool for real network behavior. This implementation does not claim every possible third-party plugin or Minecraft action works. It exposes all reviewed Golem action families and the full trusted server API for additional tests, with observed limits reported explicitly.

## Validation

The normal `tools/quality.ps1` gate tests the Go mailbox and CLI. When PHP is installed it also checks companion syntax, deterministic personality regressions and packaging. A PHP-less environment skips that optional companion check explicitly. The full server suite requires an isolated server and is separate from the network proxy gate.

Copy `tests/smoke.php` from the companion repository into the companion's
scripts directory, then run:

```powershell
bin/bedrock-engineering-suite.exe golem --data $data --timeout 60s --request '{"op":"script","args":{"file":"smoke.php"}}'
```

This fixture changes a small flat-world area and exercises player actions, event delivery, negative inputs, forms, inventory transactions, HUD observations and cleanup. Use it only in a disposable world. See the commit audit for the exact server revision and verified results. Real network login, public-server checks and retail gameplay are not part of this local simulation feature's evidence.

For reproducible Go-to-PHP integration checks, set `BDP_GOLEM_TEST_DATA` to the absolute data directory of that disposable companion and `BDP_GOLEM_TEST_FIXTURES` to the standalone companion checkout. Run these commands sequentially because both tests control the same owned players:

```powershell
$env:BDP_GOLEM_TEST_FIXTURES = (Resolve-Path .local/golem-agent).Path
$env:BDP_GOLEM_TEST_DATA = (Resolve-Path C:/dev-server/plugin_data/GolemAgent).Path
go test -count=1 -run TestDevelopmentServerIntegration -v ./internal/golem
go test -count=1 -run TestGolemInteractiveServerControl -v ./cmd/bedrock-engineering-suite
```

The first copies and runs both `smoke.php` and `behaviour-smoke.php`, then checks that an expired request cannot complete a later request. The second keeps stdin open, chooses movement from observed coordinates, reads state during movement, stops it, chats, closes the CLI and controls the same player through another invocation. Without both environment variables these server-dependent tests are skipped explicitly. Unset the variables after testing.

### Development plugin validation

An isolated Axolotl-PM development server was also exercised with existing plugin PHARs. The [real-plugin validation audit](audits/AUDIT-0217-golem-real-plugin-validation.md) records the exact artifacts, commands, observed effects and compatibility failures. These checks cover server-side plugin behavior through the CLI, not a real Bedrock network client or resource-pack rendering.

# Authentication accounts

Bedrock Engineering Suite keeps Microsoft authentication in per-user local cache files. The proxy, Golem network CLI and MCP network mode use the selected default account for `--auth device`. Run `login NAME` in a terminal before starting a host or piping a scenario into stdin. Keep labels private because they can appear in diagnostics and capture metadata.

The proxy authenticates each side separately. `--auth` controls its upstream connection. `--allow-unauthenticated-client` turns off Xbox authentication for the downstream client. Keep the default checks enabled. Reserve offline settings for a controlled local test server.

For a quick command overview, run `bedrock-engineering-suite help`. Use `bedrock-engineering-suite help login` or `bedrock-engineering-suite help rename` for one account command's short workflow.

## First login

The first interactive authentication must have a local account label. This prevents a new installation from silently assigning the token to the synthetic `default` profile. Start `run` or `golem network` interactively, or run `login` directly. A non-interactive first connection and MCP require prior setup in a terminal.

```powershell
.\bin\bedrock-engineering-suite.exe login
```

When no account exists, the terminal asks you to choose a local account label. Entering a non-empty label is required and the first successful account becomes the default. If accounts already exist, pressing Enter at this prompt reauthenticates the selected default instead.

After login, start the proxy with the selected account.

```powershell
.\bin\bedrock-engineering-suite.exe run --upstream "<UPSTREAM>" --auth device
```

All three clients can refresh a usable cached token. If refresh fails, the proxy and network CLI can start device authentication. MCP requires a separate terminal login.

## Multiple accounts

Use local labels to manage accounts. The examples below are independent.

```powershell
# Add or reauthenticate an account.
.\bin\bedrock-engineering-suite.exe login TestAccount

# See the selected account and cache state.
.\bin\bedrock-engineering-suite.exe accounts

# Select the default account for proxy and Golem device authentication.
.\bin\bedrock-engineering-suite.exe use TestAccount

# Rename a legacy default cache without reauthenticating it.
.\bin\bedrock-engineering-suite.exe rename default ExampleAccount

# Sign out the default account, or name another account explicitly.
.\bin\bedrock-engineering-suite.exe logout
.\bin\bedrock-engineering-suite.exe logout OtherAccount
```

`login` without a label prompts for a label in an interactive terminal. A non-empty label adds or reauthenticates that profile. Pressing Enter is allowed only after at least one account exists, and reauthenticates the current default. The first successful account becomes the default. `use` changes only the local selection. `logout` removes only the selected account's local token cache. If the default is removed while another account remains, the remaining account with the stable first label becomes the default.

`rename OLD_ACCOUNT NEW_ACCOUNT` moves an existing local cache and preserves its token, local cache-age policy, and selected-default state. It refuses an existing destination, including a cache file absent from the account registry. This is useful for converting the legacy `default` cache to a meaningful label without signing in again. The label is local metadata and is not verified against the Microsoft or Minecraft identity in the token.

Account labels are local names, not claims about the Minecraft username inside the token. The account registry never stores access or refresh token values.

Authenticated `run` output and the capture viewer show the selected local account label for the session. This is a convenience label from the local account registry, not a verification of the Microsoft or Minecraft identity.

## Local cache age

`accounts` marks the selected label with `(default)`. Each account has a cache state and any configured `--max-age`. Local expiry and access token expiry appear on separate lines when available. The former controls when this client requests authentication again. The latter belongs to the provider.

When `login` runs in a terminal without `--max-age`, it asks for a local cache age. Press Enter for no local limit, or enter a value such as `7d`. This is the low-friction default. Non-interactive login uses no local limit automatically so scripts do not wait for input.

An optional local maximum cache age can require device authentication again even if the provider could still refresh the token.

```powershell
.\bin\bedrock-engineering-suite.exe login --max-age 7d TestAccount
```

`--max-age` is a `login` option stored per account. Use a positive duration in whole seconds, such as `168h` or `7d`. Fractional seconds such as `500ms` or `1.5s` are rejected. `none` and `0` remove the local limit. This setting does not change Microsoft's token lifetime.

With `--auth device`, the client checks the selected account at session setup. The deadline is the token file's modification time plus its configured limit. Reusing an unchanged token leaves the deadline intact. Writing a changed token after a successful refresh starts a new interval. Reaching the deadline does not disconnect an active session.

| Client | At or beyond the deadline |
| --- | --- |
| `run` including `--packs-only` | Requires fresh device authentication. The old cache stays in place until authentication succeeds. |
| `golem network` | Uses the same policy. Watch stderr for login instructions. Stdout remains available for scenario responses. |
| `golem mcp --server` | `connect_server` returns a tool error before creating a capture. Sign in locally and retry the tool in the same process. |

Run `accounts` to see the selected account, its configured `--max-age` when limited and the local deadline when available. A negative or unrepresentable age in the registry is rejected. A legacy cache without a configured limit still works.

To renew a limited account for MCP, repeat the intended limit when running `login`. For example, if `accounts` shows `--max-age 168h0m0s`, use `login --max-age 7d TestAccount` with the actual local label. Omitting the limit in a non-interactive login or accepting the empty age prompt clears it. Never give an MCP host a device code or token.

`--auth none`, read-only capture queries and server-side simulation do not use the Microsoft account cache.

## Storage and privacy

On Windows, the single-account cache is `%AppData%\BedrockEngineeringSuite\auth-token.json`. Additional named accounts use `%AppData%\BedrockEngineeringSuite\accounts\<label>.json`, and the local selection is in `%AppData%\BedrockEngineeringSuite\accounts.json`. The first launch after the project rename moves the previous `%AppData%\BedrockDebugProxy` directory when the new directory does not exist. Existing legacy caches continue to work as the `default` account without a migration prompt. A new installation with no cache cannot create an unnamed `default` profile through an interactive first login.

These files contain Microsoft authentication secrets. They are written with user-only permissions where the platform supports them, are ignored by Git, and must not be copied into captures, issues, logs, or commits. `logout` removes the local cache but does not revoke the Microsoft session or sign out other Microsoft applications.

Microsoft token lifetime references reviewed on 2026-09-22:

- [Access tokens](https://learn.microsoft.com/en-us/entra/identity-platform/access-tokens)
- [Refresh tokens](https://learn.microsoft.com/en-us/entra/identity-platform/refresh-tokens)
- [OAuth 2.0 device authorization grant](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-device-code)

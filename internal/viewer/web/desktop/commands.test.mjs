import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { join } from "node:path";
import { groups, build, defaults, formats } from "./forms.ts";

const directory = process.env.BDP_DESKTOP_BIN;
function help(command, archive = false) {
  return execFileSync(
    join(directory, archive ? "bedrock-pack-archive.exe" : "bedrock-engineering-suite.exe"),
    archive ? [command, "--help"] : ["help", ...command.split(" ").filter(Boolean)],
    { encoding: "utf8", windowsHide: true },
  );
}

test("every public CLI command has a desktop workflow", () => {
  const commands = [
    ...help("")
      .split("Command syntax")[0]
      .matchAll(/^  ([a-z]+(?: [a-z]+)?) /gm),
  ].map((m) => m[1]);
  assert.ok(commands.includes("golem mcp"));
  for (const command of commands) assert.ok(Object.hasOwn(groups, command), command);
});
for (const [command, sections] of Object.entries(groups)) {
  if (command === "help") continue;
  test(command + " exposes the options in bundled help", () => {
    const archive = command === "archive" || command === "fetch";
    const text = help(command, archive);
    const flags = new Set([...text.matchAll(/^  --([\w-]+)/gm)].map((m) => m[1]));
    const fields = new Set(
      sections.flatMap(([, fields]) => fields.map((f) => f.key)).filter((k) => !k.startsWith("$")),
    );
    if (command === "run") fields.add("packs-only");
    if (command === "golem network") fields.add("upstream"); // alias of --server
    if (archive) fields.add("bedrock-engineering-suite"); // fixed sibling
    assert.deepEqual(fields, flags);
    if (command === "inspect") {
      const supported = text
        .split("Formats")[1]
        .split("Reconstruction")[0]
        .split("\n")
        .filter((l) => /^  [a-z]/.test(l))
        .flatMap((l) => l.trim().split(/  +/)[0].split(", "));
      assert.deepEqual(formats, supported);
    }
  });
}
test("hidden options do not leak between modes", () => {
  const run = build(
    "run",
    { upstream: "localhost:19132", listen: "old", "packs-only": "true", "follow-transfers": "true" },
    "C:\\captures",
  );
  assert.equal(run.Args.length, 3);
  assert.ok(run.Args.includes("--packs-only"));
  const mcp = build(
    "golem mcp",
    { $mode: "Simulation", data: "mailbox", capture: "old", server: "old", "packet-data": "true" },
    "",
  );
  assert.deepEqual(mcp.Args, ["--data=mailbox"]);
  assert.deepEqual(
    build("golem network", { ...defaults("golem network"), "follow-transfers": "" }, "").Args,
    ["--follow-transfers=false"],
  );
  assert.deepEqual(build("fetch", { target: "experience:A B\nexperience:C", "keep-captures": "" }, "").Args, [
    "--target=experience:A B",
    "--target=experience:C",
    "--keep-captures=false",
  ]);
  assert.deepEqual(build("login", { $account: "my account", "max-age": "7d" }, "").Args, [
    "--max-age=7d",
    "--",
    "my account",
  ]);
  assert.equal(build("archive", { $external: "true" }, "").ExternalVerifier, true);
});

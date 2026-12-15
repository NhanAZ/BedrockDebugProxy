import type { Request } from "./bridge";
export type Values = Record<string, string>;
export type Field = { key: string; label: string; kind: string; hint?: string; choices?: string[] };
export type Group = [string, Field[]];
export const f = (key: string, label: string, kind = "text", hint?: string): Field => ({
  key,
  label,
  kind,
  hint,
});
const pick = (key: string, label: string, ...choices: string[]): Field => ({
  ...f(key, label, "select"),
  choices,
});
const toggle = (key: string, label: string, hint?: string) => f(key, label, "toggle", hint);
const duration = f("connect-timeout", "Connection timeout", "text", "15m");
const follow = toggle("follow-transfers", "Follow server transfers");
const decrypt = toggle(
  "decrypt-resource-packs",
  "Decrypt supported packs",
  "Only with keys supplied in this session",
);
const datagrams = toggle(
  "raknet-datagrams",
  "Keep RakNet datagrams",
  "Includes private pre-authentication traffic",
);
const auth = pick("auth", "Authentication", "device", "none");
const capture = f("capture", "New capture directory", "new");
const root = f("capture-root", "Capture library", "dir");
const server = f("server", "Server", "server", "HOST:PORT or experience:NAME");
const input = f("input", "Scenario file", "file", "Leave empty for interactive input");
const data = f("data", "GolemAgent mailbox", "dir");
const timeout = f("timeout", "Request timeout", "text", "30s");
const name = f("name", "Offline player name", "text", "BDPGolem");
const output = f("output", "Archive destination", "dir");
const source = f("$source", "Source capture", "dir");
const save = f("$output", "Save full output", "save", "Optional new file");
const details = toggle("packet-data", "Include private packet contents");
export const formats = [
  "jsonl",
  "summary",
  "text",
  "csv",
  "stats",
  "fields",
  "frames",
  "maps",
  "world",
  "mcworld",
  "raw",
  "pcapng",
];
export const groups: Record<string, Group[]> = {
  view: [
    [
      "Browser viewer",
      [
        source,
        toggle("live", "Follow a live capture"),
        toggle("no-open", "Show the private URL without opening a browser"),
      ],
    ],
  ],
  run: [
    [
      "Connection",
      [
        f("upstream", "Upstream server", "server", "HOST:PORT or experience:NAME"),
        f("listen", "Local listener", "text", "127.0.0.1:19132"),
        auth,
        duration,
      ],
    ],
    [
      "Recording",
      [
        root,
        capture,
        follow,
        datagrams,
        decrypt,
        toggle("web-viewer", "Also open the browser viewer"),
        toggle("sync-each-event", "Sync each event to disk"),
        toggle(
          "allow-unauthenticated-client",
          "Allow unauthenticated clients",
          "Only for trusted local development",
        ),
      ],
    ],
    [
      "Decoding limits",
      [
        f("max-decompressed-bytes", "Decompressed bytes", "text", "67108864"),
        f("max-decoded-items", "Items per collection", "text", "0 keeps all"),
        f("decoded-binary-preview", "Binary preview bytes", "text", "32"),
      ],
    ],
  ],
  inspect: [
    [
      "Selection",
      [
        source,
        pick("format", "Output format", ...formats),
        f("display-filter", "Display filter", "text", "failed or frame.len >= 1024"),
        save,
        f("limit", "Event limit", "text", "0 keeps all"),
        f("interval", "Stats interval", "text", "1s"),
        f("block-palette", "Network NBT palette", "file"),
        f("$more", "Overlay captures in order", "dirs", "One folder per line"),
      ],
    ],
    [
      "Event filters",
      [
        f("kind", "Event kind", "text", "packet.raw"),
        f("packet", "Packet name"),
        f("packet-id", "Packet ID", "text", "Decimal or 0x hex"),
        pick("direction", "Direction", "", "client_to_server", "server_to_client", "internal", "unknown"),
        f("channel", "Channel"),
        f("stage", "Observation stage"),
        f("decode-status", "Decode status"),
        f("connection", "Connection ID"),
        f("hop", "Hop"),
      ],
    ],
    [
      "Sequence and time",
      [
        f("sequence", "Exact sequence"),
        f("sequences", "Sequence list", "text", "Comma-separated"),
        f("parent-sequence", "Parent sequence"),
        f("from-sequence", "First sequence"),
        f("to-sequence", "Last sequence"),
        f("since", "Start time", "text", "0s"),
        f("until", "End time", "text", "30s"),
      ],
    ],
    [
      "Payload and exclusions",
      [
        f("field", "Field matches", "lines", "/pointer=JSON per line"),
        f("contains-text", "UTF-8 text"),
        f("contains-hex", "Hex bytes"),
        f("min-bytes", "Minimum bytes"),
        f("max-bytes", "Maximum bytes"),
        f("exclude-ids", "Excluded packet IDs"),
        f("exclude-packet", "Excluded packet names", "lines", "One per line"),
        f("exclude-connection", "Excluded connection"),
      ],
    ],
  ],
  "golem network": [
    [
      "Network client",
      [
        server,
        auth,
        name,
        input,
        capture,
        save,
        duration,
        timeout,
        follow,
        f("max-hops", "Maximum hops", "text", "64"),
        datagrams,
        decrypt,
      ],
    ],
    [
      "Reports",
      [
        f("report", "Private session report", "save"),
        f("validation-report", "Validation report", "save"),
        f("server-label", "Public server label"),
        pick("validation-result", "Review result", "incomplete", "pass", "fail"),
        f("validation-check", "Review checks", "lines", "name=pass or name=fail per line"),
      ],
    ],
  ],
  golem: [
    [
      "Player simulation",
      [data, timeout, f("request", "One JSON request", "area", '{"op":"capabilities"}'), input, save],
    ],
  ],
  "golem mcp": [
    [
      "MCP over stdio",
      [
        pick("$mode", "Access mode", "Capture", "Server", "Simulation"),
        f("capture", "Capture directory", "dir"),
        server,
        data,
        timeout,
        details,
        auth,
        name,
        duration,
        root,
        follow,
      ],
    ],
  ],
  fetch: [
    [
      "Experience targets",
      [
        f("target", "Targets in standard order", "lines", "experience:The Hive"),
        output,
        f("connect-timeout", "Connection timeout", "text", "3m"),
        toggle("keep-captures", "Keep successful captures", "Failed captures are always retained"),
      ],
    ],
  ],
  archive: [
    [
      "Archive packs",
      [
        f("capture", "Closed capture", "dir"),
        output,
        toggle("$external", "Verify with the bundled CLI", "Uses the built-in verifier when off"),
      ],
    ],
  ],
  import: [
    [
      "Import packets",
      [
        pick("$type", "Source format", "proxypass", "pcap2"),
        f("$file", "Packet file", "file"),
        f("$dest", "New capture directory", "new"),
      ],
    ],
  ],
  export: [["Private capture archive", [source, f("$dest", "New .bdpcap file", "save")]]],
  login: [
    [
      "Sign in with Microsoft",
      [f("$account", "Account label"), f("max-age", "Local cache lifetime", "text", "7d, 168h or none")],
    ],
  ],
  rename: [["Rename local account", [f("$account", "Current label"), f("$new", "New label")]]],
  use: [["Select default account", [f("$account", "Account label")]]],
  logout: [["Remove cached sign-in", [f("$account", "Account label")]]],
  version: [],
  accounts: [],
  help: [
    [
      "Command reference",
      [
        pick(
          "$topic",
          "Topic",
          "",
          "run",
          "login",
          "accounts",
          "use",
          "rename",
          "logout",
          "verify",
          "view",
          "analyze",
          "explain",
          "inspect",
          "import",
          "export",
          "golem",
          "golem network",
          "golem mcp",
          "version",
        ),
      ],
    ],
  ],
};
for (const cmd of ["verify", "analyze", "explain"]) groups[cmd] = [["Capture", [source, save]]];
export function visible(cmd: string, v: Values, key: string) {
  if (
    cmd === "run" &&
    v["packs-only"] &&
    ["listen", "allow-unauthenticated-client", "follow-transfers"].includes(key)
  )
    return false;
  if (cmd === "inspect") {
    if (key === "$more") return v.format === "mcworld";
    if (key === "block-palette") return ["world", "mcworld"].includes(v.format);
    if (key === "interval") return v.format === "stats";
  }
  if (cmd === "golem mcp") {
    const mode = v.$mode || "Capture";
    if (mode === "Capture") return ["$mode", "timeout", "packet-data", "capture"].includes(key);
    if (mode === "Simulation") return ["$mode", "timeout", "data"].includes(key);
    return key !== "data" && (key !== "capture-root" || !v.capture);
  }
  return true;
}
export function defaults(cmd: string): Values {
  if (cmd === "golem network") return { "follow-transfers": "true" };
  if (cmd === "fetch") return { "keep-captures": "true" };
  if (cmd === "inspect") return { format: "text" };
  return {};
}
const lines = (s: string) => (s || "").split(/\r?\n/).filter(Boolean);
export function build(cmd: string, v: Values, library: string): Request {
  const args: string[] = [];
  if (cmd === "golem" && v.request && v.input) throw Error("Use either a scenario file or a single request.");
  const need = (key: string, label: string) => {
    if (!v[key]?.trim()) throw Error("Choose " + label + " first.");
    return v[key];
  };
  if (cmd === "run") {
    need("upstream", "an upstream server");
    if (v["packs-only"]) args.push("--packs-only");
    const path =
      v.capture ||
      (v["capture-root"] || library).replace(/[\\/]+$/, "") +
        "\\session-" +
        new Date().toISOString().replace(/[:.]/g, "");
    args.push("--capture=" + path);
  }
  for (const field of (groups[cmd] || []).flatMap((g) => g[1])) {
    const k = field.key;
    if (
      k.startsWith("$") ||
      !visible(cmd, v, k) ||
      (cmd === "run" && ["capture", "capture-root"].includes(k))
    )
      continue;
    if (field.kind === "toggle") {
      const checked = !!v[k];
      const enabled = !!defaults(cmd)[k];
      if (checked !== enabled) args.push("--" + k + "=" + checked);
    } else if (v[k]) {
      for (const val of field.kind === "lines" ? lines(v[k]) : [v[k]]) args.push("--" + k + "=" + val);
    }
  }
  if (["view", "verify", "explain", "analyze", "inspect", "export"].includes(cmd))
    args.push(need("$source", "a capture"));
  if (cmd === "inspect" && v.format === "mcworld") args.push(...lines(v.$more));
  if (cmd === "inspect" && ["raw", "mcworld", "pcapng"].includes(v.format))
    need("$output", "a new output file");
  if (cmd === "inspect" && v.format === "mcworld") need("block-palette", "a network NBT block palette");
  if (cmd === "import") args.push(v.$type || "proxypass", need("$file", "an input file"));
  if (cmd === "import" || cmd === "export") args.push(need("$dest", "a destination"));
  if (["login", "rename", "use", "logout"].includes(cmd)) {
    args.push("--", need("$account", "an account"));
    if (cmd === "rename") args.push(need("$new", "a new label"));
  }
  if (cmd === "help" && v.$topic) args.push(...v.$topic.split(" "));
  return {
    Command: cmd,
    Args: args,
    Output: v.$output || "",
    ...(cmd === "archive" && v.$external ? { ExternalVerifier: true } : {}),
  };
}

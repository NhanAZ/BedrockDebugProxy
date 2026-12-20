import { useCallback, useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  LayoutDashboard,
  Network,
  FolderOpen,
  Minus,
  Copy,
  Server,
  Settings2,
  Users,
  PackageOpen,
  Box,
  ScanSearch,
  Bot,
  Plug,
  Layers,
  FileInput,
  Play,
  Square,
  Plus,
  ArrowUpRight,
  ChevronRight,
  Moon,
  Sun,
  Search,
  RefreshCw,
  Trash2,
  Pencil,
  Check,
  BookOpen,
  Radio,
  AlertCircle,
  X,
  Terminal,
  GalleryVerticalEnd,
  FileArchive,
  Clock3,
  Database,
  Activity,
  MonitorDot,
  type LucideIcon,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { lazy, Suspense } from "react";
const Viewer = lazy(() => import("@/App").then((mod) => ({ default: mod.App })));
import { bridge, basename, size, clock, type Setup, type Session, type Profile, type Status } from "./bridge";
import { Fields, TaskPanel, CopyText, type Server as Target } from "./controls";
import { groups, build, defaults, type Values } from "./forms";
import { Landscape } from "./landscape";
import "./style.css";

const navigation: [string, [string, string, LucideIcon][]][] = [
  [
    "Workspace",
    [
      ["home", "Dashboard", LayoutDashboard],
      ["run", "Proxy", Network],
      ["captures", "Captures", GalleryVerticalEnd],
      ["viewer", "Packet viewer", Layers],
    ],
  ],
  [
    "Tools",
    [
      ["inspect", "Analysis & export", ScanSearch],
      ["world", "World export", Box],
      ["packs", "Resource packs", PackageOpen],
      ["import", "Import capture", FileInput],
    ],
  ],
  [
    "Automation",
    [
      ["golem", "Golem", Bot],
      ["mcp", "MCP", Plug],
    ],
  ],
  [
    "Manage",
    [
      ["servers", "Servers", Server],
      ["accounts", "Accounts", Users],
      ["settings", "Settings", Settings2],
    ],
  ],
];
const tools = navigation.flatMap((g) => g[1]);
const tabs: Record<string, [string, string][]> = {
  viewer: [
    ["embedded", "In this window"],
    ["view", "In a browser"],
  ],
  inspect: [
    ["inspect", "Inspect"],
    ["verify", "Verify"],
    ["analyze", "Analyze"],
    ["explain", "Explain"],
    ["export", "Archive capture"],
  ],
  packs: [
    ["archive", "From capture"],
    ["fetch", "Fetch packs"],
    ["packs-only", "Packs only"],
  ],
  golem: [
    ["golem", "Simulate players"],
    ["golem network", "Network client"],
  ],
  world: [
    ["mcworld", "Minecraft save"],
    ["world", "World data"],
  ],
};
const action: Values = {
  view: "Start viewer",
  run: "Start proxy",
  inspect: "Run inspection",
  archive: "Archive packs",
  fetch: "Fetch packs",
  login: "Start sign-in",
  rename: "Rename account",
  export: "Export capture",
  verify: "Verify capture",
  analyze: "Analyze capture",
  explain: "Explain capture",
  import: "Import capture",
  golem: "Start simulation",
  "golem network": "Connect client",
  "golem mcp": "Start MCP",
  help: "Show help",
};
const guidance: Values = {
  view: "Serve the read-only viewer on loopback. Keep the URL private and stop the task when finished.",
  run: "Connect Minecraft to the local listener after the proxy is ready.",
  inspect: "Use a closed capture. Leave the output path empty for a text preview.",
  verify: "Check event order, blob hashes and manifest counts. Read the session status separately.",
  analyze: "Summarize traffic, decoding failures and capture limitations in JSON.",
  explain: "Read the capture findings and limitations in Markdown.",
  export: "Export a private .bdpcap archive. It may contain identifiers, keys and third-party assets.",
  import: "Convert ProxyPass v1 JSON Lines or BTCP v4/v5 to a new capture. The full input is retained.",
  archive: "Organize resource packs from a closed capture. Keep assets and keys private.",
  fetch: "Use one experience:NAME selector per line. Only collect packs you are authorized to access.",
  golem:
    "Use a disposable server with GolemAgent. Supply one request, a JSON Lines file or interactive input.",
  "golem network": "Connect a protocol client. Send JSON Lines in Task output or choose a scenario file.",
  "golem mcp":
    "Configure an MCP host with the generated JSON or start a local stdio session and send JSON-RPC.",
  login: "Follow the Microsoft device instructions in Task output. Keep the sign-in code private.",
  help: "Read the bundled CLI reference for any command.",
};
const date = (s: string) =>
  new Date(s).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
function stored<T>(key: string, initial: T) {
  try {
    return JSON.parse(localStorage.getItem("workspace." + key) ?? "null") ?? initial;
  } catch {
    return initial;
  }
}
function save(key: string, value: unknown) {
  localStorage.setItem("workspace." + key, JSON.stringify(value));
}
function WindowControls() {
  const [maximized, setMaximized] = useState(false);
  useEffect(() => {
    const sync = () => void window.runtime.WindowIsMaximised().then(setMaximized);
    sync();
    window.addEventListener("resize", sync);
    window.addEventListener("focus", sync);
    return () => {
      window.removeEventListener("resize", sync);
      window.removeEventListener("focus", sync);
    };
  }, []);
  const label = maximized ? "Restore" : "Maximize";
  return (
    <div role="group" aria-label="Window controls" className="caption">
      <button aria-label="Minimize" title="Minimize" onClick={() => window.runtime.WindowMinimise()}>
        <Minus />
      </button>
      <button aria-label={label} title={label} onClick={() => window.runtime.WindowToggleMaximise()}>
        {maximized ? <Copy /> : <Square />}
      </button>
      <button aria-label="Close" title="Close" onClick={() => window.runtime.Quit()}>
        <X />
      </button>
    </div>
  );
}
function toggleWindow(e: React.MouseEvent) {
  if (!(e.target as Element).closest("button")) window.runtime.WindowToggleMaximise();
}
function Workspace() {
  const [setup, init] = useState<Setup>();
  const [page, route] = useState("home");
  const [mode, tab] = useState("");
  const [theme, setTheme] = useState(() => localStorage.getItem("bes-viewer-theme") || localStorage.getItem("bdp-viewer-theme") || "dark");
  const [library, setLibrary] = useState("");
  const [sessions, load] = useState<Session[]>([]);
  const request = useRef(0);
  const [skipped, skip] = useState(0);
  const [accounts, profiles] = useState<Profile[]>([]);
  const [servers, targets] = useState<Target[]>(() => stored("targets", []));
  const [server, edit] = useState<Target>({ name: "", address: "" });
  const [editing, index] = useState(-1);
  const [forms, update] = useState<Record<string, Values>>({});
  const [status, setStatus] = useState<Status>({} as Status);
  const [consoleOpen, show] = useState(false);
  const [error, report] = useState("");
  const [working, lock] = useState(false);
  const [search, query] = useState("");
  const [view, display] = useState("");
  const [palette, command] = useState(false);
  const [find, filter] = useState("");
  const fail = useCallback((e: unknown) => report(e instanceof Error ? e.message : String(e)), []);
  const refresh = useCallback(async () => {
    if (!library) return;
    const id = ++request.current;
    try {
      const r = await bridge.Sessions(library);
      if (id !== request.current) return;
      load(r.Sessions);
      skip(r.Skipped);
    } catch (e) {
      if (id !== request.current) return;
      load([]);
      skip(0);
      fail(e);
    }
  }, [library, fail]);
  const accountsRefresh = useCallback(() => void bridge.Accounts().then(profiles).catch(fail), [fail]);
  useEffect(() => {
    // Use logical work-area pixels so display scaling cannot put the caption off screen.
    const width = Math.min(window.innerWidth, screen.availWidth);
    const height = Math.min(window.innerHeight, screen.availHeight);
    if (width < window.innerWidth || height < window.innerHeight) {
      window.runtime.WindowSetSize(width, height);
      window.runtime.WindowCenter();
    }
    void bridge
      .Setup()
      .then((s) => {
        init(s);
        setLibrary(s.Library);
      })
      .catch(fail);
    accountsRefresh();
    void bridge.Status().then(setStatus).catch(fail);
  }, [fail, accountsRefresh]);
  useEffect(() => {
    void refresh();
  }, [refresh]);
  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    localStorage.setItem("bes-viewer-theme", theme);
  }, [theme]);
  useEffect(() => {
    if (!status.Running) return;
    let cancelled = false;
    let t: number;
    const poll = () => {
      t = window.setTimeout(
        () =>
          void bridge
            .Status()
            .then((s) => {
              setStatus(s);
              if (!s.Running) {
                void refresh();
                accountsRefresh();
                if (s.Failure) show(true);
              }
            })
            .catch((e) => {
              if (!cancelled) {
                fail(e);
                poll();
              }
            }),
        550,
      );
    };
    poll();
    return () => {
      cancelled = true;
      window.clearTimeout(t);
    };
  }, [status, refresh, accountsRefresh, fail]);
  useEffect(() => {
    if (view) return;
    const key = (e: KeyboardEvent) => {
      if (e.ctrlKey && e.key.toLowerCase() === "k") {
        e.preventDefault();
        filter("");
        command(true);
      }
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [view]);
  const selected = mode || tabs[page]?.[0][0] || page;
  const cmd =
    page === "world"
      ? "inspect"
      : selected === "packs-only" || page === "home"
        ? "run"
        : page === "mcp"
          ? "golem mcp"
          : selected;
  const slot = page === "world" ? "world-" + selected : selected === "packs-only" ? "packs-only" : cmd;
  const values: Values = { ...defaults(cmd), ...forms[slot] };
  if (page === "world") values.format = selected;
  if (selected === "packs-only") values["packs-only"] = "true";
  if ((cmd === "run" || (cmd === "golem mcp" && values.$mode === "Server")) && !values["capture-root"])
    values["capture-root"] = library;
  function set(key: string, value: string) {
    update((prev) => ({
      ...prev,
      [slot]: { ...prev[slot], ...(key === "$mode" ? { capture: "" } : {}), [key]: value },
    }));
  }
  function go(p: string, m = "", preset?: Values) {
    route(p);
    tab(m);
    report("");
    command(false);
    query("");
    show(false);
    if (preset) {
      const k = p === "world" ? "world-" + (m || "mcworld") : m || p;
      update((prev) => ({ ...prev, [k]: { ...prev[k], ...preset } }));
    }
  }
  async function open(path: string, live = false) {
    if (working || !path) return;
    report("");
    lock(true);
    try {
      await bridge.OpenCapture(path, live);
      show(false);
      display(path);
    } catch (e) {
      fail(e);
    } finally {
      lock(false);
    }
  }
  async function browse(live = false) {
    try {
      const path = await bridge.Pick("dir", "");
      if (path) await open(path, live);
    } catch (e) {
      fail(e);
    }
  }
  async function start(command = cmd, input = values) {
    if (status.Running || working) return;
    report("");
    lock(true);
    try {
      if (command === "golem mcp") {
        const key = input.$mode === "Server" ? "server" : input.$mode === "Simulation" ? "data" : "capture";
        if (!input[key]?.trim()) throw Error("Select a target for this access mode.");
      }
      const q = build(command, input, library);
      if (command === "logout" && !window.confirm("Remove the cached sign-in for " + input.$account + "?"))
        return;
      if (
        command === "fetch" &&
        !input["keep-captures"] &&
        !window.confirm("Discard successful temporary captures after archiving?")
      )
        return;
      await bridge.Start(q);
      const s = await bridge.Status();
      setStatus(s);
      show(true);
      if (!s.Running) {
        void refresh();
        accountsRefresh();
      }
    } catch (e) {
      fail(e);
    } finally {
      lock(false);
    }
  }
  const fieldProps = { cmd, values, set, servers, fail };
  const sections = tabs[page] && (
    <div className="tabs">
      {tabs[page].map(([k, label]) => (
        <button
          aria-pressed={selected === k}
          key={k}
          onClick={() => {
            tab(k);
            report("");
          }}
        >
          {label}
        </button>
      ))}
    </div>
  );
  const busy = status.Running || working;
  const defaultAccount = accounts.find((p) => p.Default);
  function startButton(label: string) {
    return status.Running && status.Command === cmd ? (
      <Button
        className="cta"
        disabled={status.Stopping}
        variant="destructive"
        onClick={() => void bridge.Stop().catch(fail)}
      >
        <Square />
        {status.Stopping
          ? "Stopping…"
          : "Stop " + (cmd === "run" ? (status.PacksOnly ? "pack capture" : "proxy") : "task")}
      </Button>
    ) : (
      <Button className="cta primary" disabled={busy} onClick={() => void start()}>
        <Play />
        {label}
      </Button>
    );
  }
  function list(short = false) {
    const rows = short
      ? sessions.slice(0, 4)
      : sessions.filter((s) =>
          (s.Name + " " + s.Target + " " + s.Status + " " + s.Path)
            .toLowerCase()
            .includes(search.toLowerCase()),
        );
    return (
      <div className="listbox">
        {skipped > 0 && (
          <div className="notice">{skipped} unreadable, oversized or unsupported manifests skipped.</div>
        )}
        {rows.length === 0 ? (
          <div className="empty">
            <FolderOpen />
            <div>
              <b>{search ? "No matching sessions" : "No captures in this folder"}</b>
              <p>
                {search
                  ? "Try another session name or address."
                  : "Start a proxy session or open an existing capture."}
              </p>
            </div>
            <Button variant="outline" onClick={() => void browse()}>
              Open folder
            </Button>
          </div>
        ) : (
          <div className="tablewrap">
            <table>
              <thead>
                <tr>
                  <th>Session</th>
                  <th>Started</th>
                  <th>Events</th>
                  <th>Blob size</th>
                  <th>Status</th>
                  <th>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {rows.map((s) => (
                  <tr key={s.Path}>
                    <td>
                      <button
                        className="session"
                        title={s.Path}
                        disabled={working}
                        onClick={() => void open(s.Path, s.Status === "open")}
                      >
                        <FileArchive size={16} />
                        <span>
                          {s.Target || s.Name}
                          {s.Target && <small>{s.Name}</small>}
                        </span>
                      </button>
                    </td>
                    <td>{date(s.Started)}</td>
                    <td>{s.Events.toLocaleString()}</td>
                    <td>{size(s.Bytes)}</td>
                    <td>
                      <span className={"status " + s.Status}>{s.Status}</span>
                    </td>
                    <td>
                      <div className="actions">
                        {!short && (
                          <>
                            <Button
                              size="sm"
                              variant="outline"
                              onClick={() => go("inspect", "analyze", { $source: s.Path })}
                            >
                              Analyze
                            </Button>
                            <Button
                              title="Export world"
                              aria-label="Export world"
                              size="icon-sm"
                              variant="ghost"
                              onClick={() => go("world", "mcworld", { $source: s.Path })}
                            >
                              <Box />
                            </Button>
                          </>
                        )}
                        <Button
                          size="icon-sm"
                          title="View packets"
                          aria-label="View packets"
                          variant="ghost"
                          onClick={() => void open(s.Path, s.Status === "open")}
                        >
                          <ChevronRight />
                        </Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    );
  }
  function dashboard() {
    const latest = sessions[0];
    const active = status.Running && status.Command === "run";
    return (
      <>
        <section className="hero">
          <Landscape />
          <div className="heroCopy">
            <div className="tag">
              <span className={"dot " + (active ? "live" : "")} />
              {active ? (status.PacksOnly ? "Packs only" : "Proxy active") : "Proxy idle"}
            </div>
            <h2>{active ? "Capture in progress" : "Start a capture"}</h2>
            <p>
              {active
                ? "Watch incoming traffic or review the task log."
                : "Route Bedrock traffic through a local proxy."}
            </p>
            <div className="actions">
              {startButton("Start proxy")}
              <Button
                variant="outline"
                className="cta"
                onClick={() => (active ? void open(status.Path, true) : go("run"))}
              >
                {active ? <Layers /> : <Settings2 />}
                {active ? "Live viewer" : "Configure"}
              </Button>
            </div>
          </div>
        </section>
        <section className="quick">
          <Fields {...fieldProps} fields={groups.run[0][1].slice(0, 3)} />
        </section>
        {active && status.ScanError && (
          <div role="alert" className="notice">
            Live counters unavailable. {status.ScanError}
          </div>
        )}
        <div className="stats">
          {(
            (active
              ? [
                  [GalleryVerticalEnd, "Indexed events", status.Events],
                  [Activity, "Raw packets", status.Packets],
                  [Database, "Packet payload", size(status.Payload)],
                  [Clock3, "Elapsed", clock(Math.floor((Date.now() - status.Started) / 1000))],
                ]
              : [
                  [GalleryVerticalEnd, "Captures", sessions.length],
                  [
                    Activity,
                    "Recorded events",
                    sessions.reduce((sum, s) => sum + s.Events, 0).toLocaleString(),
                  ],
                  [Database, "Blob storage", size(sessions.reduce((sum, s) => sum + s.Bytes, 0))],
                  [Clock3, "Last capture", latest ? date(latest.Started) : "None"],
                ]) as [LucideIcon, string, string | number][]
          ).map(([Icon, label, count]) => (
            <div key={label}>
              <Icon size={16} />
              <span>{label}</span>
              <b>{count}</b>
            </div>
          ))}
        </div>
        <div className="sectionhead">
          <h2>Recent captures</h2>
          <button className="link" onClick={() => go("captures")}>
            View all <ArrowUpRight size={14} />
          </button>
        </div>
        {list(true)}
      </>
    );
  }
  function libraryPanel() {
    return (
      <>
        <section className="panel">
          <div className="sectionhead">
            <div>
              <h2>Capture library</h2>
              <p className="path">{library}</p>
            </div>
            <div className="actions">
              <Button
                variant="outline"
                onClick={() => {
                  void bridge
                    .Pick("dir", "")
                    .then((path) => {
                      if (path) setLibrary(path);
                    })
                    .catch(fail);
                }}
              >
                Change folder
              </Button>
              <Button
                aria-label="Refresh library"
                size="icon"
                variant="outline"
                onClick={() => void refresh()}
              >
                <RefreshCw />
              </Button>
            </div>
          </div>
          <div className="actions">
            <Search size={16} />
            <Input
              aria-label="Filter captures"
              placeholder="Find a session, server or status"
              value={search}
              onChange={(e) => query(e.target.value)}
            />
            <Button variant="outline" onClick={() => void browse(true)}>
              <Radio />
              Follow live
            </Button>
            <Button className="primary" onClick={() => void browse()}>
              <FolderOpen />
              Open capture
            </Button>
          </div>
        </section>
        {list()}
      </>
    );
  }
  function serverPanel() {
    function store(list: Target[]) {
      save("targets", list);
      targets(list);
      index(-1);
      edit({ name: "", address: "" });
    }
    return (
      <>
        <section className="panel">
          <h2>{editing < 0 ? "Add server" : "Edit server"}</h2>
          <p>Saved locally in this Windows profile. Use only servers you have permission to inspect.</p>
          <div className="actions">
            <Input
              aria-label="Server name"
              placeholder="Server name"
              value={server.name}
              onChange={(e) => edit({ ...server, name: e.target.value })}
            />
            <Input
              placeholder="HOST:PORT or experience:NAME"
              aria-label="Server address"
              value={server.address}
              onChange={(e) => edit({ ...server, address: e.target.value })}
            />
            <Button
              className="primary"
              disabled={!server.name.trim() || !server.address.trim()}
              onClick={() => {
                if (servers.some((s, i) => s.address === server.address && i !== editing)) {
                  report("That server is already saved.");
                  return;
                }
                store(
                  editing < 0 ? [...servers, server] : servers.map((s, i) => (i === editing ? server : s)),
                );
                report("");
              }}
            >
              <Plus />
              {editing < 0 ? "Add" : "Save"}
            </Button>
            {editing >= 0 && (
              <Button variant="outline" onClick={() => store(servers)}>
                Cancel
              </Button>
            )}
          </div>
        </section>
        {servers.map((s, i) => (
          <div className="rowcard" key={s.address}>
            <Server />
            <div>
              <b>{s.name}</b>
              <p>{s.address}</p>
            </div>
            <span className="spacer" />
            <Button variant="outline" onClick={() => go("run", "", { upstream: s.address })}>
              Configure proxy
            </Button>
            <Button
              aria-label="Edit server"
              variant="ghost"
              size="icon"
              onClick={() => {
                index(i);
                edit(s);
              }}
            >
              <Pencil />
            </Button>
            <Button
              aria-label="Remove server"
              variant="ghost"
              size="icon"
              onClick={() => {
                if (window.confirm("Remove " + s.name + " from saved servers?"))
                  store(servers.filter((_, n) => n !== i));
              }}
            >
              <Trash2 />
            </Button>
          </div>
        ))}
      </>
    );
  }
  function accountPanel() {
    return (
      <>
        <div className="sectionhead">
          <h2>Microsoft accounts</h2>
          <Button className="primary" onClick={() => go("login")}>
            <Plus />
            Sign in
          </Button>
        </div>
        <p>Shared with the CLI. Device authentication uses the selected default account.</p>
        {accounts.length === 0 && (
          <div className="empty">
            <Users />
            No cached accounts. Sign in to connect to authenticated servers.
          </div>
        )}
        {accounts.map((a) => (
          <div key={a.Name} className="rowcard">
            <Users />
            <div>
              <b>{a.Name}</b>
              {a.Default && <span className="status closed">Default</span>}
              <p>
                {a.State}
                {a.Expiry && " · Local expiry " + a.Expiry}
              </p>
            </div>
            <span className="spacer" />
            {!a.Default && (
              <Button
                disabled={busy}
                variant="outline"
                onClick={() => void start("use", { $account: a.Name })}
              >
                <Check />
                Use
              </Button>
            )}
            <Button variant="outline" onClick={() => go("rename", "", { $account: a.Name })}>
              Rename
            </Button>
            <Button
              disabled={busy}
              variant="ghost"
              onClick={() => void start("logout", { $account: a.Name })}
            >
              Sign out
            </Button>
          </div>
        ))}
        <Button variant="outline" disabled={busy} onClick={() => void start("accounts", {})}>
          Show cache details
        </Button>
      </>
    );
  }
  function formPanel() {
    const isWorld = page === "world";
    const help =
      selected === "packs-only"
        ? "Stop after the pack exchange. This mode does not join the world."
        : isWorld
          ? "Reconstruct only observed data. Additional captures overlay in order. Minecraft saves require a network NBT palette."
          : guidance[cmd];
    const mcp =
      cmd === "golem mcp" &&
      setup &&
      values[
        values.$mode === "Server" ? "server" : values.$mode === "Simulation" ? "data" : "capture"
      ]?.trim()
        ? JSON.stringify(
            {
              mcpServers: {
                bedrock: {
                  command: setup.Proxy,
                  args: ["golem", "mcp", ...build(cmd, values, library).Args],
                },
              },
            },
            null,
            2,
          )
        : "";
    return (
      <>
        {sections}
        <div className="sectionhead">
          <p>{help}</p>
          {startButton(
            isWorld ? "Export world" : selected === "packs-only" ? "Capture packs" : action[cmd] || "Run",
          )}
        </div>
        {groups[cmd].map(([name, fields], i) => (
          <details className="panel" open={i === 0 || (cmd === "run" && i === 1)} key={slot + name}>
            <summary>
              {name}
              <ChevronRight size={16} />
            </summary>
            <Fields
              {...fieldProps}
              fields={fields
                .filter((x) => !(isWorld && x.key === "format"))
                .map((x) =>
                  cmd === "golem mcp" && x.key === "capture" && values.$mode === "Server"
                    ? { ...x, kind: "new" }
                    : x,
                )}
            />
          </details>
        ))}
        {mcp && (
          <section className="panel">
            <div className="sectionhead">
              <h2>Host configuration</h2>
              <CopyText text={mcp} />
            </div>
            <pre>{mcp}</pre>
          </section>
        )}
        <div className="actions">
          <Button
            variant="ghost"
            onClick={() => {
              update((prev) => ({ ...prev, [slot]: {} }));
              report("");
            }}
          >
            Reset options
          </Button>
          <span className="spacer" />
          <Button
            disabled={busy}
            variant="outline"
            onClick={() =>
              void start(cmd === "archive" || cmd === "fetch" ? cmd + " help" : "help", { $topic: cmd })
            }
          >
            <BookOpen />
            Command reference
          </Button>
        </div>
      </>
    );
  }
  function settings() {
    return (
      <>
        <section className="panel">
          <h2>Appearance</h2>
          <p>Shared with the packet viewer.</p>
          <div className="tabs">
            {["dark", "light"].map((t) => (
              <button key={t} aria-pressed={theme === t} onClick={() => setTheme(t)}>
                {t === "dark" ? "Dark" : "Light"}
              </button>
            ))}
          </div>
        </section>
        <section className="panel">
          <h2>Workspace folder</h2>
          <p>Used for new captures and the session list in this window.</p>
          <div className="path">{library}</div>
          <Button
            variant="outline"
            onClick={() =>
              void bridge
                .Pick("dir", "")
                .then((p) => {
                  if (p) setLibrary(p);
                })
                .catch(fail)
            }
          >
            Change folder
          </Button>
        </section>
        <section className="panel">
          <h2>About Bedrock Engineering Suite</h2>
          <p>
            Minecraft Bedrock {setup?.Version} · Protocol {setup?.Protocol} · GPL-3.0-or-later
          </p>
          <div className="path">
            {setup?.Proxy}
            <br />
            {setup?.Archive}
          </div>
          <div className="actions">
            <Button variant="outline" onClick={() => void start("version", {})}>
              Build details
            </Button>
            <Button variant="outline" onClick={() => go("help")}>
              CLI help
            </Button>
          </div>
        </section>
      </>
    );
  }
  const title =
    tools.find((t) => t[0] === page)?.[1] ||
    ({ login: "Sign in", rename: "Rename account", help: "CLI help" } as Values)[page];
  const content = () => {
    switch (page) {
      case "home":
        return dashboard();
      case "viewer":
        return selected === "view" ? (
          formPanel()
        ) : (
          <>
            {sections}
            <section className="panel">
              <h2>Inspect packets</h2>
              <p>
                Open a verified capture or follow a recording as it grows. Select an event to explore fields
                and bytes.
              </p>
              <div className="actions">
                <Button className="primary" onClick={() => void browse()}>
                  <FolderOpen />
                  Open capture
                </Button>
                <Button variant="outline" onClick={() => void browse(true)}>
                  <Radio />
                  Follow live
                </Button>
                {status.Running && status.Path && (
                  <Button variant="outline" onClick={() => void open(status.Path, true)}>
                    View active recording
                  </Button>
                )}
              </div>
            </section>
            <h2>Recent captures</h2>
            {list(true)}
          </>
        );
      case "captures":
        return libraryPanel();
      case "accounts":
        return accountPanel();
      case "servers":
        return serverPanel();
      case "settings":
        return settings();
      default:
        return formPanel();
    }
  };
  if (view)
    return (
      <div className="reader">
        <div className="readbar" onDoubleClick={toggleWindow}>
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              void bridge.CloseCapture();
              display("");
              setTheme(localStorage.getItem("bes-viewer-theme") || localStorage.getItem("bdp-viewer-theme") || "dark");
            }}
          >
            Back to workspace
          </Button>
          <span>{basename(view)}</span>
          <span className="spacer" />
          {status.Running && (
            <Button
              variant="destructive"
              disabled={status.Stopping}
              size="sm"
              onClick={() => void bridge.Stop().catch(fail)}
            >
              Stop {status.Command}
            </Button>
          )}
          {error && <span role="alert">{error}</span>}
          <WindowControls />
        </div>
        <Suspense fallback={<p>Opening capture…</p>}>
          <Viewer />
        </Suspense>
      </div>
    );
  return (
    <div className="desk">
      <aside>
        <div className="brand" onDoubleClick={toggleWindow}>
          <img src="./assets/original-logo.png" alt="" width="34" height="34" draggable={false} />
          <strong className="brand-name" aria-label="Bedrock Engineering Suite">
            <span>Bedrock</span>
            <span>Engineering Suite</span>
          </strong>
        </div>
        <nav className="themed-scroll">
          {navigation.map(([section, links]) => (
            <div key={section}>
              <h3>{section}</h3>
              {links.map(([key, label, Icon]) => (
                <button key={key} onClick={() => go(key)} aria-current={key === page ? "page" : undefined}>
                  <Icon size={16} />
                  {label}
                </button>
              ))}
            </div>
          ))}
        </nav>
        <button className="identity" onClick={() => go("accounts")}>
          <span>
            <Users size={16} />
          </span>
          <div>
            {defaultAccount?.Name || "Local profile"}
            <small>{defaultAccount?.State || "Manage accounts"}</small>
          </div>
          <ChevronRight size={14} />
        </button>
      </aside>
      <div className="work">
        <header onDoubleClick={toggleWindow}>
          <h1>{title}</h1>
          <span className="spacer" />
          <button
            className="finder"
            aria-label="Go to tool"
            onClick={() => {
              filter("");
              command(true);
            }}
          >
            <Search size={15} />
            Go to… <kbd>Ctrl K</kbd>
          </button>
          {page !== "captures" && page !== "viewer" && (
            <Button variant="outline" onClick={() => void browse()}>
              <FolderOpen />
              Open capture
            </Button>
          )}
          <Button
            title="Switch theme"
            aria-label="Switch theme"
            variant="ghost"
            size="icon"
            onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
          >
            {theme === "dark" ? <Sun /> : <Moon />}
          </Button>
          <WindowControls />
        </header>
        {error && (
          <div className="banner" role="alert">
            <AlertCircle size={16} />
            {error}
            <span className="spacer" />
            <Button variant="ghost" size="icon-sm" aria-label="Dismiss" onClick={() => report("")}>
              <X />
            </Button>
          </div>
        )}
        {working && (
          <div className="notice" role="status">
            Working…
          </div>
        )}
        <main className="themed-scroll content" key={page}>
          <div className="stack">{setup && content()}</div>
        </main>
        <TaskPanel
          status={status}
          open={consoleOpen}
          toggle={() => show(!consoleOpen)}
          fail={fail}
          view={open}
        />
        <div className="foot">
          <MonitorDot size={14} /> Bedrock {setup?.Version}
          <span>Protocol {setup?.Protocol}</span>
          <span className="spacer" />
          <Terminal size={13} />
          Local workspace
        </div>
      </div>
      <Dialog open={palette} onOpenChange={command}>
        <DialogContent>
          <DialogTitle>Go to a tool</DialogTitle>
          <DialogDescription>Switch workspace sections with Ctrl K.</DialogDescription>
          <Input
            aria-label="Find tool"
            autoFocus
            value={find}
            onChange={(e) => filter(e.target.value)}
            placeholder="Search tools"
          />
          <div className="toolgrid">
            {tools
              .filter((t) => t[1].toLowerCase().includes(find.toLowerCase()))
              .map(([k, label, I]) => (
                <Button variant="ghost" key={k} onClick={() => go(k)}>
                  <I />
                  {label}
                </Button>
              ))}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<Workspace />);

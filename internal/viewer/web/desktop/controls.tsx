import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { useState, useRef, useEffect } from "react";
import {
  FolderOpen,
  ChevronDown,
  Send,
  Square,
  Copy,
  Check,
  X,
  Terminal,
  Activity,
  ExternalLink,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { bridge, clock, type Status, type Picker } from "./bridge";
import { type Field, type Values, visible } from "./forms";

export type Server = { name: string; address: string };
const labels: Record<string, string> = {
  device: "Microsoft account",
  none: "Offline",
  mcworld: "Bedrock world (.mcworld)",
  pcapng: "Wireshark (.pcapng)",
  raw: "Raw blob",
  jsonl: "JSON Lines",
  pcap2: "BedrockTool BTCP",
  proxypass: "ProxyPass JSON Lines",
};
export function Fields({
  fields,
  cmd,
  values,
  set,
  servers,
  fail,
}: {
  fields: Field[];
  cmd: string;
  values: Values;
  set: (k: string, v: string) => void;
  servers: Server[];
  fail: (e: unknown) => void;
}) {
  return (
    <div className="fieldgrid">
      {fields
        .filter((field) => visible(cmd, values, field.key))
        .map((field) => {
          const { key: k, kind, choices, label, hint } = field;
          const value = values[k] || "";
          const id = "edit-" + k;
          const change = (val: string) => set(k, val);
          const directory = kind === "dir" || kind === "dirs";
          const browse = directory || kind === "save" || kind === "file" || kind === "new";
          const multi = kind === "lines" || kind === "area" || kind === "dirs";
          const pick = async () => {
            const mode: Picker = directory || kind === "new" ? "dir" : kind === "file" ? "file" : "save";
            let ext =
              (
                {
                  raw: "bin",
                  summary: "jsonl",
                  text: "txt",
                  stats: "json",
                  world: "json",
                  explain: "md",
                  export: "bdpcap",
                } as Values
              )[values.format || cmd] ||
              values.format ||
              "json";
            if (k === "$dest" && cmd === "export") ext = "bdpcap";
            const result = await bridge.Pick(mode, "capture." + ext);
            if (!result) return;
            if (kind === "new") change(result + "\\session-" + Date.now());
            else change(kind === "dirs" && value ? value + "\n" + result : result);
          };
          if (kind === "toggle")
            return (
              <div key={k} className="switchrow">
                <label htmlFor={id}>
                  {label}
                  {hint && <small>{hint}</small>}
                </label>
                <Switch id={id} checked={!!value} onCheckedChange={(b) => change(b ? "true" : "")} />
              </div>
            );
          const desc =
            cmd === "golem mcp" && k === "capture" && values.$mode === "Server"
              ? "New capture directory"
              : label;
          return (
            <div key={k} className={"field " + (multi ? "span" : "")}>
              <label htmlFor={id}>{desc}</label>
              <div className="inlinefield">
                {choices ? (
                  <Select
                    value={value || choices[0] || "$any"}
                    onValueChange={(v) => change(v === "$any" ? "" : v)}
                  >
                    <SelectTrigger id={id} aria-label={desc}>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {choices.map((c) => (
                        <SelectItem key={c} value={c || "$any"}>
                          {labels[c] || c || "Any"}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                ) : multi ? (
                  <textarea
                    id={id}
                    rows={3}
                    spellCheck={false}
                    placeholder={hint}
                    value={value}
                    onChange={(e) => change(e.target.value)}
                  />
                ) : (
                  <Input
                    id={id}
                    list={kind === "server" ? "targets" : undefined}
                    value={value}
                    placeholder={hint || (kind === "new" ? "Choose parent or type a new path" : "")}
                    spellCheck={false}
                    onChange={(e) => change(e.target.value)}
                  />
                )}
                {kind === "server" && (
                  <datalist id="targets">
                    {servers.map((s) => (
                      <option key={s.address} value={s.address}>
                        {s.name}
                      </option>
                    ))}
                  </datalist>
                )}
                {browse && (
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    aria-label={"Browse for " + desc}
                    title={kind === "new" ? "Choose a parent folder" : "Browse"}
                    onClick={() => void pick().catch(fail)}
                  >
                    <FolderOpen />
                  </Button>
                )}
              </div>
            </div>
          );
        })}
    </div>
  );
}
export function CopyText({ text }: { text: string }) {
  const [copied, set] = useState(false);
  return (
    <Button
      variant="outline"
      title="Copy to clipboard"
      onClick={() => {
        void navigator.clipboard.writeText(text).then(() => {
          set(true);
          window.setTimeout(() => set(false), 1600);
        });
      }}
    >
      {copied ? <Check /> : <Copy />}
      {copied ? "Copied" : "Copy"}
    </Button>
  );
}
export function TaskPanel({
  status: s,
  open,
  toggle,
  fail,
  view,
}: {
  status: Status;
  open: boolean;
  toggle: () => void;
  fail: (e: unknown) => void;
  view: (path: string, live: boolean) => void;
}) {
  const [line, write] = useState("");
  const [busy, setBusy] = useState(false);
  const log = useRef<HTMLPreElement>(null);
  useEffect(() => {
    if (log.current) log.current.scrollTop = log.current.scrollHeight;
  }, [s.Log, open]);
  useEffect(() => {
    write("");
  }, [s.Started]);
  const presets: Record<string, string> =
    s.Command === "golem mcp"
      ? {
          Initialize: JSON.stringify({
            jsonrpc: "2.0",
            id: 1,
            method: "initialize",
            params: {
              protocolVersion: "2025-11-25",
              capabilities: {},
              clientInfo: { name: "Bedrock Engineering Suite", version: "1" },
            },
          }),
          Ready: JSON.stringify({ jsonrpc: "2.0", method: "notifications/initialized" }),
          "List tools": JSON.stringify({ jsonrpc: "2.0", id: 2, method: "tools/list" }),
        }
      : s.Command === "golem"
        ? { Capabilities: '{"op":"capabilities"}' }
        : { "Session report": '{"op":"report"}', Quit: '{"op":"quit"}' };
  const send = async () => {
    if (!line.trim() || busy) return;
    setBusy(true);
    try {
      await bridge.Send(line);
      write("");
    } catch (e) {
      fail(e);
    } finally {
      setBusy(false);
    }
  };
  const seconds = Math.max(0, Math.floor(((s.Finished || Date.now()) - s.Started) / 1000));
  const interactive = s.Running && s.Interactive && !s.Stopping;
  return (
    <footer className="jobs">
      <div className="jobhead">
        <button className="link" onClick={toggle} aria-expanded={open}>
          <Terminal size={15} />
          Task output {open ? <ChevronDown size={14} /> : null}
        </button>
        <span role="status" className={s.Failure ? "danger" : "muted"}>
          {!s.Command
            ? "No active task"
            : s.Command +
              "  /  " +
              (s.Stopping ? "Stopping…" : s.Running ? "Running" : s.Failure ? "Failed" : "Finished") +
              "  ·  " +
              clock(seconds)}
        </span>
        <span className="spacer" />
        {s.Path && (
          <Button onClick={() => view(s.Path, s.Running)} variant="outline" size="sm">
            <ExternalLink />
            {s.Running ? "Live viewer" : "View capture"}
          </Button>
        )}
        {s.Running && (
          <Button
            size="sm"
            variant="destructive"
            disabled={s.Stopping}
            onClick={() => void bridge.Stop().catch(fail)}
          >
            <Square />
            Stop
          </Button>
        )}
        {open && (
          <Button size="icon-sm" variant="ghost" aria-label="Close output" onClick={toggle}>
            <X />
          </Button>
        )}
      </div>
      {open && (
        <div className="jobbody">
          {s.Clipped && (
            <p>Showing only the last 96 KiB. Select a file before starting to save full report output.</p>
          )}
          <pre className="themed-scroll" tabIndex={0} ref={log}>
            {s.Log || (!s.Command ? "Start a task to see its output here." : "")}
            {s.Output && "\nSaved " + s.Output}
            {s.Failure && "\n" + s.Failure}
          </pre>
          {interactive && (
            <div className="actions">
              <span className="muted">Insert request</span>
              {Object.entries(presets).map(([title, value]) => (
                <Button size="sm" key={title} variant="outline" onClick={() => write(value)}>
                  {title}
                </Button>
              ))}
            </div>
          )}
          {interactive && (
            <div className="send">
              <Activity size={16} />
              <textarea
                rows={2}
                value={line}
                onChange={(e) => write(e.target.value)}
                onKeyDown={(e) => {
                  if (e.ctrlKey && e.key === "Enter") void send();
                }}
                aria-label="Send input"
                placeholder={
                  s.Command === "golem mcp" ? "JSON-RPC message" : "JSON Lines request  ·  Ctrl+Enter to send"
                }
              />
              <Button disabled={busy || !line.trim()} onClick={() => void send()}>
                <Send />
                Send
              </Button>
            </div>
          )}
        </div>
      )}
    </footer>
  );
}

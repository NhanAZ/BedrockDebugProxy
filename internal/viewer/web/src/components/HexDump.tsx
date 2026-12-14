import * as React from "react";
import { Binary, Check, ChevronDown, ChevronUp, Copy, FileText } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { formatHexDump, type HexDumpLine } from "@/lib/logic";
import { findPreviewBytes, previewSpan, readPreviewValues } from "@/lib/viewer-logic.mjs";
import type { BlobRef, WireFields } from "@/types/capture";

interface HexDumpProps {
  blob?: BlobRef | null;
  blobPreview?: string;
  fields?: WireFields;
  truncated: boolean;
  loading?: boolean;
  onStatusMessage: (message: string) => void;
}

export function HexDump({
  blob,
  blobPreview,
  fields,
  truncated,
  loading,
  onStatusMessage,
}: HexDumpProps) {
  const [viewMode, setViewMode] = React.useState<"hex" | "text">("hex");
  const [copiedSha, setCopiedSha] = React.useState(false);
  const [copiedDump, setCopiedDump] = React.useState(false);

  const dump = React.useMemo(
    () => formatHexDump(blobPreview, truncated, blob),
    [blobPreview, truncated, blob],
  );

  React.useEffect(() => {
    setViewMode("hex");
  }, [blob?.sha256]);

  if (loading && !blob) {
    return (
      <div className="rounded-md border bg-background/50 p-6 text-center text-xs text-muted-foreground">
        Loading blob preview...
      </div>
    );
  }

  if (!dump.hasBlob) {
    return (
      <div className="flex flex-col items-center justify-center gap-2 rounded-md border border-dashed bg-background/40 p-8 text-center">
        <Binary className="size-6 text-muted-foreground/70" />
        <p id="byte-status" className="text-xs font-medium text-foreground">
          {dump.statusText}
        </p>
        <p id="hex-view" className="text-xs text-muted-foreground">
          {dump.hexText}
        </p>
      </div>
    );
  }

  const copyHash = async () => {
    if (!blob?.sha256) return;
    await navigator.clipboard.writeText(blob.sha256);
    setCopiedSha(true);
    onStatusMessage(`Copied SHA-256 ${blob.sha256.slice(0, 12)}...`);
    setTimeout(() => setCopiedSha(false), 1500);
  };

  const copyPayload = async () => {
    const content =
      viewMode === "text" && dump.textPreview ? dump.textPreview.text : dump.hexText;
    await navigator.clipboard.writeText(content);
    setCopiedDump(true);
    onStatusMessage(viewMode === "text" ? "Copied blob text preview" : "Copied hex dump");
    setTimeout(() => setCopiedDump(false), 1500);
  };

  return (
    <div className="flex flex-col gap-3">
      <div className="rounded-md border bg-card/60 p-3 text-xs space-y-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <span id="byte-status" className="font-mono text-[11px] font-medium text-foreground">
              {dump.statusText}
            </span>
            {truncated && <Badge variant="amber">Preview capped</Badge>}
            {dump.isEmpty && <Badge variant="secondary">0 bytes</Badge>}
          </div>

          <div className="flex items-center gap-1">
            {dump.textPreview && !dump.isEmpty && (
              <div className="inline-flex rounded-md border bg-muted p-0.5">
                <button
                  type="button"
                  onClick={() => setViewMode("hex")}
                  className={`inline-flex items-center gap-1 rounded-xs px-2 py-0.5 text-[11px] font-medium cursor-pointer ${
                    viewMode === "hex"
                      ? "bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  <Binary className="size-3" />
                  Hex
                </button>
                <button
                  type="button"
                  onClick={() => setViewMode("text")}
                  className={`inline-flex items-center gap-1 rounded-xs px-2 py-0.5 text-[11px] font-medium cursor-pointer ${
                    viewMode === "text"
                      ? "bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  <FileText className="size-3" />
                  {dump.textPreview.isJson ? "JSON" : "UTF-8"}
                </button>
              </div>
            )}

            {!dump.isEmpty && (
              <Button variant="outline" size="sm" onClick={copyPayload} className="h-7 px-2 text-[11px]">
                {copiedDump ? <Check className="size-3 text-emerald-500" /> : <Copy className="size-3" />}
                <span>{copiedDump ? "Copied" : "Copy"}</span>
              </Button>
            )}
          </div>
        </div>

        {blob && (
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-x-4 gap-y-1 border-t pt-2 text-[11px]">
            <div className="flex items-center gap-1.5 min-w-0">
              <span className="text-muted-foreground shrink-0">SHA-256</span>
              <code className="truncate font-mono text-foreground">{blob.sha256}</code>
              <button
                type="button"
                onClick={copyHash}
                aria-label="Copy blob SHA-256"
                className="text-muted-foreground hover:text-foreground shrink-0 cursor-pointer"
              >
                {copiedSha ? <Check className="size-3 text-emerald-500" /> : <Copy className="size-3" />}
              </button>
            </div>
            <div className="flex items-center gap-1.5 min-w-0">
              <span className="text-muted-foreground shrink-0">Path</span>
              <code className="truncate font-mono text-foreground" title={blob.path}>
                {blob.path}
              </code>
            </div>
          </div>
        )}
      </div>

      {dump.isEmpty ? (
        <div
          id="hex-view"
          className="rounded-md border border-dashed bg-background/40 p-6 text-center font-mono text-xs text-muted-foreground"
        >
          {dump.hexText}
        </div>
      ) : viewMode === "text" && dump.textPreview ? (
        <pre
          id="hex-view"
          className="themed-scroll overflow-auto rounded-md border bg-background/70 p-3 font-mono text-[11px] leading-relaxed text-foreground whitespace-pre-wrap break-words"
        >
          {dump.textPreview.text}
        </pre>
      ) : (
        <SearchableHex key={String(fields?.sequence) + blob?.sha256} fields={fields} bytes={dump.bytes} lines={dump.lines} />
      )}
    </div>
  );
}

function highlight(text: string, base: number, start: number, length: number, hex = false) {
  if (start < 0) return text;
  const [from, to] = previewSpan(base, start, length, hex);
  if (to <= from) return text;
  return (
    <>
      {text.slice(0, from)}
      <mark className="rounded-xs bg-amber-300 text-zinc-950">{text.slice(from, to)}</mark>
      {text.slice(to)}
    </>
  );
}

function SearchableHex({ bytes, lines, fields }: { bytes: Uint8Array; lines: HexDumpLine[]; fields?: WireFields }) {
  const [selected, setSelected] = React.useState(-1);
  const span = fields?.spans[selected];
  const [mode, setMode] = React.useState<"hex" | "text" | "offset">("hex");
  const [query, setQuery] = React.useState("");
  const [index, setIndex] = React.useState(0);
  const [little, setLittle] = React.useState(true);
  const { offsets, length: matchLength, error } = React.useMemo(
    () => findPreviewBytes(bytes, mode, query), [bytes, mode, query],
  );
  const start = span?.offset ?? offsets[index] ?? -1;
  const length = span?.length ?? matchLength;
  const step = (delta: number) => {
    if (offsets.length) setIndex((index + delta + offsets.length) % offsets.length);
  };
  return (
    <>
      <div className="space-y-2">
        {fields && <div className="min-w-0 space-y-1 text-xs">
          <p className="text-muted-foreground">
            {fields.packet ?? "Wire fields"} · {fields.linked_bytes} of {fields.size} bytes linked
            {fields.limited && " · Trace limit reached"}
          </p>
          {fields.issue && <p className="break-words text-amber-600 dark:text-amber-400">{fields.issue}</p>}
          {fields.spans.length > 0 && (
            <Select
              value={selected < 0 ? "__choose__" : String(selected)}
              onValueChange={(value) => {
                setSelected(value === "__choose__" ? -1 : Number(value));
                setQuery("");
                setIndex(0);
              }}
            >
              <SelectTrigger aria-label="Highlight wire field" className="w-full min-w-0 font-mono">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__choose__">Choose a field to highlight</SelectItem>
                {fields.spans.map((field, index) => (
                  <SelectItem key={field.offset} value={String(index)} className="min-w-0">
                    <span className="truncate font-mono">
                      {field.path} · {field.encoding} · {field.value}
                    </span>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        </div>}
        <div className="flex flex-wrap items-center gap-1.5">
          <div className="inline-flex rounded-md border bg-muted p-0.5" role="group" aria-label="Preview search mode">
            {(["hex", "text", "offset"] as const).map((item) => (
              <Button key={item} size="sm" variant={mode === item ? "outline" : "ghost"}
                className="h-6 px-2 text-[11px]" aria-pressed={mode === item}
                onClick={() => { setSelected(-1); setMode(item); setQuery(""); setIndex(0); }}>
                {{ hex: "Hex bytes", text: "UTF-8 text", offset: "Offset" }[item]}
              </Button>
            ))}
          </div>
          <Input
            className="min-w-32 flex-1 font-mono"
            aria-label="Find in byte preview"
            placeholder={{ hex: "Find 0a ff", text: "Find exact text", offset: "Jump to 16 or 0x10" }[mode]}
            value={query} autoComplete="off" spellCheck={false}
            onChange={(event) => { setSelected(-1); setQuery(event.target.value); setIndex(0); }}
            onKeyDown={(event) => {
              if (event.key === "Enter") step(event.shiftKey ? -1 : 1);
              if (event.key === "Escape") { setSelected(-1); setQuery(""); setIndex(0); }
            }}
          />
          {mode !== "offset" && <>
            <Button variant="outline" size="icon" aria-label="Previous byte match"
              disabled={offsets.length < 2} onClick={() => step(-1)}><ChevronUp /></Button>
            <Button variant="outline" size="icon" aria-label="Next byte match"
              disabled={offsets.length < 2} onClick={() => step(1)}><ChevronDown /></Button>
          </>}
        </div>
        <p role="status" className="text-[11px] text-muted-foreground">
          {span ? `${span.path} · ${span.length} ${span.length === 1 ? "byte" : "bytes"} at 0x${span.offset.toString(16)} · ${span.value}` : error ?? (!query ? "Search the preview or jump to a byte offset." : start < 0
            ? "No match in this preview."
            : `Match ${index + 1} of ${offsets.length} at 0x${start.toString(16)} (${start}). Showing nearby rows. Clear to see the full preview.`)}
        </p>
        {start >= 0 && (
          <details className="rounded-md border bg-card/60 px-3 py-2 text-xs">
            <summary className="cursor-pointer">Read numbers from this offset</summary>
            <Button variant="outline" size="sm" className="my-2" onClick={() => setLittle(!little)}>
              {little ? "Little endian" : "Big endian"}
            </Button>
            <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 font-mono text-[11px]">
              {Object.entries(readPreviewValues(bytes, start, little)).map(([type, value]) => (
                <React.Fragment key={type}>
                  <dt className="text-muted-foreground">{type}</dt>
                  <dd className="break-all">{String(value)}</dd>
                </React.Fragment>
              ))}
            </dl>
          </details>
        )}
      </div>
      <HexRows lines={lines} start={start} length={start < 0 ? 0 : length} />
    </>
  );
}

const HexRows = React.memo(function HexRows({ lines, start, length }: {
  lines: HexDumpLine[];
  start: number;
  length: number;
}) {
  const visible = start < 0 ? lines : lines.slice(
    Math.max(0, Math.floor(start / 16) - 2), Math.ceil((start + length) / 16) + 2,
  );
  return (
      <div id="hex-view" className="themed-scroll overflow-x-auto rounded-md border bg-background/70 p-3 font-mono text-[11px] leading-relaxed">
        <div className="min-w-max space-y-0.5">
          {visible.map((line) => {
            const base = parseInt(line.offset, 16);
            return (
              <div key={line.offset} className="flex gap-4 hover:bg-accent/40 rounded-xs px-1 whitespace-pre">
                <span className="text-muted-foreground select-none">{line.offset}</span>
                <span className="text-foreground">
                  {highlight(line.hexLeft, base, start, length, true)}
                  <span className="mx-1.5 text-muted-foreground/40">·</span>
                  {highlight(line.hexRight, base + 8, start, length, true)}
                </span>
                <span className="text-emerald-700 dark:text-emerald-400 border-l pl-3">
                  |{highlight(line.ascii, base, start, length)}|
                </span>
              </div>
            );
          })}
        </div>
      </div>
  );
});

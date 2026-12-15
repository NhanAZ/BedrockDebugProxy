import * as React from "react";
import { AlertTriangle, RotateCcw, Search, SlidersHorizontal, X } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { FacetCombobox } from "@/components/FacetCombobox";
import { TrafficSheet } from "@/components/TrafficSheet";
import { MarkedEvents } from "@/components/MarkedEvents";
import { exactFields, exactFilterError, flowMeta } from "@/lib/logic";
import { cn } from "@/lib/utils";
import type { FilterValues } from "@/types/capture";

export interface FilterState {
  sequences?: string;
  search: string;
  direction: string;
  packet: string;
  kind: string;
  channel: string;
  exact: Record<string, string>;
  problems: boolean;
}

interface FilterBarProps {
  markedSequences: string;
  onClearMarks: () => void;
  filters: FilterState;
  options: FilterValues;
  live: boolean;
  follow: boolean;
  searchInputRef: React.RefObject<HTMLInputElement | null>;
  onChangeFilter: <K extends keyof FilterState>(key: K, value: FilterState[K]) => void;
  onToggleFollow: (follow: boolean) => void;
  onReset: () => void;
  onJump: (sequence: number, offset: number) => void;
}

export function FilterBar({
  markedSequences,
  onClearMarks,
  filters,
  options,
  live,
  follow,
  searchInputRef,
  onChangeFilter,
  onToggleFollow,
  onReset,
  onJump,
}: FilterBarProps) {
  const activeChips: Array<{ key: keyof FilterState; label: string; resetValue: string | boolean }> = [];
  if (filters.sequences) activeChips.push({ key: "sequences", label: "Marked only", resetValue: "" });
  if (filters.search.trim()) {
    activeChips.push({ key: "search", label: `q: "${filters.search.trim()}"`, resetValue: "" });
  }
  if (filters.direction) {
    activeChips.push({
      key: "direction",
      label: `flow: ${flowMeta(filters.direction).code}`,
      resetValue: "",
    });
  }
  if (filters.packet) {
    activeChips.push({ key: "packet", label: `packet: ${filters.packet}`, resetValue: "" });
  }
  if (filters.kind) {
    activeChips.push({ key: "kind", label: `kind: ${filters.kind}`, resetValue: "" });
  }
  if (filters.channel) {
    activeChips.push({ key: "channel", label: `channel: ${filters.channel}`, resetValue: "" });
  }
  if (filters.problems) {
    activeChips.push({ key: "problems", label: "problems only", resetValue: false });
  }

  const filterCount = activeChips.length + Object.keys(filters.exact).length;
  const hasActiveFilters = filterCount > 0;

  return (
    <section
      aria-label="Event filters"
      className="viewer-filter-container flex flex-col gap-2 border-b bg-card/40 px-3 py-2.5 shrink-0"
    >
      <div className="flex flex-wrap items-center gap-2">
        <div className="relative flex-1 min-w-[200px]">
          <Search className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 size-3.5 text-muted-foreground" />
          <Input
            id="search"
            ref={searchInputRef}
            type="search"
            value={filters.search}
            onChange={(e) => onChangeFilter("search", e.target.value)}
            placeholder="Search sequence, packet, kind, status, or error..."
            autoComplete="off"
            aria-label="Search events"
            className="pl-8 pr-14 font-sans"
          />
          {filters.search ? (
            <button
              type="button"
              onClick={() => onChangeFilter("search", "")}
              aria-label="Clear search"
              className="absolute right-2 top-1/2 -translate-y-1/2 rounded-xs p-0.5 text-muted-foreground hover:text-foreground cursor-pointer"
            >
              <X className="size-3.5" />
            </button>
          ) : (
            <kbd className="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 rounded-sm border bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
              Ctrl F
            </kbd>
          )}
        </div>

        <ExactFilters values={filters.exact} onApply={(next) => onChangeFilter("exact", next)} />
        {markedSequences && (
          <MarkedEvents sequences={markedSequences} active={Boolean(filters.sequences)}
            onFilter={(value) => onChangeFilter("sequences", value)} onClear={onClearMarks} />
        )}
        <TrafficSheet filters={filters} onJump={onJump} />
        <Button
          id="problems"
          type="button"
          variant={filters.problems ? "destructive" : "outline"}
          size="sm"
          aria-pressed={filters.problems}
          onClick={() => onChangeFilter("problems", !filters.problems)}
          className={cn(
            "h-8 gap-1.5 px-2.5",
            !filters.problems && "text-muted-foreground hover:text-foreground",
          )}
        >
          <AlertTriangle className="size-3.5" />
          <span>Problems only</span>
        </Button>

        {live && (
          <label
            id="follow-container"
            htmlFor="follow"
            className={cn(
              "inline-flex h-8 items-center gap-2 rounded-md border px-2.5 text-xs font-medium cursor-pointer transition-colors select-none",
              follow
                ? "border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300"
                : "border-input bg-background/60 text-muted-foreground",
            )}
          >
            <Switch id="follow" checked={follow} onCheckedChange={onToggleFollow} />
            <span>Follow live</span>
          </label>
        )}

        <Button
          id="reset"
          type="button"
          variant="ghost"
          size="sm"
          disabled={!hasActiveFilters}
          onClick={onReset}
          className="h-8 gap-1.5 px-2.5"
        >
          <RotateCcw className="size-3.5" />
          <span>Reset</span>
          {hasActiveFilters && (
            <Badge variant="secondary" className="px-1 py-0 text-[10px] font-mono tabular-nums">
              {filterCount}
            </Badge>
          )}
        </Button>
      </div>

      <div data-testid="event-filter-grid" className="viewer-filter-grid">
        <Select
          value={filters.direction || "__all__"}
          onValueChange={(next) => onChangeFilter("direction", next === "__all__" ? "" : next)}
        >
          <SelectTrigger id="direction" aria-label="Direction" className="w-full min-w-0">
            <span className="flex flex-1 items-center gap-1.5 min-w-0 overflow-hidden">
              {filters.direction && <span className="text-[11px] text-muted-foreground shrink-0">Flow</span>}
              <SelectValue className="min-w-0 flex-1 truncate" placeholder="All directions" />
            </span>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">All directions</SelectItem>
            {options.directions.map((dir) => (
              <SelectItem key={dir} value={dir}>
                <span className="font-mono text-[11px]">
                  {flowMeta(dir).code} · {dir}
                </span>
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <FacetCombobox
          id="packet"
          label="Packet"
          allLabel="All packets"
          value={filters.packet}
          options={options.packets}
          onChange={(val) => onChangeFilter("packet", val)}
          className="w-full min-w-0"
        />

        <FacetCombobox
          id="kind"
          label="Kind"
          allLabel="All kinds"
          value={filters.kind}
          options={options.kinds}
          onChange={(val) => onChangeFilter("kind", val)}
          className="w-full min-w-0"
        />

        <Select
          value={filters.channel || "__all__"}
          onValueChange={(next) => onChangeFilter("channel", next === "__all__" ? "" : next)}
        >
          <SelectTrigger id="channel" aria-label="Channel" className="w-full min-w-0">
            <span className="flex flex-1 items-center gap-1.5 min-w-0 overflow-hidden">
              {filters.channel && <span className="text-[11px] text-muted-foreground shrink-0">Channel</span>}
              <SelectValue className="min-w-0 flex-1 truncate" placeholder="All channels" />
            </span>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">All channels</SelectItem>
            {options.channels.map((ch) => (
              <SelectItem key={ch} value={ch}>
                <span className="font-mono text-[11px]">{ch}</span>
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {hasActiveFilters && (
        <div className="themed-scroll flex max-h-16 flex-wrap items-center gap-1.5 overflow-auto pt-0.5">
          <span className="text-[11px] text-muted-foreground mr-0.5">Active:</span>
          {exactFields.map(([key, label]) => filters.exact[key] && (
            <button key={key} type="button" aria-label={key === "display_filter" ? "Remove display filter" : `Remove ${label} filter`}
              className="inline-flex max-w-full items-center gap-1 rounded-full border bg-secondary/70 px-2 py-0.5 font-mono text-[10px] hover:bg-secondary cursor-pointer"
              onClick={() => {
                const next = { ...filters.exact };
                delete next[key];
                onChangeFilter("exact", next);
              }}>
              <span className="truncate">{label}: {filters.exact[key]}</span>
              <X className="size-2.5 shrink-0 opacity-70" />
            </button>
          ))}
          {activeChips.map((chip) => (
            <button
              key={chip.key}
              type="button"
              onClick={() => onChangeFilter(chip.key, chip.resetValue as never)}
              className="inline-flex items-center gap-1 rounded-full border bg-secondary/70 px-2 py-0.5 font-mono text-[10px] text-secondary-foreground hover:bg-secondary cursor-pointer transition-colors"
            >
              <span>{chip.label}</span>
              <X className="size-2.5 opacity-70" />
            </button>
          ))}
        </div>
      )}
    </section>
  );
}

function ExactFilters({ values, onApply }: {
  values: FilterState["exact"];
  onApply: (values: FilterState["exact"]) => void;
}) {
  const [open, setOpen] = React.useState(false);
  const [error, setError] = React.useState("");
  const request = React.useRef<AbortController | null>(null);
  React.useEffect(() => () => request.current?.abort(), []);
  return (
    <Popover open={open} onOpenChange={(next) => { request.current?.abort(); setError(""); setOpen(next); }}>
      <PopoverTrigger asChild>
        <Button variant="outline" size="sm" className="h-8"><SlidersHorizontal />Exact filters</Button>
      </PopoverTrigger>
      <PopoverContent align="end" aria-label="Exact filters" collisionPadding={8}
        className="themed-scroll max-h-[var(--radix-popover-content-available-height)] w-88 max-w-[calc(100vw-1rem)] overflow-auto p-4">
        {/* Radix can keep the previous uncontrolled inputs mounted during the exit animation. */}
        <form key={open ? "editing" : "closed"} className="grid grid-cols-2 gap-3 text-xs" autoComplete="off"
          onInput={() => { request.current?.abort(); setError(""); }} onSubmit={async (event) => {
          event.preventDefault();
          request.current?.abort();
          const form = new FormData(event.currentTarget);
          const next: FilterState["exact"] = {};
          for (const [key] of exactFields) {
            const value = String(form.get(key) ?? "").trim();
            if (value) next[key] = value;
          }
          const message = exactFilterError(next);
          if (message) { setError(message); return; }
          if (next.display_filter) {
            const controller = new AbortController();
            request.current = controller;
            try {
              const params = new URLSearchParams({ display_filter: next.display_filter });
              const response = await fetch("api/validate-filter?" + params, { signal: controller.signal });
              if (!response.ok) throw new Error("Validation failed");
              const result = await response.json();
              if (controller.signal.aborted) return;
              if (result.error) { setError(result.error); return; }
            } catch {
              if (!controller.signal.aborted) setError("Could not check this filter. Try again.");
              return;
            }
          }
          onApply(next);
          setOpen(false);
        }}>
          <p className="col-span-2 text-muted-foreground">
            Combine exact values and inclusive ranges. Byte limits require a blob. Leave fields blank for any value.
          </p>
          {exactFields.map(([key, label]) => {
            const numeric = key.endsWith("_bytes") || key.endsWith("_sequence") || key === "hop";
            return (
              <label key={key} className={cn("space-y-1", (key === "exclude_ids" || key === "display_filter") && "col-span-2")}>
                <span>{label}</span>
                <Input name={key} defaultValue={values[key]} inputMode={numeric ? "numeric" : "text"}
                  aria-label={label} aria-describedby={key === "display_filter" ? "display-help" : undefined}
                  placeholder={key === "display_filter" ? "failed or (received and frame.len > 1024)" : key === "packet_id" ? "Decimal or 0x hex" : key === "exclude_ids" ? "Example 0,9,0x13" : undefined} />
                {key === "display_filter" && <span id="display-help" className="block font-normal text-muted-foreground">
                  Use and, or, not and parentheses. Try id == 9 or name contains "Move".
                </span>}
              </label>
            );
          })}
          {error && <p className="col-span-2 text-destructive" role="alert">{error}</p>}
          <Button type="button" variant="outline" size="sm" onClick={() => { request.current?.abort(); onApply({}); setOpen(false); }}>Clear exact</Button>
          <Button type="submit" size="sm">Apply filters</Button>
        </form>
      </PopoverContent>
    </Popover>
  );
}

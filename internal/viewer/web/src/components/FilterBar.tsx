import * as React from "react";
import { AlertTriangle, RotateCcw, Search, X } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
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
import { flowMeta } from "@/lib/logic";
import { cn } from "@/lib/utils";
import type { FilterValues } from "@/types/capture";

export interface FilterState {
  search: string;
  direction: string;
  packet: string;
  kind: string;
  channel: string;
  problems: boolean;
}

interface FilterBarProps {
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

  const hasActiveFilters = activeChips.length > 0;

  return (
    <section
      aria-label="Event filters"
      className="flex flex-col gap-2 border-b bg-card/40 px-3 py-2.5 shrink-0"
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
              {activeChips.length}
            </Badge>
          )}
        </Button>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
        <Select
          value={filters.direction || "__all__"}
          onValueChange={(next) => onChangeFilter("direction", next === "__all__" ? "" : next)}
        >
          <SelectTrigger id="direction" aria-label="Direction" className="w-full">
            <span className="flex items-center gap-1.5 min-w-0">
              <span className="text-[11px] text-muted-foreground shrink-0">Flow:</span>
              <SelectValue placeholder="All directions" />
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
          className="w-full"
        />

        <FacetCombobox
          id="kind"
          label="Kind"
          allLabel="All kinds"
          value={filters.kind}
          options={options.kinds}
          onChange={(val) => onChangeFilter("kind", val)}
          className="w-full"
        />

        <Select
          value={filters.channel || "__all__"}
          onValueChange={(next) => onChangeFilter("channel", next === "__all__" ? "" : next)}
        >
          <SelectTrigger id="channel" aria-label="Channel" className="w-full">
            <span className="flex items-center gap-1.5 min-w-0">
              <span className="text-[11px] text-muted-foreground shrink-0">Channel:</span>
              <SelectValue placeholder="All channels" />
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
        <div className="flex flex-wrap items-center gap-1.5 pt-0.5">
          <span className="text-[11px] text-muted-foreground mr-0.5">Active:</span>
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

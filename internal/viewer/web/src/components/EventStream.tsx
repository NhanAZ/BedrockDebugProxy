import * as React from "react";
import {
  AlertCircle,
  Binary,
  Bookmark,
  ChevronLeft,
  ChevronRight,
  RotateCcw,
} from "lucide-react";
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { DirectionBadge } from "@/components/DirectionBadge";
import {
  buildVerificationStatusText,
  classifyRow,
  computePageState,
  eventClock,
  formatBytes,
  formatCount,
  formatDuration,
  PAGE_SIZE_OPTIONS,
} from "@/lib/logic";
import { cn } from "@/lib/utils";
import type { EventRow, VerificationProgress } from "@/types/capture";

interface EventStreamProps {
  marks: Set<number>;
  onToggleMark: (sequence: number) => void;
  rows: EventRow[];
  total: number;
  offset: number;
  limit: number;
  selectedSequence: number | null;
  loading: boolean;
  fatalError: string | null;
  statusMessage: string;
  verificationProgress: VerificationProgress | null;
  hasActiveFilters: boolean;
  scrollToSequence: number | null;
  onSelectEvent: (sequence: number) => void;
  onPreviousPage: () => void;
  onNextPage: () => void;
  onJumpToPage: (pageText: string) => void;
  onChangeLimit: (limit: number) => void;
  onResetFilters: () => void;
}

export function EventStream({
  marks,
  onToggleMark,
  rows,
  total,
  offset,
  limit,
  selectedSequence,
  loading,
  fatalError,
  statusMessage,
  verificationProgress,
  hasActiveFilters,
  scrollToSequence,
  onSelectEvent,
  onPreviousPage,
  onNextPage,
  onJumpToPage,
  onChangeLimit,
  onResetFilters,
}: EventStreamProps) {
  const scrollContainerRef = React.useRef<HTMLDivElement | null>(null);
  const theadRef = React.useRef<HTMLTableSectionElement | null>(null);
  const pageState = computePageState(offset, limit, total, rows.length);
  const [pageDraft, setPageDraft] = React.useState("");

  React.useEffect(() => {
    setPageDraft(pageState.pages === 0 ? "" : String(pageState.page));
  }, [pageState.page, pageState.pages]);

  // Keep newly selected rows visible inside the stream container without moving outer layout.
  React.useEffect(() => {
    if (scrollToSequence == null || !scrollContainerRef.current) return;
    const container = scrollContainerRef.current;
    const rowEl = container.querySelector<HTMLElement>(`[data-sequence="${scrollToSequence}"]`);
    if (!rowEl) return;
    const containerRect = container.getBoundingClientRect();
    const rowRect = rowEl.getBoundingClientRect();
    const headerHeight = theadRef.current?.getBoundingClientRect().height || 0;
    const visibleTop = containerRect.top + headerHeight;
    if (rowRect.top < visibleTop) {
      container.scrollTop -= visibleTop - rowRect.top;
    } else if (rowRect.bottom > containerRect.bottom) {
      container.scrollTop += rowRect.bottom - containerRect.bottom;
    }
  }, [scrollToSequence, rows]);

  const maxSeqDigits = rows.reduce(
    (max, row) => Math.max(max, String(row.sequence).length),
    1,
  );
  const seqWidthStyle = {
    "--seq-col-width": `${Math.max(4, maxSeqDigits + 1)}ch`,
  } as React.CSSProperties;

  const tabSequence = rows.some((row) => row.sequence === selectedSequence)
    ? selectedSequence : rows[0]?.sequence;

  const handleRowKey = (event: React.KeyboardEvent<HTMLTableRowElement>, index: number) => {
    if (event.target !== event.currentTarget || event.altKey || event.ctrlKey ||
        event.metaKey || event.shiftKey || event.nativeEvent.isComposing) return;
    let next = index;
    switch (event.key) {
      case "Home": next = 0; break;
      case "End": next = rows.length - 1; break;
      case "ArrowDown": next = Math.min(rows.length - 1, index + 1); break;
      case "ArrowUp": next = Math.max(0, index - 1); break;
      case "Enter":
      case " ": break;
      default: return;
    }
    event.preventDefault();
    const destination = rows[next];
    if (!destination) return;
    if (destination.sequence !== selectedSequence) onSelectEvent(destination.sequence);
    if (event.key === "Enter") {
      document.getElementById("event-inspector")?.focus();
    } else {
      event.currentTarget.closest("tbody")?.rows[next]?.focus();
    }
  };

  const computedStatus = buildVerificationStatusText(verificationProgress, statusMessage);

  return (
    <section
      aria-labelledby="events-heading"
      className="flex min-h-[260px] flex-col bg-background max-lg:h-[max(260px,40dvh)] lg:flex-1"
    >
      <div className="flex items-center justify-between gap-2 border-b bg-card/30 px-3 py-1.5 shrink-0">
        <div className="flex items-center gap-2 min-w-0">
          <h2 id="events-heading" className="text-xs font-semibold text-foreground">
            Event Stream
          </h2>
          <Badge variant="secondary" className="font-mono text-[10px] tabular-nums">
            {formatCount(total)}
          </Badge>
          {loading && (
            <span className="text-[11px] text-muted-foreground animate-pulse">
              Refreshing...
            </span>
          )}
        </div>
        <span className="text-[11px] text-muted-foreground hidden sm:inline">
          Use <kbd className="rounded border bg-muted px-1 font-mono text-[10px]">↑</kbd>{" "}
          <kbd className="rounded border bg-muted px-1 font-mono text-[10px]">↓</kbd> to step rows
        </span>
      </div>

      <div
        ref={scrollContainerRef}
        className="themed-scroll relative flex-1 min-h-0 overflow-auto scroll-pt-8"
      >
        <Table aria-labelledby="events-heading" className="table-fixed min-w-[600px]" style={seqWidthStyle}>
          <TableHeader
            ref={theadRef}
            className="sticky top-0 z-10 bg-card/95 backdrop-blur-xs shadow-[0_1px_0_0_var(--border)]"
          >
            <TableRow className="hover:bg-transparent border-b-0">
              <TableHead className="w-[calc(var(--seq-col-width,5ch)+50px)] font-mono">
                Seq
              </TableHead>
              <TableHead className="w-[34%]">Event</TableHead>
              <TableHead className="w-[78px]">Flow</TableHead>
              <TableHead className="w-[104px]">Time</TableHead>
              <TableHead>Summary</TableHead>
            </TableRow>
          </TableHeader>

          <TableBody id="event-rows">
            {rows.map((row, index) => {
              const selected = row.sequence === selectedSequence;
              const tone = classifyRow(row);
              const packetHexId = row.packet
                ? `0x${row.packet.id.toString(16).padStart(2, "0")}`
                : null;
              const subMeta = row.packet
                ? `${row.kind} · ${packetHexId}`
                : row.channel || row.stage || "event";

              return (
                <TableRow
                  key={row.sequence}
                  data-sequence={row.sequence}
                  data-state={selected ? "selected" : undefined}
                  aria-selected={selected}
                  tabIndex={row.sequence === tabSequence ? 0 : -1}
                  onClick={() => onSelectEvent(row.sequence)}
                  onKeyDown={(event) => handleRowKey(event, index)}
                  className={cn(
                    "cursor-pointer focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring border-l-2",
                    selected
                      ? tone === "pending"
                        ? "border-l-amber-500 bg-accent/80"
                        : tone === "problem"
                          ? "border-l-destructive bg-accent/80"
                          : "border-l-primary bg-accent/80"
                      : tone === "pending"
                        ? "border-l-amber-500/75 bg-amber-500/[0.03]"
                        : tone === "problem"
                          ? "border-l-destructive/75 bg-destructive/[0.04]"
                          : "border-l-transparent",
                  )}
                >
                  <TableCell className="font-mono text-[11px] text-muted-foreground tabular-nums">
                    <button type="button" aria-label={`Mark event #${row.sequence}`} aria-pressed={marks.has(row.sequence)}
                      title={marks.size >= 512 && !marks.has(row.sequence) ? "512 marks reached" : "Toggle mark"}
                      disabled={marks.size >= 512 && !marks.has(row.sequence)}
                      className="mr-1 inline-flex size-6 cursor-pointer items-center justify-center rounded align-middle hover:bg-muted focus-visible:ring-2 disabled:opacity-40"
                      tabIndex={row.sequence === tabSequence ? 0 : -1}
                      onClick={(e) => { e.stopPropagation(); onToggleMark(row.sequence); }}>
                      <Bookmark className={cn("size-3.5", marks.has(row.sequence) && "fill-amber-500 text-amber-600")} />
                    </button>
                    #{row.sequence}
                  </TableCell>

                  <TableCell className="min-w-0">
                    <div className="flex items-center gap-1.5 min-w-0">
                      <span className="truncate font-medium text-foreground">
                        {row.packet?.name || row.kind}
                      </span>
                      {row.blob && (
                        <Tooltip>
                          <TooltipTrigger asChild>
                            <span className="inline-flex items-center text-muted-foreground shrink-0">
                              <Binary className="size-3" />
                            </span>
                          </TooltipTrigger>
                          <TooltipContent>
                            Blob: {formatBytes(row.blob.size)} ({row.blob.representation || "raw"})
                          </TooltipContent>
                        </Tooltip>
                      )}
                    </div>
                    <div className="truncate font-mono text-[10px] text-muted-foreground">
                      {subMeta}
                    </div>
                  </TableCell>

                  <TableCell>
                    <DirectionBadge direction={row.direction} />
                  </TableCell>

                  <TableCell className="font-mono text-[11px] text-muted-foreground tabular-nums">
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <span>{eventClock(row.time)}</span>
                      </TooltipTrigger>
                      <TooltipContent>
                        <div className="font-mono space-y-0.5">
                          <div>{row.time}</div>
                          <div>+{formatDuration(row.elapsed_nano)}</div>
                        </div>
                      </TooltipContent>
                    </Tooltip>
                  </TableCell>

                  <TableCell
                    className={cn(
                      "whitespace-normal break-words text-xs leading-snug",
                      tone === "pending" && "text-amber-700 dark:text-amber-300",
                      tone === "problem" && "text-red-700 dark:text-red-300",
                      tone === "normal" && "text-muted-foreground",
                    )}
                  >
                    {row.summary || "-"}
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>

        {fatalError && (
          <div className="flex flex-col items-center justify-center gap-2 p-10 text-center">
            <AlertCircle className="size-8 text-destructive" />
            <p className="text-sm font-medium text-foreground">Failed to load events</p>
            <p className="max-w-md font-mono text-xs text-muted-foreground">{fatalError}</p>
          </div>
        )}

        {!fatalError && rows.length === 0 && !loading && (
          <div id="empty-state" className="flex flex-col items-center justify-center gap-3 p-10 text-center">
            <p className="text-sm font-medium text-foreground">No events match these filters</p>
            <p className="max-w-sm text-xs text-muted-foreground">
              Adjust your search query, packet filter, or direction filter to inspect captured traffic.
            </p>
            {hasActiveFilters && (
              <Button variant="outline" size="sm" onClick={onResetFilters} className="gap-1.5">
                <RotateCcw className="size-3.5" />
                Reset filters
              </Button>
            )}
          </div>
        )}
      </div>

      <footer className="flex flex-wrap items-center justify-between gap-2 border-t bg-card/50 px-3 py-2 shrink-0">
        <span
          id="viewer-status"
          aria-live={verificationProgress ? "off" : "polite"}
          className="text-[11px] text-muted-foreground truncate min-w-0"
        >
          {computedStatus}
        </span>

        <div className="flex flex-wrap items-center gap-2 ml-auto">
          <div className="flex items-center gap-1.5">
            <span className="text-[11px] text-muted-foreground">Rows</span>
            <Select
              value={String(limit)}
              onValueChange={(next) => onChangeLimit(Number(next))}
            >
              <SelectTrigger aria-label="Rows per page" className="h-7 w-[68px] px-2 text-[11px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {PAGE_SIZE_OPTIONS.map((size) => (
                  <SelectItem key={size} value={String(size)}>
                    {size}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="flex items-center gap-1">
            <Button
              id="previous"
              type="button"
              variant="outline"
              size="icon-sm"
              aria-label="Previous page"
              disabled={!pageState.canPrevious}
              onClick={onPreviousPage}
            >
              <ChevronLeft className="size-3.5" />
            </Button>

            <div className="flex items-center gap-1 text-xs text-muted-foreground">
              <Input
                id="page-input"
                type="number"
                min={1}
                max={Math.max(1, pageState.pages)}
                inputMode="numeric"
                aria-label="Current page"
                value={pageDraft}
                disabled={pageState.pages === 0}
                onChange={(e) => setPageDraft(e.target.value)}
                onBlur={() => onJumpToPage(pageDraft)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") {
                    e.preventDefault();
                    onJumpToPage(pageDraft);
                    e.currentTarget.select();
                  }
                  if (e.key === "Escape") {
                    e.preventDefault();
                    setPageDraft(pageState.pages === 0 ? "" : String(pageState.page));
                    e.currentTarget.blur();
                  }
                }}
                className="h-7 w-12 px-1.5 text-center font-mono text-[11px] tabular-nums [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
              />
              <span aria-hidden="true">/</span>
              <span id="page-label" className="font-mono text-[11px] tabular-nums min-w-[2ch]">
                {pageState.pages === 0 ? "-" : pageState.pages}
              </span>
            </div>

            <Button
              id="next"
              type="button"
              variant="outline"
              size="icon-sm"
              aria-label="Next page"
              disabled={!pageState.canNext}
              onClick={onNextPage}
            >
              <ChevronRight className="size-3.5" />
            </Button>
          </div>
        </div>
      </footer>
    </section>
  );
}

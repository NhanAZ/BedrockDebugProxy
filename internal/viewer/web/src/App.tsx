import * as React from "react";
import { AlertCircle } from "lucide-react";
import { EventInspector, type InspectorTab } from "@/components/EventInspector";
import { EventStream } from "@/components/EventStream";
import { FilterBar, type FilterState } from "@/components/FilterBar";
import { HeaderBar } from "@/components/HeaderBar";
import { SessionDiagnosticsSheet } from "@/components/SessionDiagnosticsSheet";
import { ShortcutsDialog } from "@/components/ShortcutsDialog";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import {
  ResizableHandle,
  ResizablePanel,
  ResizablePanelGroup,
} from "@/components/ui/resizable";
import { TooltipProvider } from "@/components/ui/tooltip";
import { VerificationBanner } from "@/components/VerificationBanner";
import { fetchEventDetail, fetchEvents, fetchSession } from "@/lib/api";
import {
  buildFilterQuery,
  DEFAULT_PAGE_SIZE,
  formatCount,
  resolvePageOffset,
  shouldFollowTail,
} from "@/lib/logic";
import type { EventDetailResponse, EventRow, SessionResponse } from "@/types/capture";

const EMPTY_FILTERS: FilterState = {
  search: "",
  direction: "",
  packet: "",
  kind: "",
  channel: "",
  exact: {},
  problems: false,
};

function readInitialTheme(): "dark" | "light" {
  try {
    const stored = window.localStorage.getItem("bes-viewer-theme") || window.localStorage.getItem("bdp-viewer-theme");
    if (stored === "light" || stored === "dark") return stored;
  } catch {
    // Ignore storage errors in restricted contexts.
  }
  return "dark";
}

function useIsDesktop(): boolean {
  const [isDesktop, setIsDesktop] = React.useState(() =>
    typeof window !== "undefined" ? window.matchMedia("(min-width: 1024px)").matches : true,
  );

  React.useEffect(() => {
    const mql = window.matchMedia("(min-width: 1024px)");
    const onChange = (event: MediaQueryListEvent) => setIsDesktop(event.matches);
    setIsDesktop(mql.matches);
    mql.addEventListener("change", onChange);
    return () => mql.removeEventListener("change", onChange);
  }, []);

  return isDesktop;
}

export function App() {
  const isDesktop = useIsDesktop();
  const [theme, setTheme] = React.useState<"dark" | "light">(readInitialTheme);
  const [session, setSession] = React.useState<SessionResponse | null>(null);
  const [sessionError, setSessionError] = React.useState<string | null>(null);
  const [durationNowMs, setDurationNowMs] = React.useState(() => Date.now());

  const [filters, setFilters] = React.useState<FilterState>(EMPTY_FILTERS);
  const [marks, setMarks] = React.useState<Set<number>>(() => new Set());
  const markedSequences = [...marks].sort((a, b) => a - b).join(",");
  const [offset, setOffset] = React.useState(0);
  const [limit, setLimit] = React.useState(DEFAULT_PAGE_SIZE);
  const [follow, setFollow] = React.useState(true);

  const [rows, setRows] = React.useState<EventRow[]>([]);
  const [total, setTotal] = React.useState(0);
  const [eventsLoading, setEventsLoading] = React.useState(true);
  const [fatalError, setFatalError] = React.useState<string | null>(null);
  const [statusMessage, setStatusMessage] = React.useState("Opening and verifying capture...");

  const [selectedSequence, setSelectedSequence] = React.useState<number | null>(null);
  const [detail, setDetail] = React.useState<EventDetailResponse | null>(null);
  const [detailLoading, setDetailLoading] = React.useState(false);
  const [detailError, setDetailError] = React.useState<string | null>(null);
  const [activeTab, setActiveTab] = React.useState<InspectorTab>("decoded");
  const [scrollToSequence, setScrollToSequence] = React.useState<number | null>(null);

  const [diagnosticsOpen, setDiagnosticsOpen] = React.useState(false);
  const [shortcutsOpen, setShortcutsOpen] = React.useState(false);

  const searchInputRef = React.useRef<HTMLInputElement | null>(null);
  const requestVersionRef = React.useRef(0);
  const selectedSeqRef = React.useRef<number | null>(null);
  const searchDebounceRef = React.useRef<number | undefined>(undefined);
  const pollTimerRef = React.useRef<number | undefined>(undefined);

  const live = Boolean(session && session.mode === "live" && session.manifest.status === "open");

  const stateRef = React.useRef({
    filters,
    offset,
    limit,
    follow,
    live,
    hasVerificationProgress: Boolean(session?.verification_progress),
  });
  stateRef.current = {
    filters,
    offset,
    limit,
    follow,
    live,
    hasVerificationProgress: Boolean(session?.verification_progress),
  };

  React.useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    const themeMeta = document.querySelector('meta[name="theme-color"]');
    if (themeMeta) {
      themeMeta.setAttribute("content", theme === "dark" ? "#09090b" : "#ffffff");
    }
    try {
      window.localStorage.setItem("bes-viewer-theme", theme);
    } catch {
      // Ignore storage errors.
    }
  }, [theme]);

  const clearSelection = React.useCallback(() => {
    selectedSeqRef.current = null;
    setSelectedSequence(null);
    setDetail(null);
    setDetailError(null);
    setDetailLoading(false);
    setScrollToSequence(null);
  }, []);

  const selectEvent = React.useCallback(
    async (
      sequence: number,
      { preserveDetails = false, scrollRow = false } = {},
    ) => {
      selectedSeqRef.current = sequence;
      setSelectedSequence(sequence);
      setDetailError(null);
      setDetailLoading(true);
      if (scrollRow) {
        setScrollToSequence(sequence);
      }
      if (!preserveDetails) {
        setDetail(null);
      }
      try {
        const result = await fetchEventDetail(sequence);
        if (selectedSeqRef.current !== sequence) return;
        setDetail(result);
        setDetailError(null);
      } catch (err) {
        if (selectedSeqRef.current !== sequence) return;
        const message = err instanceof Error ? err.message : String(err);
        if (!preserveDetails) {
          setDetail(null);
        }
        setDetailError(message);
        setStatusMessage(message);
      } finally {
        if (selectedSeqRef.current === sequence) {
          setDetailLoading(false);
        }
      }
    },
    [],
  );

  const loadEvents = React.useCallback(
    async (opts?: {
      preserveSelection?: boolean;
      wasLive?: boolean;
      overrideOffset?: number;
      overrideLimit?: number;
      overrideFilters?: FilterState;
      overrideFollow?: boolean;
      overrideLive?: boolean;
    }) => {
      const version = ++requestVersionRef.current;
      const cur = stateRef.current;
      const useFilters = opts?.overrideFilters ?? cur.filters;
      const useOffset = opts?.overrideOffset ?? cur.offset;
      const useLimit = opts?.overrideLimit ?? cur.limit;
      const useFollow = opts?.overrideFollow ?? cur.follow;
      const useLive = opts?.overrideLive ?? cur.live;
      const preserveSelection = opts?.preserveSelection ?? true;
      const tail = { live: useLive, wasLive: opts?.wasLive, follow: useFollow };

      setEventsLoading(true);
      setFatalError(null);

      try {
        const query = buildFilterQuery({
          offset: useOffset,
          limit: useLimit,
          ...useFilters,
          ...tail,
        });
        const result = await fetchEvents(query);
        if (version !== requestVersionRef.current) return;

        setOffset(result.offset);
        setTotal(result.total);
        setRows(result.rows);

        const start = result.total === 0 ? 0 : result.offset + 1;
        const end = Math.min(result.offset + result.rows.length, result.total);
        const prefix = useLive ? "Live" : "Showing";
        setStatusMessage(
          result.total === 1 ? `${prefix} 1 matching event`
            : `${prefix} ${formatCount(start)}-${formatCount(end)} of ${formatCount(result.total)} matching events`,
        );

        if (shouldFollowTail(tail)) {
          const newest = result.rows[result.rows.length - 1];
          if (!newest) {
            clearSelection();
          } else if (newest.sequence !== selectedSeqRef.current) {
            void selectEvent(newest.sequence, { preserveDetails: true, scrollRow: true });
          } else {
            setScrollToSequence(newest.sequence);
          }
        } else if (!preserveSelection) {
          clearSelection();
        }
      } catch (err) {
        if (version !== requestVersionRef.current) return;
        const message = err instanceof Error ? err.message : String(err);
        setFatalError(message);
        setStatusMessage(message);
        setRows([]);
      } finally {
        if (version === requestVersionRef.current) {
          setEventsLoading(false);
        }
      }
    },
    [clearSelection, selectEvent],
  );

  // Initial load + live/verification 1s polling loop.
  React.useEffect(() => {
    let active = true;

    const scheduleNext = () => {
      window.clearTimeout(pollTimerRef.current);
      if (!active) return;
      if (!stateRef.current.live && !stateRef.current.hasVerificationProgress) return;
      pollTimerRef.current = window.setTimeout(async () => {
        if (!active) return;
        try {
          const nextSession = await fetchSession();
          if (!active) return;
          const wasLive = stateRef.current.live;
          setSession(nextSession);
          setSessionError(null);
          setDurationNowMs(Date.now());
          const nextLive =
            nextSession.mode === "live" && nextSession.manifest.status === "open";
          stateRef.current.live = nextLive;
          stateRef.current.hasVerificationProgress = Boolean(nextSession.verification_progress);
          await loadEvents({
            preserveSelection: true,
            wasLive,
            overrideLive: nextLive,
          });
        } catch (err) {
          if (!active) return;
          const message = err instanceof Error ? err.message : String(err);
          setStatusMessage(`Live refresh failed: ${message}`);
        } finally {
          if (active) scheduleNext();
        }
      }, 1000);
    };

    (async () => {
      try {
        const initial = await fetchSession();
        if (!active) return;
        setSession(initial);
        setSessionError(null);
        setDurationNowMs(Date.now());
        const initialLive = initial.mode === "live" && initial.manifest.status === "open";
        stateRef.current.live = initialLive;
        stateRef.current.hasVerificationProgress = Boolean(initial.verification_progress);
        await loadEvents({
          preserveSelection: false,
          overrideLive: initialLive,
        });
        if (active) scheduleNext();
      } catch (err) {
        if (!active) return;
        const message = err instanceof Error ? err.message : String(err);
        setSessionError(message);
        setFatalError(message);
        setStatusMessage(message);
        setEventsLoading(false);
      }
    })();

    return () => {
      active = false;
      window.clearTimeout(pollTimerRef.current);
      window.clearTimeout(searchDebounceRef.current);
    };
  }, [loadEvents]);

  const handleFilterChange = React.useCallback(
    <K extends keyof FilterState>(key: K, value: FilterState[K]) => {
      const nextFilters: FilterState = { ...stateRef.current.filters, [key]: value };
      setFilters(nextFilters);
      stateRef.current.filters = nextFilters;
      setOffset(0);
      stateRef.current.offset = 0;

      window.clearTimeout(searchDebounceRef.current);
      if (key === "search") {
        if (String(value) === "") {
          void loadEvents({
            preserveSelection: false,
            overrideFilters: nextFilters,
            overrideOffset: 0,
          });
          return;
        }
        searchDebounceRef.current = window.setTimeout(() => {
          void loadEvents({
            preserveSelection: false,
            overrideFilters: nextFilters,
            overrideOffset: 0,
          });
        }, 180);
        return;
      }

      void loadEvents({
        preserveSelection: false,
        overrideFilters: nextFilters,
        overrideOffset: 0,
      });
    },
    [loadEvents],
  );

  const handleResetFilters = React.useCallback(() => {
    window.clearTimeout(searchDebounceRef.current);
    setFilters(EMPTY_FILTERS);
    stateRef.current.filters = EMPTY_FILTERS;
    setOffset(0);
    stateRef.current.offset = 0;
    void loadEvents({
      preserveSelection: false,
      overrideFilters: EMPTY_FILTERS,
      overrideOffset: 0,
    });
  }, [loadEvents]);

  const handleToggleFollow = React.useCallback(
    (nextFollow: boolean) => {
      setFollow(nextFollow);
      stateRef.current.follow = nextFollow;
      const nextOffset = nextFollow ? 0 : stateRef.current.offset;
      if (nextFollow) {
        setOffset(0);
        stateRef.current.offset = 0;
      }
      void loadEvents({
        preserveSelection: true,
        overrideOffset: nextOffset,
        overrideFollow: nextFollow,
      });
    },
    [loadEvents],
  );

  const handlePreviousPage = React.useCallback(() => {
    const nextOffset = Math.max(0, stateRef.current.offset - stateRef.current.limit);
    setFollow(false);
    stateRef.current.follow = false;
    setOffset(nextOffset);
    stateRef.current.offset = nextOffset;
    void loadEvents({
      preserveSelection: true,
      overrideOffset: nextOffset,
      overrideFollow: false,
    });
  }, [loadEvents]);

  const handleNextPage = React.useCallback(() => {
    const nextOffset = stateRef.current.offset + stateRef.current.limit;
    setFollow(false);
    stateRef.current.follow = false;
    setOffset(nextOffset);
    stateRef.current.offset = nextOffset;
    void loadEvents({
      preserveSelection: true,
      overrideOffset: nextOffset,
      overrideFollow: false,
    });
  }, [loadEvents]);

  const handleJumpToPage = React.useCallback(
    (pageText: string) => {
      const target = resolvePageOffset(pageText, stateRef.current.limit, total);
      if (!target || target.offset === stateRef.current.offset) return;
      setFollow(false);
      stateRef.current.follow = false;
      setOffset(target.offset);
      stateRef.current.offset = target.offset;
      void loadEvents({
        preserveSelection: true,
        overrideOffset: target.offset,
        overrideFollow: false,
      });
    },
    [loadEvents, total],
  );

  const handleChangeLimit = React.useCallback(
    (nextLimit: number) => {
      setLimit(nextLimit);
      stateRef.current.limit = nextLimit;
      setOffset(0);
      stateRef.current.offset = 0;
      void loadEvents({
        preserveSelection: true,
        overrideLimit: nextLimit,
        overrideOffset: 0,
      });
    },
    [loadEvents],
  );

  const selectedIndex = React.useMemo(
    () => rows.findIndex((row) => row.sequence === selectedSequence),
    [rows, selectedSequence],
  );

  const stepRow = React.useCallback(
    (delta: number) => {
      if (rows.length === 0) return;
      let targetIndex: number;
      if (selectedIndex < 0) {
        targetIndex = delta > 0 ? 0 : rows.length - 1;
      } else {
        targetIndex = Math.min(rows.length - 1, Math.max(0, selectedIndex + delta));
      }
      const target = rows[targetIndex];
      if (target) {
        void selectEvent(target.sequence, { scrollRow: true });
      }
    },
    [rows, selectedIndex, selectEvent],
  );

  const opener = React.useRef<HTMLButtonElement | null>(null);
  const openDiagnostics = (event: React.MouseEvent<HTMLButtonElement>) => {
    opener.current = event.currentTarget;
    setDiagnosticsOpen(true);
  };
  const restoreFocus = (event: Event) => {
    event.preventDefault();
    if (opener.current?.isConnected) opener.current.focus();
    else searchInputRef.current?.focus();
  };

  const returnToStream = React.useCallback(() => {
    const row = document.querySelector<HTMLElement>("#event-rows tr[tabindex='0']");
    (row ?? searchInputRef.current)?.focus();
  }, []);

  React.useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target;
      if (
        event.defaultPrevented || event.isComposing || event.altKey || event.shiftKey ||
        !(target instanceof HTMLElement) || target.isContentEditable ||
        target.closest("[role='dialog'], [role='listbox'], [role='menu'], [aria-haspopup][aria-expanded='true']")
      ) return;

      if (event.ctrlKey || event.metaKey) {
        if (event.key.toLowerCase() === "f" && !target.matches("input:not(#search), textarea")) {
          event.preventDefault();
          searchInputRef.current?.focus();
          searchInputRef.current?.select();
        }
        return;
      }

      if (target.closest("input, select, textarea, [role='combobox'], [role='option']")) return;
      if (event.key === "Escape" && target.closest("aside")) {
        event.preventDefault();
        returnToStream();
        return;
      }
      if (target.closest("button, a, [role='separator']")) return;

      if (event.key === "ArrowDown" || event.key === "ArrowUp") {
        event.preventDefault();
        stepRow(event.key === "ArrowDown" ? 1 : -1);
      } else if (event.key === "[" && stateRef.current.offset > 0) {
        event.preventDefault();
        handlePreviousPage();
      } else if (event.key === "]" && stateRef.current.offset + stateRef.current.limit < total) {
        event.preventDefault();
        handleNextPage();
      } else if (event.key === "1") {
        setActiveTab("decoded");
      } else if (event.key === "2") {
        setActiveTab("raw");
      } else if (event.key === "3") {
        setActiveTab("blob");
      } else if (event.key === "Escape" && selectedSeqRef.current !== null) {
        clearSelection();
      }
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [clearSelection, handleNextPage, handlePreviousPage, returnToStream, stepRow, total]);

  const updateMarks = (next: Set<number>) => {
    setMarks(next);
    if (filters.sequences) handleFilterChange("sequences", [...next].sort((a, b) => a - b).join(","));
  };

  const hasActiveFilters = Boolean(
    filters.sequences ||
    filters.search.trim() ||
      filters.direction ||
      filters.packet ||
      filters.kind ||
      filters.channel ||
      Object.keys(filters.exact).length ||
      filters.problems,
  );

  const filterOptions = session?.filters ?? {
    directions: [],
    kinds: [],
    packets: [],
    channels: [],
  };

  const streamPane = (
    <div className="flex min-h-0 flex-col lg:h-full lg:overflow-y-auto">
      <FilterBar
        markedSequences={markedSequences}
        onClearMarks={() => updateMarks(new Set())}
        filters={filters}
        options={filterOptions}
        live={live}
        follow={follow}
        searchInputRef={searchInputRef}
        onChangeFilter={handleFilterChange}
        onToggleFollow={handleToggleFollow}
        onReset={handleResetFilters}
        onJump={(sequence, position) => {
          window.clearTimeout(searchDebounceRef.current);
          const page = Math.floor(position / limit) * limit;
          setFollow(false);
          setOffset(page);
          stateRef.current.follow = false;
          stateRef.current.offset = page;
          void loadEvents({ overrideOffset: page, overrideFollow: false });
          void selectEvent(sequence, { scrollRow: true });
        }}
      />
      <EventStream
        marks={marks}
        onToggleMark={(sequence) => {
          const next = new Set(marks);
          if (!next.delete(sequence)) next.add(sequence);
          updateMarks(next);
        }}
        rows={rows}
        total={total}
        offset={offset}
        limit={limit}
        selectedSequence={selectedSequence}
        loading={eventsLoading}
        fatalError={fatalError}
        statusMessage={statusMessage}
        verificationProgress={session?.verification_progress ?? null}
        hasActiveFilters={hasActiveFilters}
        scrollToSequence={scrollToSequence}
        onSelectEvent={(seq) => {
          void selectEvent(seq);
        }}
        onPreviousPage={handlePreviousPage}
        onNextPage={handleNextPage}
        onJumpToPage={handleJumpToPage}
        onChangeLimit={handleChangeLimit}
        onResetFilters={handleResetFilters}
      />
    </div>
  );

  const inspectorPane = (
    <EventInspector
      selectedSequence={selectedSequence}
      detail={detail}
      loading={detailLoading}
      error={detailError}
      activeTab={activeTab}
      canStepPrevious={rows.length > 0 && (selectedIndex < 0 || selectedIndex > 0)}
      canStepNext={rows.length > 0 && (selectedIndex < 0 || selectedIndex < rows.length - 1)}
      onChangeTab={setActiveTab}
      onStepPrevious={() => stepRow(-1)}
      onStepNext={() => stepRow(1)}
      onReturnToStream={returnToStream}
      onClearSelection={() => {
        returnToStream();
        clearSelection();
      }}
      onStatusMessage={setStatusMessage}
    />
  );

  return (
    <TooltipProvider>
      <div className="flex h-dvh min-h-0 flex-col overflow-hidden bg-background text-foreground">
        <HeaderBar
          session={session}
          live={live}
          durationNowMs={durationNowMs}
          theme={theme}
          onToggleTheme={() => setTheme((prev) => (prev === "dark" ? "light" : "dark"))}
          onOpenDiagnostics={openDiagnostics}
          onOpenShortcuts={(event) => {
            opener.current = event.currentTarget;
            setShortcutsOpen(true);
          }}
        />

        <VerificationBanner
          session={session}
          onOpenDiagnostics={openDiagnostics}
        />

        {sessionError && (
          <div className="border-b px-3 py-2 shrink-0">
            <Alert variant="destructive">
              <AlertCircle className="size-4" />
              <AlertTitle>Session error</AlertTitle>
              <AlertDescription className="font-mono text-[11px]">{sessionError}</AlertDescription>
            </Alert>
          </div>
        )}

        <main className="flex-1 min-h-0">
          {isDesktop ? (
            <ResizablePanelGroup orientation="horizontal" className="h-full">
              <ResizablePanel defaultSize="56%" minSize="32%">
                {streamPane}
              </ResizablePanel>
              <ResizableHandle withHandle />
              <ResizablePanel defaultSize="44%" minSize="28%">
                {inspectorPane}
              </ResizablePanel>
            </ResizablePanelGroup>
          ) : (
            <div className="themed-scroll flex h-full flex-col overflow-y-auto">
              <div className="flex flex-col border-b shrink-0">
                {streamPane}
              </div>
              <div className="flex h-[68dvh] min-h-[380px] flex-auto flex-col shrink-0">{inspectorPane}</div>
            </div>
          )}
        </main>

        <SessionDiagnosticsSheet
          open={diagnosticsOpen}
          onOpenChange={setDiagnosticsOpen}
          onCloseAutoFocus={restoreFocus}
          session={session}
          live={live}
          durationNowMs={durationNowMs}
        />

        <ShortcutsDialog open={shortcutsOpen} onOpenChange={setShortcutsOpen} onCloseAutoFocus={restoreFocus} />
      </div>
    </TooltipProvider>
  );
}

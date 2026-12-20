import {
  Activity,
  AlertCircle,
  CheckCircle2,
  Clock,
  Info,
  Keyboard,
  Loader2,
  Moon,
  Radio,
  Sun,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { formatCount, formatDuration } from "@/lib/logic";
import type { SessionResponse } from "@/types/capture";

interface HeaderBarProps {
  session: SessionResponse | null;
  live: boolean;
  durationNowMs: number;
  theme: "dark" | "light";
  onToggleTheme: () => void;
  onOpenDiagnostics: React.MouseEventHandler<HTMLButtonElement>;
  onOpenShortcuts: React.MouseEventHandler<HTMLButtonElement>;
}

export function HeaderBar({
  session,
  live,
  durationNowMs,
  theme,
  onToggleTheme,
  onOpenDiagnostics,
  onOpenShortcuts,
}: HeaderBarProps) {
  const manifest = session?.manifest;
  const accountName = manifest?.options?.values?.account_name || "-";
  const generatorText = manifest?.generator
    ? [manifest.generator.name, manifest.generator.version].filter(Boolean).join(" ") || "-"
    : "-";

  const startMs = manifest?.started_at ? Date.parse(manifest.started_at) : Number.NaN;
  const endMs = live
    ? durationNowMs
    : manifest?.ended_at
      ? Date.parse(manifest.ended_at)
      : Number.NaN;
  const durationText =
    Number.isNaN(startMs) || Number.isNaN(endMs)
      ? "-"
      : formatDuration(String(Math.max(0, endMs - startMs) * 1000000));

  const verification = session?.verification ?? "pending";

  return (
    <header className="flex flex-wrap items-center justify-between gap-2 border-b bg-card/70 px-3 py-2 backdrop-blur-xs shrink-0">
      <div className="flex flex-wrap items-center gap-2 min-w-0 max-sm:justify-between max-sm:w-full">
        <div className="flex items-center gap-2 shrink-0">
          <img
            src="assets/original-logo.png"
            alt=""
            className="size-6 rounded-sm border bg-background/80 object-contain"
          />
          <span className="font-semibold tracking-tight text-sm text-foreground">
            Bedrock Engineering Suite
          </span>
        </div>

        {manifest?.capture_id && (
          <>
            <Separator orientation="vertical" className="h-4 hidden sm:block" />
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="hidden sm:inline-flex items-center rounded-md border bg-muted/50 px-2 py-0.5 font-mono text-[11px] text-muted-foreground max-w-[200px] truncate">
                  {manifest.capture_id}
                </span>
              </TooltipTrigger>
              <TooltipContent>Capture ID: {manifest.capture_id}</TooltipContent>
            </Tooltip>
          </>
        )}

        <div className="flex flex-wrap items-center gap-1.5 max-sm:[&_svg]:hidden">
          {live ? (
            <Badge variant="emerald" className="gap-1.5">
              <span className="relative flex size-1.5">
                <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75" />
                <span className="relative inline-flex size-1.5 rounded-full bg-emerald-500" />
              </span>
              Live
            </Badge>
          ) : (
            <Badge variant="secondary" className="gap-1 text-muted-foreground">
              <Radio className="size-3" />
              {manifest?.generator?.name === "bedrock-engineering-suite-import" ? "Imported" : "Closed"}
            </Badge>
          )}

          <span role="status" className="sr-only">
            {verification === "verified" ? "Capture verified" : verification === "verifying" ? "Verifying capture" : ""}
          </span>
          {verification === "verified" && (
            <Badge variant="emerald" className="gap-1">
              <CheckCircle2 className="size-3" />
              Verified
            </Badge>
          )}
          {verification === "verifying" && (
            <Badge variant="amber" className="gap-1">
              <Loader2 className="size-3 animate-spin" />
              Verifying
            </Badge>
          )}
          {verification === "pending" && (
            <Badge variant="outline" className="gap-1 text-muted-foreground">
              <Clock className="size-3" />
              Pending
            </Badge>
          )}
          {verification === "failed" && (
            <button
              type="button"
              onClick={onOpenDiagnostics}
              className="cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-md"
            >
              <Badge variant="destructive" className="gap-1">
                <AlertCircle className="size-3" />
                Failed ({session?.verification_issues?.length ?? 0})
              </Badge>
            </button>
          )}
        </div>
      </div>

      <div className="flex items-center gap-2 ml-auto max-sm:w-full">
        <section
          aria-label="Capture overview"
          className="hidden xl:flex items-center gap-3 rounded-md border bg-background/50 px-3 py-1 text-xs"
        >
          <OverviewMetric id="account-name" label="Account" value={accountName} />
          <Separator orientation="vertical" className="h-3.5" />
          <OverviewMetric
            id="event-count"
            label="Events"
            value={session ? formatCount(session.events) : "-"}
            mono
          />
          <Separator orientation="vertical" className="h-3.5" />
          <OverviewMetric
            id="blob-count"
            label="Blobs"
            value={session ? formatCount(session.blobs) : "-"}
            mono
          />
          <Separator orientation="vertical" className="h-3.5" />
          <OverviewMetric id="duration" label="Duration" value={durationText} mono />
          <Separator orientation="vertical" className="h-3.5" />
          <OverviewMetric id="generator" label="Generator" value={generatorText} />
        </section>

        <div className="flex flex-wrap items-center gap-1 ml-auto max-sm:w-full">
          {session && (
            <span className="mr-auto text-[11px] text-muted-foreground tabular-nums xl:hidden">
              {formatCount(session.events)} {session.events === 1 ? "event" : "events"}
            </span>
          )}
          <Button
            variant="outline"
            size="sm"
            onClick={onOpenDiagnostics}
            disabled={!session}
            aria-haspopup="dialog"
            aria-label="Session overview and diagnostics"
            className="gap-1.5"
          >
            <Activity className="size-3.5" />
            Session
          </Button>

          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                variant="ghost"
                size="icon-sm"
                onClick={onOpenShortcuts}
                aria-haspopup="dialog"
                aria-label="Keyboard shortcuts"
              >
                <Keyboard className="size-3.5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>Keyboard shortcuts</TooltipContent>
          </Tooltip>

          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                variant="ghost"
                size="icon-sm"
                onClick={onToggleTheme}
                aria-label={theme === "dark" ? "Switch to light theme" : "Switch to dark theme"}
              >
                {theme === "dark" ? <Sun className="size-3.5" /> : <Moon className="size-3.5" />}
              </Button>
            </TooltipTrigger>
            <TooltipContent>{theme === "dark" ? "Light mode" : "Dark mode"}</TooltipContent>
          </Tooltip>

          {manifest?.completeness && !manifest.completeness.complete && (
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={onOpenDiagnostics}
                  aria-label="Capture has completeness limitations"
                  className="text-amber-500 hover:text-amber-400"
                >
                  <Info className="size-3.5" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>Capture has completeness notes</TooltipContent>
            </Tooltip>
          )}
        </div>
      </div>
    </header>
  );
}

function OverviewMetric({
  id,
  label,
  value,
  mono = false,
}: {
  id: string;
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div className="flex items-center gap-1.5 min-w-0">
      <span className="text-[11px] text-muted-foreground">{label}</span>
      <strong
        id={id}
        title={value}
        className={`font-medium text-foreground truncate max-w-[140px] ${
          mono ? "font-mono tabular-nums text-[11px]" : "text-xs"
        }`}
      >
        {value}
      </strong>
    </div>
  );
}

import { AlertCircle, CheckCircle2, Info } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { buildVerificationStatusText, formatBytes, formatCount, formatDuration } from "@/lib/logic";
import type { SessionResponse } from "@/types/capture";

interface SessionDiagnosticsSheetProps {
  open: boolean;
  onCloseAutoFocus: (event: Event) => void;
  onOpenChange: (open: boolean) => void;
  session: SessionResponse | null;
  live: boolean;
  durationNowMs: number;
}

export function SessionDiagnosticsSheet({
  open,
  onOpenChange,
  onCloseAutoFocus,
  session,
  live,
  durationNowMs,
}: SessionDiagnosticsSheetProps) {
  if (!session) return null;

  const { manifest } = session;
  const startMs = Date.parse(manifest.started_at);
  const endMs = live ? durationNowMs : Date.parse(manifest.ended_at || "");
  const durationText =
    Number.isNaN(startMs) || Number.isNaN(endMs)
      ? "-"
      : formatDuration(String(Math.max(0, endMs - startMs) * 1000000));

  const optionEntries = Object.entries(manifest.options?.values || {}).sort(([a], [b]) =>
    a.localeCompare(b),
  );

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="gap-0 [overflow-wrap:anywhere]"
        onCloseAutoFocus={onCloseAutoFocus}>
        <SheetHeader className="pr-12">
          <SheetTitle>Session Manifest & Diagnostics</SheetTitle>
          <SheetDescription>
            Integrity checks and recorded capture limitations
          </SheetDescription>
        </SheetHeader>

        <div role="region" aria-label="Session diagnostics" tabIndex={0}
          className="themed-scroll flex-1 overflow-auto p-4 space-y-4 text-xs focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring">
          {session.verification_progress && (
            <p>{buildVerificationStatusText(session.verification_progress, "")}</p>
          )}

          {session.verification === "failed" && (
            <Alert variant="destructive">
              <AlertCircle className="size-4" />
              <AlertTitle>Verification issues ({session.verification_issues?.length ?? 0})</AlertTitle>
              <AlertDescription>
                <ul className="mt-1 list-disc space-y-1 pl-4 font-mono text-[11px]">
                  {session.verification_issues?.map((issue, idx) => (
                    <li key={idx}>{issue}</li>
                  ))}
                </ul>
              </AlertDescription>
            </Alert>
          )}

          {session.verification === "verified" && (
            <Alert role="group">
              <CheckCircle2 className="size-4 text-emerald-500" />
              <AlertTitle>Capture verified</AlertTitle>
              <AlertDescription>
                All indexed events and content-addressed blobs passed integrity checks.
              </AlertDescription>
            </Alert>
          )}

          <div className="space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                Completeness
              </h3>
              <Badge variant={manifest.completeness.complete ? "emerald" : "amber"}>
                {manifest.completeness.complete ? "Complete" : "Incomplete"}
              </Badge>
            </div>
            {manifest.completeness.limitations && manifest.completeness.limitations.length > 0 ? (
              <ul className="space-y-1.5 rounded-md border bg-muted/30 p-3 text-[11px] text-muted-foreground">
                {manifest.completeness.limitations.map((item, idx) => (
                  <li key={`${idx}-${item}`} className="flex items-start gap-2">
                    <Info className="size-3.5 shrink-0 mt-0.5 text-amber-500" />
                    <span>{item}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-muted-foreground text-[11px]">No limitations recorded.</p>
            )}
          </div>

          <Separator />

          <div className="space-y-2">
            <h3 className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Lifecycle & Overview
            </h3>
            <KV label="Capture ID" value={manifest.capture_id} />
            <KV label="Schema" value={manifest.schema} />
            <div className="grid grid-cols-2 gap-2">
              <KV label="Mode" value={session.mode} />
              <KV label="Manifest status" value={manifest.status} />
              <KV label="Verification" value={session.verification} />
              <KV label="Duration" value={durationText} />
              <KV label="Started at" value={manifest.started_at || "-"} />
              <KV label="Ended at" value={manifest.ended_at || (live ? "In progress" : "-")} />
            </div>
            {manifest.failure && (
              <div className="rounded-md border border-destructive/40 bg-destructive/10 p-2.5 font-mono text-[11px] text-red-700 dark:text-red-300">
                <strong className="block">Session failure</strong>
                {manifest.failure}
              </div>
            )}
          </div>

          <Separator />

          <div className="space-y-2">
            <h3 className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Indexed & Manifest Counts
            </h3>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
              <KV label="Indexed events" value={formatCount(session.events)} />
              <KV label="Unique blobs" value={formatCount(session.blobs)} />
              <KV label="Blob bytes" value={formatBytes(manifest.counts.blob_bytes)} />
              <KV label="Decode errors" value={formatCount(manifest.counts.decode_errors)} />
              <KV label="Write errors" value={formatCount(manifest.counts.write_errors)} />
              <KV label="Dropped" value={formatCount(manifest.counts.dropped)} />
              <KV label="Truncated" value={formatCount(manifest.counts.truncated)} />
              <KV label="Preview limit" value={formatBytes(session.blob_preview_bytes)} />
            </div>
          </div>

          <Separator />

          <div className="space-y-2">
            <h3 className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Generator & Options
            </h3>
            <div className="grid grid-cols-2 gap-2">
              <KV label="Generator" value={[manifest.generator.name, manifest.generator.version].filter(Boolean).join(" ") || "-"} />
              <KV label="Commit" value={manifest.generator.commit || "-"} />
              <KV label="Runtime" value={`${manifest.generator.go_version} (${manifest.generator.goos}/${manifest.generator.goarch})`} />
              <KV label="Sync each event" value={String(manifest.options.sync_each_event)} />
            </div>
            {manifest.options.raw_layers && manifest.options.raw_layers.length > 0 && (
              <div className="flex flex-wrap items-center gap-1 pt-1">
                <span className="text-[11px] text-muted-foreground mr-1">Raw layers</span>
                {manifest.options.raw_layers.map((layer) => (
                  <Badge key={layer} variant="outline" className="max-w-full whitespace-normal font-mono text-[10px]">
                    {layer}
                  </Badge>
                ))}
              </div>
            )}
            {optionEntries.length > 0 && (
              <div className="rounded-md border bg-background/60 divide-y">
                {optionEntries.map(([key, val]) => (
                  <div key={key} className="grid gap-1 px-2.5 py-2 sm:grid-cols-2 sm:gap-3">
                    <span className="font-mono text-[11px] text-muted-foreground">{key}</span>
                    <span className="font-mono text-[11px] text-foreground whitespace-pre-wrap">
                      {val}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </SheetContent>
    </Sheet>
  );
}

function KV({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-md border bg-background/60 px-2.5 py-1.5 min-w-0">
      <span className="block text-[10px] text-muted-foreground">{label}</span>
      <strong className="block font-mono text-[11px] font-medium">
        {value}
      </strong>
    </div>
  );
}

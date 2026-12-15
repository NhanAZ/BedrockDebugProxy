import { AlertCircle, AlertTriangle, Loader2 } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { buildVerificationStatusText } from "@/lib/logic";
import type { SessionResponse } from "@/types/capture";

interface VerificationBannerProps {
  session: SessionResponse | null;
  onOpenDiagnostics: React.MouseEventHandler<HTMLButtonElement>;
}

export function VerificationBanner({ session, onOpenDiagnostics }: VerificationBannerProps) {
  if (!session) return null;

  if (session.verification_progress) {
    const text = buildVerificationStatusText(session.verification_progress, "");
    return (
      <div className="border-b bg-amber-500/10 px-3 py-1.5 text-xs flex items-center justify-between gap-3 shrink-0">
        <div className="flex items-center gap-2 text-amber-800 dark:text-amber-200 min-w-0">
          <Loader2 className="size-3.5 animate-spin shrink-0" />
          <span className="truncate font-medium">{text}</span>
        </div>
        <span className="font-mono text-[11px] text-amber-700 dark:text-amber-300 shrink-0 tabular-nums">
          {session.verification_progress.last_sequence
            ? `last #${session.verification_progress.last_sequence}`
            : session.verification_progress.phase}
        </span>
      </div>
    );
  }

  if (session.verification === "failed") {
    const issueCount = session.verification_issues?.length ?? 0;
    const firstIssue = session.verification_issues?.[0] || "Capture verification reported issues.";
    return (
      <div className="border-b px-3 py-2 bg-background shrink-0">
        <Alert variant="destructive" className="flex flex-wrap items-center justify-between gap-2 py-1.5">
          <div className="flex flex-1 basis-48 items-start gap-2 min-w-0">
            <AlertCircle className="size-4 shrink-0 mt-0.5 text-destructive" />
            <div className="min-w-0">
              <AlertTitle className="text-xs">
                Capture verification failed ({issueCount} {issueCount === 1 ? "issue" : "issues"})
              </AlertTitle>
              <AlertDescription className="truncate font-mono text-[11px]">
                {firstIssue}
              </AlertDescription>
            </div>
          </div>
          <Button variant="outline" size="sm" onClick={onOpenDiagnostics} className="shrink-0">
            Inspect issues
          </Button>
        </Alert>
      </div>
    );
  }

  if (session.mode === "closed" && session.manifest.completeness && !session.manifest.completeness.complete) {
    const noteCount = session.manifest.completeness.limitations?.length ?? 0;
    return (
      <div className="border-b bg-amber-500/5 px-3 py-1.5 text-xs flex items-center justify-between gap-3 shrink-0">
        <div className="flex items-center gap-2 text-amber-800 dark:text-amber-300 min-w-0">
          <AlertTriangle className="size-3.5 shrink-0" />
          <span className="truncate">
            Capture marked incomplete
            {noteCount > 0 ? ` (${noteCount} documented ${noteCount === 1 ? "limitation" : "limitations"})` : ""}
          </span>
        </div>
        <Button variant="ghost" size="sm" onClick={onOpenDiagnostics} className="h-6 px-2 text-[11px]">
          Details
        </Button>
      </div>
    );
  }

  return null;
}

import { Badge } from "@/components/ui/badge";
import { flowMeta } from "@/lib/logic";
import { cn } from "@/lib/utils";

const TONE_VARIANT = {
  client: "sky",
  server: "emerald",
  internal: "violet",
  unknown: "amber",
} as const;

export function DirectionBadge({
  direction,
  className,
  showFullLabel = false,
}: {
  direction?: string;
  className?: string;
  showFullLabel?: boolean;
}) {
  const meta = flowMeta(direction);
  return (
    <Badge
      variant={TONE_VARIANT[meta.tone]}
      title={meta.label}
      className={cn("font-mono text-[10px] tracking-tight px-1.5 py-0.5", className)}
    >
      {showFullLabel ? meta.label : meta.code}
    </Badge>
  );
}

import * as React from "react";
import { ChartColumn, RefreshCw } from "lucide-react";
import type { FilterState } from "@/components/FilterBar";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { fetchTraffic } from "@/lib/api";
import { buildFilterQuery, flowMeta, formatBytes, formatCount, formatDuration } from "@/lib/logic";
import type { TrafficBucket, TrafficSeries, TrafficSnapshot } from "@/types/capture";

function quantity(n: number, unit: string) {
  return `${formatCount(n)} ${unit}${n === 1 ? "" : "s"}`;
}

interface TrafficProps {
  filters: FilterState;
  onJump: (sequence: number, offset: number) => void;
}

export function TrafficSheet({ filters, onJump }: TrafficProps) {
  const [open, setOpen] = React.useState(false);
  const [snapshot, setSnapshot] = React.useState<TrafficSnapshot>();
  const [error, setError] = React.useState("");
  const [revision, refresh] = React.useReducer((v: number) => v + 1, 0);
  const [group, setGroup] = React.useState(0);
  const query = buildFilterQuery({ ...filters, offset: 0, limit: 1 });

  React.useEffect(() => {
    if (!open) return;
    const controller = new AbortController();
    setSnapshot(undefined);
    setError("");
    fetchTraffic(query, controller.signal).then((result) => {
      if (!controller.signal.aborted) setSnapshot(result);
    }).catch((err) => {
      if (!controller.signal.aborted) setError(String(err));
    });
    return () => controller.abort();
  }, [open, query, revision]);

  const current = snapshot?.series[group];
  const jump = (bucket: TrafficBucket) => {
    if (bucket.first_sequence == null) return;
    setOpen(false);
    onJump(bucket.first_sequence, bucket.offset);
  };

  return (
    <Sheet open={open} onOpenChange={(value) => {
      setOpen(value);
      if (!value) { setGroup(0); setSnapshot(undefined); setError(""); }
    }}>
      <SheetTrigger asChild>
        <Button variant="outline" size="sm" className="h-8"><ChartColumn />Traffic</Button>
      </SheetTrigger>
      <SheetContent className="gap-0 sm:max-w-xl">
        <SheetHeader>
          <SheetTitle>Traffic statistics</SheetTitle>
          <SheetDescription>Snapshot of all pages matching the current filters. Refresh to include new events.</SheetDescription>
        </SheetHeader>
        <div className="themed-scroll flex-1 space-y-4 overflow-auto p-5 text-xs">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span role="status" className="text-muted-foreground">
              {snapshot ? `${quantity(snapshot.observations, "traffic observation")} in ${quantity(snapshot.matched, "matching event")}`
                : error ? "Snapshot unavailable" : "Counting observations..."}
            </span>
            <Button variant="outline" size="sm" onClick={refresh}><RefreshCw />Refresh</Button>
          </div>
          {error && <p role="alert" className="text-destructive">{error}</p>}
          {snapshot && !current && <p>No packet or transport observations match these filters.</p>}
          {snapshot && current && (
            <>
              <Select value={String(group)} onValueChange={(value) => setGroup(Number(value))}>
                <SelectTrigger className="w-full" aria-label="Traffic group"><SelectValue /></SelectTrigger>
                <SelectContent>
                  {snapshot.series.map((series, i) => (
                    <SelectItem key={i} value={String(i)}>
                      {series.kind} · {series.channel || "No channel"} · {flowMeta(series.direction).code}
                      {series.hop > 0 && ` · Hop ${series.hop}`}{series.connection_id && ` · ${series.connection_id}`}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <GroupChart key={group} series={current} interval={BigInt(snapshot.interval_nano)} jump={jump} />
            </>
          )}
        </div>
      </SheetContent>
    </Sheet>
  );
}

function GroupChart({ series, interval, jump }: {
  series: TrafficSeries;
  interval: bigint;
  jump: (bucket: TrafficBucket) => void;
}) {
  const [metric, setMetric] = React.useState<"events" | "bytes">("events");
  const [selected, setSelected] = React.useState<number | null>(null);
  const [page, setPage] = React.useState(0);
  const { buckets, length_histogram: histogram, blob_references: references } = series;
  const peak = Math.max(...buckets.map((item) => item[metric]));
  const focus = selected ?? buckets.findIndex((item) => item[metric] === peak && item.events > 0);
  const item = buckets[focus];
  const packets = React.useMemo(() => [...(series.packets ?? [])].sort(
    (a, b) => b[metric] - a[metric] || b.events - a.events || a.id - b.id,
  ), [series, metric]);
  const at = (index: number) => formatDuration(interval * BigInt(index));
  const pageSize = 12;
  return (
    <>
      <dl className="grid grid-cols-2 gap-x-4 gap-y-3 rounded-md border bg-card p-3 sm:grid-cols-4">
        {[
          ["Events", formatCount(series.events)],
          ["Blob bytes", references ? formatCount(series.bytes) : "None"],
          ["Minimum", formatBytes(series.min_bytes)],
          ["Maximum", formatBytes(series.max_bytes)],
        ].map(([key, value]) => (
          <div key={key}>
            <dt className="text-muted-foreground">{key}</dt>
            <dd className="mt-1 break-all font-mono font-semibold">{value}</dd>
          </div>
        ))}
      </dl>
      <section aria-label="Traffic over time" className="space-y-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h3 className="font-semibold">Elapsed time · {(interval / 1000000n).toLocaleString()} ms per bar</h3>
          <div className="flex gap-1">
            {(["events", "bytes"] as const).map((choice) => (
              <Button key={choice} size="sm" variant={metric === choice ? "secondary" : "ghost"}
                aria-pressed={metric === choice} disabled={choice === "bytes" && !references}
                onClick={() => { setMetric(choice); setSelected(null); setPage(0); }}>
                {choice === "events" ? "Events" : "Bytes"}
              </Button>
            ))}
          </div>
        </div>
        <div className="flex h-32 items-stretch gap-px border-b bg-muted/30 px-1 pt-2">
          {buckets.map((bucket, i) => (
            <button key={i} type="button" aria-pressed={i === focus}
              aria-label={`${at(i)} to ${at(i + 1)}, ${quantity(bucket.events, "event")}${references ? `, ${quantity(bucket.bytes, "byte")}` : ""}`}
              className="flex min-w-0 flex-1 cursor-pointer items-end justify-center hover:bg-accent focus-visible:ring-1 focus-visible:ring-ring"
              onClick={() => setSelected(i)}>
              <span className={`w-full max-w-12 rounded-t-sm ${i === focus ? "bg-amber-500" : "bg-sky-500"}`}
                style={{ height: bucket[metric] ? `${100 * bucket[metric] / peak}%` : 0, minHeight: bucket[metric] ? 2 : 0 }} />
            </button>
          ))}
        </div>
        <div className="flex justify-between text-[11px] text-muted-foreground">
          <span>0 ms</span>
          <span>Peak {quantity(peak, metric === "bytes" ? "byte" : "event")}</span>
          <span>{at(buckets.length)}</span>
        </div>
        <div aria-live="polite" className="flex flex-wrap items-center justify-between gap-1 font-mono text-[11px]">
          <span>{at(focus)} to {at(focus + 1)} · {quantity(item.events, "event")}{references > 0 && ` · ${formatCount(item.bytes)} B`}</span>
          {item.events > 0 && <Button size="sm" variant="outline" onClick={() => jump(item)}>Go to #{item.first_sequence}</Button>}
        </div>
      </section>

      {histogram ? (
        <section aria-label="Blob length distribution" className="space-y-2 border-t pt-3">
          <h3 className="font-semibold">Blob lengths · {quantity(references, "reference")}</h3>
          {Object.entries(histogram).map(([bin, count]) => {
            const n = BigInt(bin);
            const low = n === 0n ? 0n : 1n << (n - 1n);
            const high = (1n << n) - 1n;
            return (
              <div key={bin} className="grid grid-cols-[minmax(6rem,auto)_1fr_auto] items-center gap-3 font-mono text-[11px]">
                <span>{low === high ? String(low) : `${low}-${high}`} B</span>
                <div className="h-2 rounded-xs bg-muted">
                  <div className="h-full rounded-xs bg-emerald-500" style={{ width: `${count * 100 / references}%` }} />
                </div>
                <span>{formatCount(count)}</span>
              </div>
            );
          })}
          <p className="text-muted-foreground">Repeated references count each time. Events without a blob · {formatCount(series.events - references)}</p>
        </section>
      ) : <p className="text-muted-foreground">No blob lengths recorded in this group.</p>}

      {packets.length > 0 && (
        <section className="space-y-2 border-t pt-3">
          <h3 className="font-semibold">Packet types · sorted by {metric}</h3>
          <table className="w-full text-left text-[11px] tabular-nums">
            <thead className="text-muted-foreground">
              <tr><th>Packet</th><th className="text-right">Events</th>{references > 0 && <th className="text-right">Bytes</th>}<th className="text-right">First</th></tr>
            </thead>
            <tbody>
              {packets.slice(page * pageSize, (page + 1) * pageSize).map((packet) => (
                <tr key={packet.first_sequence} className="border-t">
                  <td className="break-all py-2">{packet.id} {packet.name}<div className="text-muted-foreground">{packet.decode_status}</div></td>
                  <td className="text-right">{formatCount(packet.events)}</td>
                  {references > 0 && <td className="text-right">{formatCount(packet.bytes)}</td>}
                  <td className="text-right"><Button size="sm" variant="ghost" onClick={() => jump(packet)}>#{packet.first_sequence}</Button></td>
                </tr>
              ))}
            </tbody>
          </table>
          {packets.length > pageSize && (
            <div className="flex items-center justify-between">
              <Button variant="outline" size="sm" disabled={!page} onClick={() => setPage(page - 1)}>Previous</Button>
              <span>{page + 1} / {Math.ceil(packets.length / pageSize)}</span>
              <Button variant="outline" size="sm" disabled={(page + 1) * pageSize >= packets.length} onClick={() => setPage(page + 1)}>Next</Button>
            </div>
          )}
        </section>
      )}
    </>
  );
}

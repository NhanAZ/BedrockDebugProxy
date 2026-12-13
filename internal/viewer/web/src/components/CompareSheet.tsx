import * as React from "react";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetDescription } from "@/components/ui/sheet";
import { formatCount } from "@/lib/logic";

interface Change {
  path: string;
  before: string;
  after: string;
}

interface Comparison {
  sequences: number[];
  digests: string[];
  sizes: number[];
  preview: number[];
  fields: Change[] | null;
  offsets: Change[] | null;
  byte_changes: number;
  limited: boolean;
}

export function CompareSheet({ sequences, onClose }: { sequences: string; onClose: () => void }) {
  const [result, setResult] = React.useState<Comparison>();
  const [error, setError] = React.useState("");
  React.useEffect(() => {
    const controller = new AbortController();
    fetch("api/compare?" + new URLSearchParams({ sequences }), { signal: controller.signal })
      .then(async (response) => {
        const data = await response.json();
        if (!response.ok) throw new Error(data.error);
        if (!controller.signal.aborted) setResult(data);
      })
      .catch((err) => { if (!controller.signal.aborted) setError(String(err)); });
    return () => controller.abort();
  }, [sequences]);

  return (
    <Sheet open onOpenChange={(next) => { if (!next) onClose(); }}>
      <SheetContent className="gap-0 sm:max-w-2xl">
        <SheetHeader>
          <SheetTitle>Compare marked events</SheetTitle>
          <SheetDescription>Earlier sequence on the left. Field paths start inside event.data. Byte offsets start at zero.</SheetDescription>
        </SheetHeader>
        <div className="themed-scroll flex-1 space-y-4 overflow-auto p-5 text-xs">
          {error ? <p role="alert" className="text-destructive">{error}</p>
            : result ? <ComparisonResult result={result} /> : <p role="status">Comparing...</p>}
        </div>
      </SheetContent>
    </Sheet>
  );
}

function ComparisonResult({ result }: { result: Comparison }) {
  const [a, b] = result.sequences;
  const hasBoth = result.digests.every(Boolean);
  const partial = result.preview.some((n, i) => n < result.sizes[i]);
  const table = (title: string, changes: Change[]) => (
    <table className="w-full table-fixed text-left font-mono text-[11px]">
      <thead><tr className="border-b bg-muted/50">
        <th className="p-2">{title}</th><th className="p-2">#{a}</th><th className="p-2">#{b}</th>
      </tr></thead>
      <tbody>{changes.map(({ path, before, after }) => (
        <tr key={path} className="border-b align-top">
          <td className="break-all whitespace-pre-wrap p-2">{path || "(root)"}</td>
          <td className="break-all whitespace-pre-wrap bg-amber-500/10 p-2">{before}</td>
          <td className="break-all whitespace-pre-wrap bg-sky-500/10 p-2">{after}</td>
        </tr>
      ))}</tbody>
    </table>
  );
  return (
    <>
      <div className="grid grid-cols-2 gap-3">
        {result.sequences.map((n, i) => (
          <div key={n} className="space-y-1 rounded-md border p-3">
            <h3 className="font-semibold">#{n}</h3>
            {result.digests[i] ? <>
              <p>Preview covers {formatCount(result.preview[i])} of {formatCount(result.sizes[i])} bytes</p>
              <p className="break-all font-mono text-[10px] text-muted-foreground">SHA-256 {result.digests[i]}</p>
            </> : <p>No blob</p>}
          </div>
        ))}
      </div>
      <h3 className="font-semibold">Field changes</h3>
      {result.fields && table("Pointer", result.fields)}
      {!result.fields && !result.limited && <p>No differences in event data.</p>}
      {result.limited && <p role="status">Partial comparison. Reached 128 changes, depth 96 or a path over 1024 bytes.</p>}
      <h3 className="font-semibold">Byte changes</h3>
      {hasBoth ? <>
        <p>{result.digests[0] === result.digests[1] ? "Recorded SHA-256 digests match." : "Recorded SHA-256 digests differ."} Changed positions in preview · {formatCount(result.byte_changes)}</p>
        {partial && <p className="text-amber-700 dark:text-amber-300">Only the preview is compared. More bytes exist beyond it.</p>}
        {result.byte_changes > 128 && <p>Showing the first 128 differing offsets.</p>}
        {result.offsets && table("Offset", result.offsets)}
      </> : <p>Byte comparison requires two blobs.</p>}
    </>
  );
}

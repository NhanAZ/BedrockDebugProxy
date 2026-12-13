import * as React from "react";
import { Bookmark, Download } from "lucide-react";
import { Button } from "@/components/ui/button";
import { CompareSheet } from "@/components/CompareSheet";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";

interface Props {
  sequences: string;
  active: boolean;
  onFilter: (value: string) => void;
  onClear: () => void;
}

export function MarkedEvents({ sequences, active, onFilter, onClear }: Props) {
  const [open, setOpen] = React.useState(false);
  const [comparing, setComparing] = React.useState(false);
  const [status, setStatus] = React.useState("");
  const [loading, setLoading] = React.useState(false);
  const count = sequences.split(",").length;
  const argument = `--sequences ${sequences}`;

  async function download() {
    setLoading(true);
    setStatus("");
    try {
      const response = await fetch("api/marked?" + new URLSearchParams({ sequences }));
      if (!response.ok) throw new Error((await response.json()).error);
      const url = URL.createObjectURL(await response.blob());
      const a = document.createElement("a");
      a.href = url;
      a.download = "marked-events.jsonl";
      a.click();
      window.setTimeout(() => URL.revokeObjectURL(url), 30000);
    } catch (err) {
      setStatus(String(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <>
    <Popover open={open} onOpenChange={(next) => { setOpen(next); setStatus(""); }}>
      <PopoverTrigger asChild>
        <Button variant={active ? "secondary" : "outline"} size="sm" className="h-8">
          <Bookmark className="fill-amber-500 text-amber-600" />Marked {count}
        </Button>
      </PopoverTrigger>
      <PopoverContent collisionPadding={8} aria-label="Marked events"
        className="themed-scroll max-h-[var(--radix-popover-content-available-height)] w-80 max-w-[calc(100vw-1rem)] space-y-3 overflow-auto p-4 text-xs">
        <div className="flex justify-between font-semibold">
          <span>Marked events</span><span>{count} / 512</span>
        </div>
        <p className="text-muted-foreground">Marks last until you reload. Filtering keeps the other conditions. Export includes all marks across pages.</p>
        <div className="flex gap-2">
          <Button size="sm" onClick={() => { onFilter(active ? "" : sequences); setOpen(false); }}>
            {active ? "Remove mark filter" : "Show marked only"}
          </Button>
          <Button variant="ghost" size="sm" onClick={onClear}>Clear marks</Button>
        </div>
        <Button size="sm" variant="outline" disabled={count !== 2} onClick={() => { setOpen(false); setComparing(true); }}>
          {count === 2 ? "Compare marked events" : "Mark exactly two to compare"}
        </Button>
        <code className="themed-scroll block max-h-20 overflow-auto break-all rounded border bg-muted p-2 select-all">{argument}</code>
        <Button variant="outline" size="sm" onClick={async () => {
          try { await navigator.clipboard.writeText(argument); setStatus("Copied inspect argument"); }
          catch { setStatus("Select and copy the argument above."); }
        }}>Copy inspect argument</Button>
        <p className="text-muted-foreground">JSON Lines can contain private data and keys. Referenced blobs stay in the capture. Maximum 16 MiB.</p>
        <Button variant="outline" size="sm" onClick={download} disabled={loading}>
          <Download />{loading ? "Preparing..." : "Download marked JSONL"}
        </Button>
        <p role="status" className="break-words empty:hidden">{status}</p>
      </PopoverContent>
    </Popover>
    {comparing && <CompareSheet sequences={sequences} onClose={() => setComparing(false)} />}
    </>
  );
}

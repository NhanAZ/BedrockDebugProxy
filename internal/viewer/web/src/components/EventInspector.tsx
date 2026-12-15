import * as React from "react";
import {
  ArrowLeft,
  AlertCircle,
  AlertTriangle,
  Binary,
  Braces,
  Check,
  ChevronDown,
  ChevronUp,
  Copy,
  FileCode2,
  Loader2,
  MousePointerClick,
  X,
} from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { DirectionBadge } from "@/components/DirectionBadge";
import { HexDump } from "@/components/HexDump";
import { JsonTree } from "@/components/JsonTree";
import { eventClock, formatBytes, formatDuration } from "@/lib/logic";
import type { EventDetailResponse } from "@/types/capture";

export type InspectorTab = "decoded" | "raw" | "blob";

const MAX_RAW_JSON_DISPLAY_CHARS = 250000;

interface EventInspectorProps {
  selectedSequence: number | null;
  detail: EventDetailResponse | null;
  loading: boolean;
  error: string | null;
  activeTab: InspectorTab;
  canStepPrevious: boolean;
  canStepNext: boolean;
  onChangeTab: (tab: InspectorTab) => void;
  onStepPrevious: () => void;
  onStepNext: () => void;
  onReturnToStream: () => void;
  onClearSelection: () => void;
  onStatusMessage: (message: string) => void;
}

export function EventInspector({
  selectedSequence,
  detail,
  loading,
  error,
  activeTab,
  canStepPrevious,
  canStepNext,
  onChangeTab,
  onStepPrevious,
  onStepNext,
  onReturnToStream,
  onClearSelection,
  onStatusMessage,
}: EventInspectorProps) {
  const [copiedJson, setCopiedJson] = React.useState(false);

  const event = detail?.event ?? null;

  const formattedRawJson = React.useMemo(() => {
    if (!event) return { text: "", truncated: false, fullLength: 0 };
    const full = JSON.stringify(event, null, 2);
    if (full.length > MAX_RAW_JSON_DISPLAY_CHARS) {
      return {
        text: full.slice(0, MAX_RAW_JSON_DISPLAY_CHARS),
        truncated: true,
        fullLength: full.length,
      };
    }
    return { text: full, truncated: false, fullLength: full.length };
  }, [event]);

  const handleCopyJson = async () => {
    if (!event) return;
    await navigator.clipboard.writeText(JSON.stringify(event, null, 2));
    setCopiedJson(true);
    onStatusMessage(`Copied event #${event.sequence} as JSON`);
    setTimeout(() => setCopiedJson(false), 1600);
  };

  if (selectedSequence === null) {
    return (
      <aside
        id="event-inspector"
        tabIndex={-1}
        aria-labelledby="details-heading"
        className="flex h-full min-h-0 flex-col items-center justify-center gap-3 bg-card/20 p-8 text-center"
      >
        <div className="flex size-10 items-center justify-center rounded-full border bg-muted/40 text-muted-foreground">
          <MousePointerClick className="size-5" />
        </div>
        <div className="space-y-1">
          <h2 id="details-heading" className="text-sm font-semibold text-foreground">
            Event Inspector
          </h2>
          <p className="max-w-xs text-xs text-muted-foreground">
            Select an event from the stream to inspect its envelope metadata, decoded JSON fields,
            and raw content-addressed blob bytes.
          </p>
        </div>
      </aside>
    );
  }

  if (error && !event) {
    return (
      <aside
        id="event-inspector"
        tabIndex={-1}
        aria-labelledby="details-heading"
        className="flex h-full min-h-0 flex-col bg-card/20 p-4"
      >
        <h2 id="details-heading" className="sr-only">
          Event Inspector
        </h2>
        <Alert variant="destructive">
          <AlertCircle className="size-4" />
          <AlertTitle>Unable to load event #{selectedSequence}</AlertTitle>
          <AlertDescription className="font-mono text-[11px]">{error}</AlertDescription>
        </Alert>
      </aside>
    );
  }

  const decodeStatus = event?.packet?.decode_status;
  const decodeLower = decodeStatus?.toLowerCase();
  const blobBadge = event?.blob
    ? event.blob.size === 0
      ? "Empty"
      : formatBytes(event.blob.size)
    : "None";

  const metaFields: Array<[string, string]> = event
    ? [
        ["Sequence", `#${event.sequence}`],
        ["Elapsed", formatDuration(event.elapsed_nano)],
        ["Timestamp", eventClock(event.time)],
        ["Kind", event.kind],
        ["Channel", event.channel || "-"],
        ["Hop", event.hop ? String(event.hop) : "-"],
        [
          "Packet",
          event.packet?.name
            ? `${event.packet.name} (0x${event.packet.id.toString(16).padStart(2, "0")})`
            : event.packet
              ? `ID ${event.packet.id}`
              : "-",
        ],
        ["Decode", decodeStatus || "-"],
      ]
    : [];

  if (event?.stage) metaFields.push(["Stage", event.stage]);
  if (event?.kind === "import.source") metaFields.push(["Private source", "Complete original file"]);
  if (event?.blob?.representation === "unparsed_packet") metaFields.push(["Byte boundary", "Includes unreadable or conflicting header"]);
  if (event?.packet?.go_type) metaFields.push(["Go Type", event.packet.go_type]);
  if (event?.session_id) metaFields.push(["Session ID", event.session_id]);
  if (event?.connection_id) metaFields.push(["Connection ID", event.connection_id]);
  if (event?.source?.address || event?.destination?.address) {
    metaFields.push([
      "Endpoints",
      `${event.source?.address || "?"} -> ${event.destination?.address || "?"}`,
    ]);
  }
  if (event?.parent_sequence != null) {
    metaFields.push(["Parent Seq", `#${event.parent_sequence}`]);
  }

  return (
    <aside
      id="event-inspector"
      tabIndex={-1}
      aria-labelledby="details-heading"
      className="@container flex h-full min-h-0 flex-col bg-card/20"
    >
      <div className="flex flex-wrap items-center justify-between gap-2 border-b bg-card/60 px-3 py-2 shrink-0">
        <div className="flex items-center gap-2 min-w-0">
          <Badge variant="outline" className="font-mono text-[11px] tabular-nums shrink-0">
            #{event?.sequence ?? selectedSequence}
          </Badge>
          <h2 id="details-heading" className="truncate text-xs font-semibold text-foreground">
            {event?.packet?.name || event?.kind || "Loading event..."}
          </h2>
          {event?.direction && <DirectionBadge direction={event.direction} />}
          {decodeStatus && (
            <Badge
              variant={
                decodeLower === "not_yet_decoded"
                  ? "amber"
                  : decodeLower !== "decoded"
                    ? "destructive"
                    : "secondary"
              }
              className="font-mono text-[10px]"
            >
              {decodeStatus}
            </Badge>
          )}
          {loading && <Loader2 className="size-3.5 animate-spin text-muted-foreground shrink-0" />}
        </div>

        <div className="flex flex-wrap items-center gap-1 ml-auto">
          <Button variant="ghost" size="icon-sm" aria-label="Back to event stream"
            title="Back to event stream" onClick={onReturnToStream}>
            <ArrowLeft className="size-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Previous event"
            disabled={!canStepPrevious}
            onClick={onStepPrevious}
          >
            <ChevronUp className="size-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Next event"
            disabled={!canStepNext}
            onClick={onStepNext}
          >
            <ChevronDown className="size-3.5" />
          </Button>
          <Button
            id="copy-json"
            type="button"
            variant="outline"
            size="sm"
            disabled={!event}
            onClick={handleCopyJson}
            className="h-7 gap-1.5 px-2.5"
          >
            {copiedJson ? (
              <Check className="size-3 text-emerald-500" />
            ) : (
              <Copy className="size-3" />
            )}
            <span>{copiedJson ? "Copied" : "Copy JSON"}</span>
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Clear event selection"
            onClick={onClearSelection}
          >
            <X className="size-3.5" />
          </Button>
        </div>
      </div>

      <Tabs
        value={activeTab}
        onValueChange={(val) => onChangeTab(val as InspectorTab)}
        className="flex flex-1 min-h-0 flex-col gap-0"
      >
        <div className="flex items-center justify-between border-b bg-card/30 px-3 py-1.5 shrink-0">
          <TabsList aria-label="Event details" className="viewer-tabs">
            <TabsTrigger value="decoded" className="gap-1.5">
              <Braces className="size-3" />
              <span>Decoded</span>
            </TabsTrigger>
            <TabsTrigger value="raw" className="gap-1.5">
              <FileCode2 className="size-3" />
              <span>Raw JSON</span>
            </TabsTrigger>
            <TabsTrigger value="blob" className="gap-1.5">
              <Binary className="size-3" />
              <span>Blob Bytes</span>
              <Badge variant="secondary" className="px-1 py-0 text-[10px] font-mono">
                {blobBadge}
              </Badge>
            </TabsTrigger>
          </TabsList>
        </div>

        <div id="event-details" className="themed-scroll flex-1 min-h-0 overflow-auto p-3 space-y-3">
          {error && (
            <Alert variant="destructive">
              <AlertCircle className="size-4" />
              <AlertTitle>Refresh warning</AlertTitle>
              <AlertDescription className="font-mono text-[11px]">{error}</AlertDescription>
            </Alert>
          )}

          {event?.error && (
            <Alert variant="destructive">
              <AlertCircle className="size-4" />
              <AlertTitle className="flex flex-wrap items-center gap-2">
                <span>{event.error.operation || "Error"}</span>
                {event.error.type && (
                  <Badge variant="outline" className="font-mono text-[10px]">
                    {event.error.type}
                  </Badge>
                )}
                {event.error.timeout && <Badge variant="amber">timeout</Badge>}
                {event.error.temporary && <Badge variant="secondary">temporary</Badge>}
              </AlertTitle>
              <AlertDescription className="font-mono text-[11px] break-all">
                {event.error.message}
              </AlertDescription>
            </Alert>
          )}

          {event?.packet?.unread_bytes ? (
            <Alert variant="amber">
              <AlertTriangle className="size-4" />
              <AlertDescription>
                Packet left{" "}
                <strong className="font-mono">{event.packet.unread_bytes} unread bytes</strong>{" "}
                after decoding. Raw payload remains intact in Blob Bytes.
              </AlertDescription>
            </Alert>
          ) : null}

          {event?.annotations && event.annotations.length > 0 && (
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-[11px] text-muted-foreground">Annotations:</span>
              {event.annotations.map((note, idx) => (
                <Badge key={`${idx}-${note}`} variant="outline" className="font-mono text-[10px]">
                  {note}
                </Badge>
              ))}
            </div>
          )}

          <TabsContent value="decoded" className="mt-0 space-y-3">
            {event ? (
              <>
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
                  {metaFields.map(([label, val]) => (
                    <div
                      key={label}
                      className="rounded-md border bg-background/60 px-2.5 py-1.5 min-w-0"
                    >
                      <span className="block text-[10px] text-muted-foreground">{label}</span>
                      <strong
                        title={val}
                        className="block truncate font-mono text-[11px] font-medium text-foreground"
                      >
                        {val}
                      </strong>
                    </div>
                  ))}
                </div>
                <JsonTree value={event} />
              </>
            ) : (
              <div className="py-8 text-center text-xs text-muted-foreground">
                Loading event details...
              </div>
            )}
          </TabsContent>

          <TabsContent value="raw" className="mt-0 space-y-2">
            {event ? (
              <>
                {formattedRawJson.truncated && (
                  <Alert variant="amber">
                    <AlertTriangle className="size-4" />
                    <AlertDescription>
                      Raw JSON display clipped at {MAX_RAW_JSON_DISPLAY_CHARS.toLocaleString()} of{" "}
                      {formattedRawJson.fullLength.toLocaleString()} characters to keep scrolling
                      responsive. Use Copy JSON for the complete event.
                    </AlertDescription>
                  </Alert>
                )}
                <pre className="themed-scroll overflow-auto rounded-md border bg-background/70 p-3 font-mono text-[11px] leading-relaxed text-foreground whitespace-pre-wrap break-words">
                  {formattedRawJson.text}
                </pre>
              </>
            ) : null}
          </TabsContent>

          <TabsContent value="blob" className="mt-0">
            <HexDump
              blob={event?.blob}
              blobPreview={detail?.blob_preview}
              fields={detail?.wire_fields}
              truncated={Boolean(detail?.blob_preview_truncated)}
              loading={loading}
              onStatusMessage={onStatusMessage}
            />
          </TabsContent>
        </div>
      </Tabs>
    </aside>
  );
}

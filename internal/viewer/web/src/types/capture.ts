export type Direction = "client_to_server" | "server_to_client" | "internal" | "unknown" | "";
export type Severity = "debug" | "info" | "warn" | "error" | "";
export type VerificationState = "pending" | "verifying" | "verified" | "failed";

export interface Endpoint {
  network?: string;
  address?: string;
}

export interface PacketInfo {
  id: number;
  name?: string;
  go_type?: string;
  sender_sub_client?: number;
  target_sub_client?: number;
  decode_status?: string;
  unread_bytes?: number;
}

export interface BlobSummary {
  size: number;
  media_type?: string;
  representation?: string;
}

export interface BlobRef {
  sha256: string;
  size: number;
  path: string;
  media_type?: string;
  representation?: string;
}

export interface ErrorInfo {
  operation?: string;
  message: string;
  type?: string;
  temporary?: boolean;
  timeout?: boolean;
}

export interface CaptureGenerator {
  name: string;
  version?: string;
  commit?: string;
  go_version: string;
  goos: string;
  goarch: string;
  executable?: string;
}

export interface CaptureOptions {
  sync_each_event: boolean;
  raw_layers?: string[];
  values?: Record<string, string>;
}

export interface CaptureCounts {
  events: number;
  blobs: number;
  blob_bytes: number;
  write_errors: number;
  dropped: number;
  truncated: number;
  decode_errors: number;
}

export interface Completeness {
  complete: boolean;
  limitations?: string[];
}

export interface Manifest {
  schema: string;
  capture_id: string;
  started_at: string;
  ended_at?: string;
  status: string;
  failure?: string;
  generator: CaptureGenerator;
  options: CaptureOptions;
  events_path: string;
  blob_root: string;
  counts: CaptureCounts;
  completeness: Completeness;
}

export interface FilterValues {
  directions: string[];
  kinds: string[];
  packets: string[];
  channels: string[];
}

export interface VerificationProgress {
  phase: string;
  events: number;
  blobs: number;
  last_sequence?: number;
}

export interface SessionResponse {
  manifest: Manifest;
  events: number;
  blobs: number;
  filters: FilterValues;
  blob_preview_bytes: number;
  mode: "live" | "closed";
  verification: VerificationState;
  verification_issues?: string[];
  verification_progress?: VerificationProgress | null;
}

export interface EventRow {
  sequence: number;
  time: string;
  elapsed_nano: string;
  hop?: number;
  direction?: Direction;
  kind: string;
  severity?: Severity;
  channel?: string;
  stage?: string;
  packet?: PacketInfo | null;
  blob?: BlobSummary | null;
  error?: ErrorInfo | null;
  problem: boolean;
  summary: string;
}

export interface EventsResponse {
  offset: number;
  limit: number;
  total: number;
  rows: EventRow[];
}

export interface TrafficBucket {
  events: number;
  bytes: number;
  first_sequence?: number;
  last_sequence?: number;
  offset: number;
}

export interface TrafficSeries {
  kind: string;
  channel: string;
  direction: Direction;
  connection_id: string;
  hop: number;
  events: number;
  bytes: number;
  blob_references: number;
  min_bytes?: number;
  max_bytes?: number;
  length_histogram?: Record<string, number>;
  buckets: TrafficBucket[];
  packets?: (TrafficBucket & Pick<PacketInfo, "id" | "name" | "decode_status">)[];
}

export interface TrafficSnapshot {
  matched: number;
  observations: number;
  interval_nano: string;
  series: TrafficSeries[];
}

export interface CaptureEvent {
  schema: string;
  sequence: number;
  time: string;
  unix_nano: string;
  elapsed_nano: string;
  capture_id: string;
  session_id?: string;
  connection_id?: string;
  hop?: number;
  kind: string;
  severity?: Severity;
  direction?: Direction;
  channel?: string;
  stage?: string;
  source?: Endpoint | null;
  destination?: Endpoint | null;
  parent_sequence?: number | null;
  packet?: PacketInfo | null;
  blob?: BlobRef | null;
  data?: unknown;
  error?: ErrorInfo | null;
  annotations?: string[];
}

export interface WireFields {
  sequence: number;
  size: number;
  packet?: string;
  issue?: string;
  limited?: boolean;
  linked_bytes: number;
  spans: { path: string; offset: number; length: number; encoding: string; value: string }[];
}

export interface EventDetailResponse {
  wire_fields?: WireFields;
  event: CaptureEvent;
  blob_preview?: string;
  blob_preview_truncated: boolean;
}

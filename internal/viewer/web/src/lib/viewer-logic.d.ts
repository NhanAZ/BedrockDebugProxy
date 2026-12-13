export const MAX_JSON_TREE_NODES: number;
export const DEFAULT_PAGE_SIZE: number;
export const PAGE_SIZE_OPTIONS: number[];

export interface HexDumpLine {
  offset: string;
  hexLeft: string;
  hexRight: string;
  ascii: string;
}

export interface TextPreviewResult {
  text: string;
  isLikelyText: boolean;
  isJson: boolean;
}

export interface HexDumpResult {
  bytes: Uint8Array;
  hasBlob: boolean;
  isEmpty: boolean;
  byteLength: number;
  statusText: string;
  hexText: string;
  lines: HexDumpLine[];
  textPreview: TextPreviewResult | null;
}

export interface JsonContainerNode {
  kind: "object" | "array";
  key: string;
  path: string;
  totalChildren: number;
  children: JsonTreeNode[];
}

export interface JsonPrimitiveNode {
  kind: "primitive";
  key: string;
  path: string;
  valueType: "null" | "string" | "number" | "boolean" | "undefined" | "bigint" | "symbol" | "function" | "object";
  displayValue: string;
  rawValue: unknown;
}

export type JsonTreeNode = JsonContainerNode | JsonPrimitiveNode;

export interface BoundedJsonTreeResult {
  root: JsonTreeNode | null;
  nodeCount: number;
  clipped: boolean;
  maxNodes: number;
}

export function formatCount(value: number): string;
export function formatDuration(nanoseconds: string | number | bigint | null | undefined): string;
export function formatBytes(bytes: number | null | undefined): string;
export function eventClock(value: string | null | undefined): string;
export function flowMeta(direction: string | null | undefined): {
  code: string;
  label: string;
  tone: "client" | "server" | "internal" | "unknown";
};
export function classifyRow(row: {
  problem?: boolean;
  packet?: { decode_status?: string } | null;
}): "pending" | "problem" | "normal";
export const exactFields: [string, string][];
export function exactFilterError(values: Record<string, string>): string;
export function shouldFollowTail(params: { live?: boolean; wasLive?: boolean; follow?: boolean }): boolean;
export function buildFilterQuery(params: {
  offset: number;
  limit: number;
  search?: string;
  sequences?: string;
  direction?: string;
  packet?: string;
  kind?: string;
  channel?: string;
  exact?: Record<string, string>;
  problems?: boolean;
  live?: boolean;
  wasLive?: boolean;
  follow?: boolean;
}): string;
export function computePageState(
  offset: number,
  limit: number,
  total: number,
  rowCount: number,
): {
  page: number;
  pages: number;
  start: number;
  end: number;
  canPrevious: boolean;
  canNext: boolean;
};
export function resolvePageOffset(
  value: string | number,
  limit: number,
  total: number,
): { page: number; pages: number; offset: number } | null;
export function decodeBase64Bytes(encodedBase64: string | undefined | null): Uint8Array;
export function previewSpan(base: number, start: number, length: number, hex: boolean): [number, number];
export function findPreviewBytes(bytes: Uint8Array, mode: "hex" | "text" | "offset", query: string): {
  offsets: number[];
  length: number;
  error?: string;
};
export function readPreviewValues(bytes: Uint8Array, offset: number, littleEndian: boolean): Record<string, number | bigint>;
export function formatHexDump(
  encodedBase64: string | undefined | null,
  truncated: boolean | undefined,
  blob: { size?: number; media_type?: string; representation?: string } | null | undefined,
): HexDumpResult;
export function decodeTextPreview(bytes: Uint8Array, mediaType?: string): TextPreviewResult | null;
export function buildVerificationStatusText(
  verificationProgress: { phase?: string; events?: number; blobs?: number } | null | undefined,
  eventStatus: string,
): string;
export function buildBoundedJsonTree(
  rootKey: string,
  rootValue: unknown,
  maxNodes?: number,
): BoundedJsonTreeResult;

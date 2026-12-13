import * as rawLogic from "./viewer-logic.mjs";
import type { BlobRef } from "@/types/capture";

export const MAX_JSON_TREE_NODES: number = rawLogic.MAX_JSON_TREE_NODES;
export const DEFAULT_PAGE_SIZE: number = rawLogic.DEFAULT_PAGE_SIZE;
export const PAGE_SIZE_OPTIONS: number[] = rawLogic.PAGE_SIZE_OPTIONS;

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
  valueType: string;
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

export const formatCount: (value: number) => string = rawLogic.formatCount;
export const formatDuration: (nanoseconds: string | number | bigint | null | undefined) => string =
  rawLogic.formatDuration;
export const formatBytes: (bytes: number | null | undefined) => string = rawLogic.formatBytes;
export const eventClock: (value: string | null | undefined) => string = rawLogic.eventClock;
export const flowMeta: (direction: string | null | undefined) => {
  code: string;
  label: string;
  tone: "client" | "server" | "internal" | "unknown";
} = rawLogic.flowMeta;
export const classifyRow: (row: {
  problem?: boolean;
  packet?: { decode_status?: string } | null;
}) => "pending" | "problem" | "normal" = rawLogic.classifyRow;
export const exactFields: string[][] = rawLogic.exactFields;
export const exactFilterError: (values: Record<string, string>) => string = rawLogic.exactFilterError;
export const shouldFollowTail: (params: { live?: boolean; wasLive?: boolean; follow?: boolean }) => boolean = rawLogic.shouldFollowTail;
export const buildFilterQuery: (params: {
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
}) => string = rawLogic.buildFilterQuery;
export const computePageState: (
  offset: number,
  limit: number,
  total: number,
  rowCount: number,
) => {
  page: number;
  pages: number;
  start: number;
  end: number;
  canPrevious: boolean;
  canNext: boolean;
} = rawLogic.computePageState;
export const resolvePageOffset: (
  value: string | number,
  limit: number,
  total: number,
) => { page: number; pages: number; offset: number } | null = rawLogic.resolvePageOffset;
export const formatHexDump: (
  encodedBase64: string | undefined | null,
  truncated: boolean | undefined,
  blob: Partial<BlobRef> | null | undefined,
) => HexDumpResult = rawLogic.formatHexDump;
export const buildVerificationStatusText: (
  verificationProgress: { phase?: string; events?: number; blobs?: number } | null | undefined,
  eventStatus: string,
) => string = rawLogic.buildVerificationStatusText;
export const buildBoundedJsonTree: (
  rootKey: string,
  rootValue: unknown,
  maxNodes?: number,
) => BoundedJsonTreeResult = rawLogic.buildBoundedJsonTree;

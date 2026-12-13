export const MAX_JSON_TREE_NODES = 4000;
export const DEFAULT_PAGE_SIZE = 100;
export const PAGE_SIZE_OPTIONS = [50, 100, 250, 500];

const numberFormatter = new Intl.NumberFormat();

/**
 * Formats integer counts with locale grouping separators.
 * @param {number} value
 * @returns {string}
 */
export function formatCount(value) {
  const num = Number(value);
  if (!Number.isFinite(num)) return "0";
  return numberFormatter.format(num);
}

/**
 * Formats nanosecond durations into compact human-readable units.
 * @param {string|number|bigint|null|undefined} nanoseconds
 * @returns {string}
 */
export function formatDuration(nanoseconds) {
  let nanos = 0n;
  try {
    if (typeof nanoseconds === "bigint") {
      nanos = nanoseconds;
    } else if (typeof nanoseconds === "number" && Number.isFinite(nanoseconds)) {
      nanos = BigInt(Math.trunc(nanoseconds));
    } else if (typeof nanoseconds === "string" && nanoseconds.trim() !== "") {
      nanos = BigInt(nanoseconds.trim());
    }
  } catch {
    return "-";
  }
  if (nanos < 0n) nanos = 0n;
  const milliseconds = Number(nanos / 1000000n);
  if (milliseconds < 1000) return `${milliseconds} ms`;
  const seconds = milliseconds / 1000;
  if (seconds < 60) return `${seconds.toFixed(seconds < 10 ? 2 : 1)} s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ${(seconds % 60).toFixed(1)}s`;
  const hours = Math.floor(minutes / 60);
  const remMinutes = minutes % 60;
  return `${hours}h ${remMinutes}m ${(seconds % 60).toFixed(0)}s`;
}

/**
 * Formats byte lengths into IEC units for manifests and badges.
 * @param {number|null|undefined} bytes
 * @returns {string}
 */
export function formatBytes(bytes) {
  const value = Number(bytes);
  if (!Number.isFinite(value) || value < 0) return "-";
  if (value < 1024) return `${value} B`;
  const units = ["KiB", "MiB", "GiB", "TiB"];
  let scaled = value;
  let unitIndex = -1;
  while (scaled >= 1024 && unitIndex < units.length - 1) {
    scaled /= 1024;
    unitIndex += 1;
  }
  const precision = scaled < 10 ? 2 : scaled < 100 ? 1 : 0;
  return `${scaled.toFixed(precision)} ${units[unitIndex]}`;
}

/**
 * Formats ISO capture timestamps to HH:MM:SS.mmm in 24-hour local time.
 * @param {string|null|undefined} value
 * @returns {string}
 */
export function eventClock(value) {
  const date = new Date(value || "");
  if (Number.isNaN(date.getTime())) return value || "-";
  return date.toLocaleTimeString([], {
    hour12: false,
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    fractionalSecondDigits: 3,
  });
}

/**
 * Returns display metadata for a capture direction.
 * @param {string|null|undefined} direction
 * @returns {{ code: string, label: string, tone: "client" | "server" | "internal" | "unknown" }}
 */
export function flowMeta(direction) {
  switch (direction) {
    case "client_to_server":
      return { code: "C → S", label: "Client → Server", tone: "client" };
    case "server_to_client":
      return { code: "S → C", label: "Server → Client", tone: "server" };
    case "internal":
      return { code: "LOCAL", label: "Internal", tone: "internal" };
    default:
      return { code: "?", label: "Unknown", tone: "unknown" };
  }
}

/**
 * Distinguishes pending raw packet decodes from real errors/problems.
 * @param {{ problem?: boolean, packet?: { decode_status?: string } | null }} row
 * @returns {"pending" | "problem" | "normal"}
 */
export function classifyRow(row) {
  const decodeStatus = row?.packet?.decode_status?.toLowerCase();
  if (decodeStatus === "not_yet_decoded") {
    return "pending";
  }
  if (row?.problem) {
    return "problem";
  }
  return "normal";
}

export const exactFields = [
  ["display_filter", "Display filter"],
  ["packet_id", "Packet ID"],
  ["hop", "Hop"],
  ["min_bytes", "Minimum bytes"],
  ["max_bytes", "Maximum bytes"],
  ["from_sequence", "First sequence"],
  ["to_sequence", "Last sequence"],
  ["stage", "Stage"],
  ["decode_status", "Decode status"],
  ["connection", "Connection ID"],
  ["exclude_connection", "Hide connection ID"],
  ["exclude_ids", "Hide packet IDs"],
];

// Keep integers as strings on the wire, even above Number.MAX_SAFE_INTEGER.
export function exactFilterError(values) {
  for (const [key, label] of exactFields) {
    const value = values[key];
    if (!value) continue;
    if (key === "display_filter") {
      if (new TextEncoder().encode(value).length > 4096) return "Use at most 4096 bytes for the display filter.";
      continue;
    }
    if (key === "connection" || key === "exclude_connection" || key === "stage" || key === "decode_status") continue;
    if (key === "exclude_ids") {
      const ids = value.split(",");
      if (ids.length > 512 || ids.some((id) => id.length > 32 || !/^(?:[0-9]+|0x[0-9a-fA-F]+)$/.test(id) || BigInt(id) > 0xffffffffn)) {
        return "Enter up to 512 packet IDs separated by commas without spaces.";
      }
      continue;
    }
    if (value.length > 32) return `Use at most 32 characters for ${label}.`;
    if (key === "packet_id") {
      if (!/^(?:[0-9]+|0x[0-9a-fA-F]+)$/.test(value) || BigInt(value) > 0xffffffffn) {
        return "Enter a 32-bit packet ID in decimal or 0x hex.";
      }
    } else if (key.endsWith("_bytes") || key.endsWith("_sequence") || key === "hop") {
      const max = key.endsWith("_sequence") ? 0xffffffffffffffffn : 0x7fffffffffffffffn;
      const min = key.endsWith("_bytes") ? 0n : 1n;
      if (!/^[0-9]+$/.test(value) || BigInt(value) < min || BigInt(value) > max) {
        return `${label} must be an integer from ${min} to ${max}.`;
      }
    }
  }
  if (values.min_bytes && values.max_bytes && BigInt(values.min_bytes) > BigInt(values.max_bytes)) {
    return "Minimum bytes cannot exceed maximum bytes.";
  }
  if (values.from_sequence && values.to_sequence && BigInt(values.from_sequence) > BigInt(values.to_sequence)) {
    return "First sequence cannot exceed last sequence.";
  }
  return "";
}

// A closing poll may observe a final burst after the last open manifest.
export function shouldFollowTail({ live = false, wasLive = false, follow = false }) {
  return Boolean(follow && (live || wasLive));
}

/**
 * Builds the shared event and traffic query.
 * @param {{
 *   offset: number,
 *   limit: number,
 *   search?: string,
 *   sequences?: string,
 *   direction?: string,
 *   packet?: string,
 *   kind?: string,
 *   channel?: string,
 *   exact?: Record<string, string>,
 *   problems?: boolean,
 *   live?: boolean,
 *   wasLive?: boolean,
 *   follow?: boolean,
 * }} params
 * @returns {string}
 */
export function buildFilterQuery(params) {
  const query = new URLSearchParams({
    offset: String(Math.max(0, params.offset || 0)),
    limit: String(Math.max(1, params.limit || DEFAULT_PAGE_SIZE)),
  });
  const fields = [
    ["q", params.search],
    ["sequences", params.sequences],
    ["direction", params.direction],
    ["packet", params.packet],
    ["kind", params.kind],
    ["channel", params.channel],
    ...exactFields.map(([key]) => [key, params.exact?.[key]]),
  ];
  for (const [key, raw] of fields) {
    const trimmed = typeof raw === "string" ? raw.trim() : "";
    if (trimmed) query.set(key, trimmed);
  }
  if (params.problems) query.set("problems", "true");
  if (shouldFollowTail(params)) query.set("tail", "true");
  return query.toString();
}

/**
 * Computes normalized pagination metrics for the current result slice.
 * @param {number} offset
 * @param {number} limit
 * @param {number} total
 * @param {number} rowCount
 */
export function computePageState(offset, limit, total, rowCount) {
  const safeLimit = Math.max(1, limit || DEFAULT_PAGE_SIZE);
  const safeTotal = Math.max(0, total || 0);
  const pages = safeTotal === 0 ? 0 : Math.ceil(safeTotal / safeLimit);
  const page = safeTotal === 0 ? 0 : Math.floor(Math.max(0, offset) / safeLimit) + 1;
  const start = safeTotal === 0 ? 0 : Math.max(0, offset) + 1;
  const end = safeTotal === 0 ? 0 : Math.min(Math.max(0, offset) + Math.max(0, rowCount), safeTotal);
  return {
    page,
    pages,
    start,
    end,
    canPrevious: offset > 0,
    canNext: offset + safeLimit < safeTotal,
  };
}

/**
 * Clamps a requested page number to valid pagination bounds and returns its offset.
 * @param {string|number} value
 * @param {number} limit
 * @param {number} total
 * @returns {{ page: number, pages: number, offset: number } | null}
 */
export function resolvePageOffset(value, limit, total) {
  const safeLimit = Math.max(1, limit || DEFAULT_PAGE_SIZE);
  const safeTotal = Math.max(0, total || 0);
  const pages = safeTotal === 0 ? 0 : Math.ceil(safeTotal / safeLimit);
  const parsed = typeof value === "number" ? Math.trunc(value) : Number.parseInt(String(value), 10);
  if (pages === 0 || !Number.isFinite(parsed)) {
    return null;
  }
  const page = Math.min(pages, Math.max(1, parsed));
  return {
    page,
    pages,
    offset: (page - 1) * safeLimit,
  };
}

/**
 * Decodes base64 preview bytes safely into a Uint8Array.
 * @param {string|undefined|null} encodedBase64
 * @returns {Uint8Array}
 */
export function decodeBase64Bytes(encodedBase64) {
  if (!encodedBase64) return new Uint8Array(0);
  const binary = atob(encodedBase64);
  return Uint8Array.from(binary, (character) => character.charCodeAt(0));
}

export function previewSpan(base, start, length, hex) {
  const stride = hex ? 3 : 1;
  const from = Math.max(0, start - base) * stride;
  const end = Math.min(hex ? 8 : 16, start + length - base);
  return [from, end * stride - (hex ? 1 : 0)];
}

export function findPreviewBytes(bytes, mode, query) {
  const offsets = [];
  if (!query) return { offsets, length: 0 };
  if (mode === "offset") {
    const value = query.trim();
    const offset = Number(value);
    if (!/^(?:\d+|0x[\da-f]+)$/i.test(value) || offset >= bytes.length) {
      return { offsets, length: 0, error: "Enter a decimal or 0x offset inside this preview." };
    }
    return { offsets: [offset], length: 1 };
  }
  let pattern;
  if (mode === "hex") {
    const hex = query.replace(/\s/g, "");
    if (!hex || hex.length % 2 || /[^\da-f]/i.test(hex)) {
      return { offsets, length: 0, error: "Enter hex byte pairs such as 0a ff." };
    }
    pattern = Uint8Array.from(hex.match(/../g), (pair) => parseInt(pair, 16));
  } else {
    pattern = new TextEncoder().encode(query);
  }
  // Prefix lengths allow overlapping matches without rescanning repeated bytes.
  const prefix = new Uint32Array(pattern.length);
  for (let i = 1, j = 0; i < pattern.length; i++) {
    while (j && pattern[i] !== pattern[j]) j = prefix[j - 1];
    if (pattern[i] === pattern[j]) j++;
    prefix[i] = j;
  }
  for (let i = 0, j = 0; i < bytes.length; i++) {
    while (j && bytes[i] !== pattern[j]) j = prefix[j - 1];
    if (bytes[i] === pattern[j]) j++;
    if (j === pattern.length) {
      offsets.push(i + 1 - j);
      j = prefix[j - 1];
    }
  }
  return { offsets, length: pattern.length };
}

export function readPreviewValues(bytes, offset, littleEndian) {
  if (!Number.isInteger(offset) || offset < 0 || offset >= bytes.length) return {};
  const view = new DataView(bytes.buffer, bytes.byteOffset + offset, bytes.length - offset);
  const values = { uint8: view.getUint8(0), int8: view.getInt8(0) };
  if (view.byteLength >= 2) {
    values.uint16 = view.getUint16(0, littleEndian);
    values.int16 = view.getInt16(0, littleEndian);
  }
  if (view.byteLength >= 4) {
    values.uint32 = view.getUint32(0, littleEndian);
    values.int32 = view.getInt32(0, littleEndian);
    values.float32 = view.getFloat32(0, littleEndian);
  }
  if (view.byteLength >= 8) {
    values.uint64 = view.getBigUint64(0, littleEndian);
    values.int64 = view.getBigInt64(0, littleEndian);
    values.float64 = view.getFloat64(0, littleEndian);
  }
  return values;
}

/**
 * Formats a bounded blob preview into status text, hex lines, and ASCII text.
 * Preserves the distinction between an absent blob and a zero-byte blob.
 * @param {string|undefined|null} encodedBase64
 * @param {boolean|undefined} truncated
 * @param {{ size?: number, media_type?: string, representation?: string } | null | undefined} blob
 */
export function formatHexDump(encodedBase64, truncated, blob) {
  if (!blob) {
    return {
      hasBlob: false,
      isEmpty: false,
      byteLength: 0,
      bytes: new Uint8Array(0),
      statusText: "No blob selected",
      hexText: "This event has no content-addressed blob.",
      lines: [],
      textPreview: null,
    };
  }
  const bytes = decodeBase64Bytes(encodedBase64);
  const lines = [];
  const rawLines = [];
  for (let offset = 0; offset < bytes.length; offset += 16) {
    const slice = bytes.slice(offset, offset + 16);
    const offsetHex = offset.toString(16).padStart(8, "0");
    const hexTokens = Array.from(slice, (byte) => byte.toString(16).padStart(2, "0"));
    const hexLeft = hexTokens.slice(0, 8).join(" ").padEnd(23, " ");
    const hexRight = hexTokens.slice(8, 16).join(" ").padEnd(23, " ");
    const hexCombined = hexTokens.join(" ").padEnd(47, " ");
    const ascii = Array.from(slice, (byte) => (byte >= 32 && byte <= 126 ? String.fromCharCode(byte) : ".")).join("");
    lines.push({ offset: offsetHex, hexLeft, hexRight, ascii });
    rawLines.push(`${offsetHex}  ${hexCombined}  |${ascii}|`);
  }
  const suffix = truncated ? ` of ${formatCount(blob.size ?? bytes.length)} bytes` : " bytes";
  const label = blob.representation || blob.media_type || "blob";
  const statusText = `${formatCount(bytes.length)}${suffix} · ${label}`;
  const hexText = rawLines.join("\n") || "Blob is empty.";
  return {
    hasBlob: true,
    isEmpty: bytes.length === 0,
    byteLength: bytes.length,
    bytes,
    statusText,
    hexText,
    lines,
    textPreview: decodeTextPreview(bytes, blob.media_type),
  };
}

/**
 * Decodes UTF-8 text when bytes appear mostly printable or media_type is text/JSON.
 * @param {Uint8Array} bytes
 * @param {string|undefined} mediaType
 * @returns {{ text: string, isLikelyText: boolean, isJson: boolean } | null}
 */
export function decodeTextPreview(bytes, mediaType) {
  if (!bytes || bytes.length === 0) return null;
  let controlCount = 0;
  for (const byte of bytes) {
    const allowedControl = byte === 9 || byte === 10 || byte === 13;
    if ((byte < 32 && !allowedControl) || byte === 127) {
      controlCount += 1;
    }
  }
  const text = new TextDecoder("utf-8", { fatal: false }).decode(bytes);
  const looksText = (mediaType && (mediaType.includes("json") || mediaType.startsWith("text/"))) ||
    controlCount / bytes.length < 0.05;
  let formatted = text;
  let isJson = false;
  if (looksText) {
    const trimmed = text.trim();
    if ((trimmed.startsWith("{") && trimmed.endsWith("}")) || (trimmed.startsWith("[") && trimmed.endsWith("]"))) {
      try {
        formatted = JSON.stringify(JSON.parse(trimmed), null, 2);
        isJson = true;
      } catch {
        // Keep raw decoded UTF-8 text when preview is truncated mid-JSON.
      }
    }
  }
  return {
    text: formatted,
    isLikelyText: Boolean(looksText),
    isJson,
  };
}

/**
 * Builds the live/verification status string shown in the stream status bar.
 * @param {{ phase?: string, events?: number, blobs?: number } | null | undefined} verificationProgress
 * @param {string} eventStatus
 * @returns {string}
 */
export function buildVerificationStatusText(verificationProgress, eventStatus) {
  if (verificationProgress) {
    const suffix = verificationProgress.phase === "manifest"
      ? "checking manifest"
      : `scanned ${formatCount(verificationProgress.events || 0)} events and verified ${formatCount(verificationProgress.blobs || 0)} blobs`;
    return `Verifying capture - ${suffix}`;
  }
  return eventStatus;
}

/**
 * Builds a bounded JSON tree model capped at maxNodes so huge decoded payloads
 * never hang the browser while preserving the canonical event intact.
 * @param {string} rootKey
 * @param {unknown} rootValue
 * @param {number} [maxNodes]
 */
export function buildBoundedJsonTree(rootKey, rootValue, maxNodes = MAX_JSON_TREE_NODES) {
  const budget = { remaining: maxNodes, count: 0, clipped: false };

  function walk(key, value, path) {
    if (budget.remaining <= 0) {
      budget.clipped = true;
      return null;
    }
    budget.remaining -= 1;
    budget.count += 1;

    if (value !== null && typeof value === "object") {
      const isArray = Array.isArray(value);
      const entries = isArray ? value.entries() : Object.entries(value);
      const children = [];
      let totalChildren = 0;
      for (const [childKey, childValue] of entries) {
        totalChildren += 1;
        if (budget.remaining <= 0) {
          budget.clipped = true;
          continue;
        }
        const child = walk(String(childKey), childValue, `${path}.${String(childKey)}`);
        if (child) children.push(child);
      }
      return {
        kind: isArray ? "array" : "object",
        key,
        path,
        totalChildren,
        children,
      };
    }

    return {
      kind: "primitive",
      key,
      path,
      valueType: value === null ? "null" : typeof value,
      displayValue: typeof value === "string" ? JSON.stringify(value) : String(value),
      rawValue: value,
    };
  }

  const root = walk(rootKey, rootValue, rootKey);
  return {
    root,
    nodeCount: budget.count,
    clipped: budget.clipped,
    maxNodes,
  };
}

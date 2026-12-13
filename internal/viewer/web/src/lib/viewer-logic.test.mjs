import assert from "node:assert/strict";
import test from "node:test";
import {
  buildBoundedJsonTree,
  buildFilterQuery,
  buildVerificationStatusText,
  classifyRow,
  computePageState,
  exactFilterError,
  formatBytes,
  formatDuration,
  formatHexDump,
  findPreviewBytes,
  previewSpan,
  readPreviewValues,
  resolvePageOffset,
} from "./viewer-logic.mjs";

test("highlight covers both hex digits on either side of a row boundary", () => {
  assert.deepEqual(previewSpan(8, 15, 3, true), [21, 23]);
  assert.deepEqual(previewSpan(16, 15, 3, true), [0, 5]);
  assert.deepEqual(previewSpan(16, 15, 3, false), [0, 2]);
  assert.deepEqual(previewSpan(0, 0, 1, true), [0, 2]);
});

test("preview search uses byte offsets across rows and keeps overlapping matches", () => {
  const bytes = new TextEncoder().encode(".".repeat(15) + "ababa" + "雪");
  assert.deepEqual(findPreviewBytes(bytes, "hex", "61 62 61").offsets, [15, 17]);
  assert.deepEqual(findPreviewBytes(bytes, "text", "aba").offsets, [15, 17]);
  assert.deepEqual(findPreviewBytes(bytes, "text", "雪"), { offsets: [20], length: 3 });
  assert.deepEqual(findPreviewBytes(bytes, "offset", "0x10").offsets, [16]);
  assert.deepEqual(findPreviewBytes(bytes, "offset", "0").offsets, [0]);
  assert.deepEqual(findPreviewBytes(bytes, "text", " ").offsets, []);
  assert.ok(findPreviewBytes(bytes, "offset", "23").error);
  assert.ok(findPreviewBytes(bytes, "offset", "1.2").error);
  assert.ok(findPreviewBytes(bytes, "hex", "fa b").error);
  assert.ok(findPreviewBytes(bytes, "hex", "gg").error);
  assert.equal(findPreviewBytes(new Uint8Array(65536), "hex", "0000").offsets.length, 65535);
});

test("preview integer and float reads stop at the last complete value", () => {
  const bytes = Uint8Array.of(9, 0, 0, 128, 63, 255);
  assert.equal(readPreviewValues(bytes.subarray(1), 0, true).float32, 1);
  assert.equal(readPreviewValues(bytes, 3, false).uint16, 32831);
  assert.equal(readPreviewValues(bytes, 3, true).uint16, 16256);
  assert.deepEqual(readPreviewValues(bytes, 5, true), { uint8: 255, int8: -1 });
  assert.deepEqual(readPreviewValues(bytes, 6, true), {});
});

test("formatHexDump handles missing, empty, truncated, and single-byte blobs", () => {
  const absent = formatHexDump(undefined, false, undefined);
  assert.equal(absent.hasBlob, false);
  assert.equal(absent.statusText, "No blob selected");
  assert.equal(absent.hexText, "This event has no content-addressed blob.");

  for (const encoded of [undefined, ""]) {
    const empty = formatHexDump(encoded, false, { size: 0, representation: "packet_payload" });
    assert.equal(empty.hasBlob, true);
    assert.equal(empty.isEmpty, true);
    assert.equal(empty.statusText, "0 bytes · packet_payload");
    assert.equal(empty.hexText, "Blob is empty.");
  }

  const truncated = formatHexDump("AAFB", true, { size: 10, representation: "packet_payload" });
  assert.equal(truncated.statusText, "3 of 10 bytes · packet_payload");
  assert.match(truncated.hexText, /00 01 41/);
  assert.match(truncated.hexText, /\|\.\.A\|/);

  const single = formatHexDump("QQ==", false, { size: 1, representation: "packet_payload" });
  assert.equal(single.statusText, "1 bytes · packet_payload");
  assert.match(single.hexText, /41.*\|A\|/);
});

test("classifyRow preserves pending-decode gold classification over error red", () => {
  assert.equal(classifyRow({ problem: true, packet: { decode_status: "not_yet_decoded" } }), "pending");
  assert.equal(classifyRow({ problem: true, packet: { decode_status: "decode_error" } }), "problem");
  assert.equal(classifyRow({ problem: true, packet: null }), "problem");
  assert.equal(classifyRow({ problem: false, packet: { decode_status: "decoded" } }), "normal");
});

test("marks and exclusions share event and traffic query encoding", () => {
  const exact = { exclude_connection: "test+1", exclude_ids: "0,10,0xf" };
  assert.equal(exactFilterError(exact), "");
  assert.equal(buildFilterQuery({ offset: 0, limit: 100, exact, sequences: "2,106" }),
    "offset=0&limit=100&sequences=2%2C106&exclude_connection=test%2B1&exclude_ids=0%2C10%2C0xf");
  for (const exclude_ids of ["0,", "3 4", "0x", "4294967296", "0,".repeat(512)+"1"]) {
    assert.ok(exactFilterError({ exclude_ids }));
  }
});

test("display filters preserve expressions and quoted values in queries", () => {
  const display_filter = 'failed || (received && name contains "A&B")';
  const exact = { display_filter, min_bytes: "0" };
  assert.ok(exactFilterError({ display_filter: "á".repeat(2049) }));
  assert.equal(exactFilterError(exact), "");
  const q = new URLSearchParams(buildFilterQuery({ exact }));
  assert.equal(q.get("display_filter"), display_filter);
  assert.equal(q.get("min_bytes"), "0");
});

test("exact filters keep zero, unsigned sequences and literal connection IDs", () => {
  const exact = { packet_id: "0x0", min_bytes: "0", to_sequence: "18446744073709551615", connection: "A&B", tail: "true" };
  assert.equal(exactFilterError(exact), "");
  assert.equal(buildFilterQuery({ offset: 0, limit: 1, exact }),
    "offset=0&limit=1&packet_id=0x0&min_bytes=0&to_sequence=18446744073709551615&connection=A%26B");
  for (const invalid of [
    { packet_id: "0x" }, { packet_id: "1e3" }, { packet_id: "4294967296" }, { hop: "0" },
    { from_sequence: "9007199254740993", to_sequence: "9007199254740992" },
    { min_bytes: "1", max_bytes: "0" }, { max_bytes: "9223372036854775808" },
    { min_bytes: "0x10" }, { to_sequence: "18446744073709551616" },
  ]) assert.ok(exactFilterError(invalid));
});

test("buildFilterQuery omits empty values and sets tail only when live and following", () => {
  assert.equal(
    buildFilterQuery({
      offset: 0,
      limit: 100,
      search: "  Text  ",
      direction: "server_to_client",
      problems: true,
      live: true,
      follow: true,
    }),
    "offset=0&limit=100&q=Text&direction=server_to_client&problems=true&tail=true",
  );
  assert.equal(
    buildFilterQuery({
      offset: 200,
      limit: 50,
      live: false,
      follow: true,
    }),
    "offset=200&limit=50",
  );
});

test("the closing poll requests the final filtered tail exactly once while following", () => {
  const params = { offset: 0, limit: 100, live: false, follow: true, exact: { max_bytes: "60" } };
  assert.equal(buildFilterQuery({ ...params, wasLive: true }), "offset=0&limit=100&max_bytes=60&tail=true");
  assert.equal(buildFilterQuery({ ...params, wasLive: true, follow: false }), "offset=0&limit=100&max_bytes=60");
  assert.equal(buildFilterQuery({ ...params, wasLive: false }), "offset=0&limit=100&max_bytes=60");
});

test("pagination helpers compute page metrics and clamp direct jumps", () => {
  const metrics = computePageState(100, 100, 250, 100);
  assert.deepEqual(metrics, {
    page: 2,
    pages: 3,
    start: 101,
    end: 200,
    canPrevious: true,
    canNext: true,
  });
  assert.deepEqual(resolvePageOffset("99", 100, 250), { page: 3, pages: 3, offset: 200 });
  assert.deepEqual(resolvePageOffset("0", 100, 250), { page: 1, pages: 3, offset: 0 });
  assert.equal(resolvePageOffset("abc", 100, 250), null);
  assert.equal(resolvePageOffset("1", 100, 0), null);
});

test("formatDuration and formatBytes format ranges cleanly", () => {
  assert.equal(formatDuration("250000000"), "250 ms");
  assert.equal(formatDuration("2500000000"), "2.50 s");
  assert.equal(formatDuration("95000000000"), "1m 35.0s");
  assert.equal(formatBytes(512), "512 B");
  assert.equal(formatBytes(1536), "1.50 KiB");
});

test("buildVerificationStatusText reports manifest and counter progress", () => {
  assert.equal(
    buildVerificationStatusText({ phase: "manifest", events: 0, blobs: 0 }, "Showing 1-1"),
    "Verifying capture - checking manifest",
  );
  assert.equal(
    buildVerificationStatusText({ phase: "events", events: 1200, blobs: 45 }, "Showing 1-1"),
    "Verifying capture - scanned 1,200 events and verified 45 blobs",
  );
  assert.equal(buildVerificationStatusText(null, "Showing 1-10 of 10 matching events"), "Showing 1-10 of 10 matching events");
});

test("buildBoundedJsonTree stops cleanly at maxNodes budget", () => {
  const bigArray = Array.from({ length: 50 }, (_, index) => index);
  const result = buildBoundedJsonTree("event", { items: bigArray }, 12);
  assert.equal(result.clipped, true);
  assert.equal(result.nodeCount, 12);
  assert.equal(result.root?.kind, "object");
});

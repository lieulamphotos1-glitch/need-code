import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { BTreePageVisualizer } from "../BTreePageVisualizer";
import { KVVarsInspector } from "../KVVarsInspector";
import { LiveTraceTab } from "../LiveTraceTab";
import { MVCCSnapshotVisualizer } from "../MVCCSnapshotVisualizer";

describe("DB & Live Trace Visualizers", () => {
  it("renders valid 4KB BNode byte-map and multi-level B+Tree explorer", () => {
    const html = renderToStaticMarkup(
      <BTreePageVisualizer
        state={{
          tree: {
            root: 1,
            pages: [
              {
                page_id: 1,
                type: "internal",
                nkeys: 2,
                keys: ["", "m"],
                children: [2, 3],
                used_bytes: 48,
                capacity: 4096,
              },
              {
                page_id: 2,
                type: "leaf",
                nkeys: 2,
                keys: ["a", "b"],
                used_bytes: 39,
                capacity: 4096,
              },
            ],
          },
          page: {
            page_id: 2,
            type: "leaf",
            type_code: 2,
            nkeys: 2,
            used_bytes: 39,
            page_size: 4096,
            regions: [
              { name: "Header", kind: "header", start: 0, end: 4, detail: "btype=2 (leaf), nkeys=2" },
              { name: "KV[0]", kind: "kv", start: 24, end: 30, detail: 'k="a", v="1"' },
            ],
            entries: [
              {
                index: 0,
                offset: 24,
                key_len: 1,
                val_len: 1,
                key_hex: "61",
                key_ascii: "a",
                val_hex: "31",
                val_ascii: "1",
              },
            ],
            raw_hex: "02000200",
          },
        }}
      />,
    );
    expect(html).toContain("Page #1 (Root)");
    expect(html).toContain("Bố cục trang 4KB BNode");
    expect(html).toContain("Header [0..4)");
    expect(html).toContain("61");
  });

  it("renders corrupt BNode warning banner prominently", () => {
    const html = renderToStaticMarkup(
      <BTreePageVisualizer
        state={{
          page: {
            page_id: 9,
            type: "invalid",
            type_code: 99,
            nkeys: 500,
            used_bytes: 32,
            page_size: 32,
            warnings: ["btype không hợp lệ: 99", "nkeys=500 vượt kích thước trang 32 byte."],
          },
        }}
      />,
    );
    expect(html).toContain("Cảnh báo cấu trúc trang BNode");
    expect(html).toContain("btype không hợp lệ: 99");
    expect(html).toContain("nkeys=500 vượt kích thước trang");
  });

  it("renders MVCCSnapshotVisualizer with OCC conflict and 16-byte FreeList deferral", () => {
    const html = renderToStaticMarkup(
      <MVCCSnapshotVisualizer
        state={{
          current_version: 5,
          transactions: [
            { id: "R1", start_ver: 1, status: "active", read_ranges: ["[a..z]"] },
            { id: "W2", start_ver: 2, status: "conflict", write_keys: ["k1"], conflict_with: "W1" },
          ],
          free_list: [
            { page_id: 14, version: 3, reclaimable: false },
            { page_id: 8, version: 1, reclaimable: true },
          ],
        }}
      />,
    );
    expect(html).toContain("KV.version = v5");
    expect(html).toContain("Xung đột OCC với W1");
    expect(html).toContain("page #14 @ v3");
    expect(html).toContain("đang giữ cho snapshot");
  });

  it("renders KVVarsInspector and LiveTraceTab with case filter", () => {
    const kvHtml = renderToStaticMarkup(
      <KVVarsInspector state={{ entries: [{ key: "root", value: "4", highlight: "accent" }] }} />,
    );
    expect(kvHtml).toContain("root = ");
    expect(kvHtml).toContain("4");

    const liveHtml = renderToStaticMarkup(
      <LiveTraceTab
        frames={[
          {
            seq: 0,
            case_id: "sample-1",
            engine: "kv_vars",
            label: "Sau khi tách lá",
            state: { entries: [{ key: "nkeys", value: "2" }] },
          },
          {
            seq: 1,
            case_id: "hidden-2",
            engine: "kv_vars",
            label: "Bước 2",
            state: { entries: [{ key: "nkeys", value: "3" }] },
          },
        ]}
      />,
    );
    expect(liveHtml).toContain("Sau khi tách lá");
    expect(liveHtml).toContain("Lọc theo test case");
  });
});

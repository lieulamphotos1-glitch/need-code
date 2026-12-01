import { useState } from "react";
import { AlertTriangle } from "lucide-react";
import type { BTreePageLayoutState, ByteRegion } from "./types";

interface Props {
  state: BTreePageLayoutState;
}

function regionColor(kind: string): { bg: string; border: string } {
  switch (kind) {
    case "header":
      return { bg: "var(--accent-soft)", border: "var(--accent)" };
    case "pointers":
      return { bg: "var(--status-warn-soft)", border: "var(--status-warn)" };
    case "offsets":
      return { bg: "var(--status-ok-soft)", border: "var(--status-ok)" };
    case "kv":
      return { bg: "var(--bg-elevated)", border: "var(--svg-stroke)" };
    default:
      return { bg: "transparent", border: "var(--border-hairline)" };
  }
}

export function BTreePageVisualizer({ state }: Props) {
  const [selectedRegion, setSelectedRegion] = useState<ByteRegion | null>(null);
  const [selectedPageId, setSelectedPageId] = useState<number | null>(null);

  const tree = state.tree;
  const page = state.page;
  const allWarnings = [...(tree?.warnings ?? []), ...(page?.warnings ?? [])];

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
      {allWarnings.length > 0 && (
        <div
          role="alert"
          style={{
            padding: "10px 12px",
            borderRadius: "6px",
            background: "var(--status-err-soft)",
            border: "1px solid var(--status-err)",
            color: "var(--status-err)",
            fontSize: "12px",
          }}
        >
          <div style={{ display: "flex", alignItems: "center", gap: "6px", fontWeight: 600, marginBottom: "4px" }}>
            <AlertTriangle size={14} />
            <span>Cảnh báo cấu trúc trang BNode / B+Tree</span>
          </div>
          <ul style={{ margin: 0, paddingLeft: "18px" }}>
            {allWarnings.map((w, i) => (
              <li key={i}>{w}</li>
            ))}
          </ul>
        </div>
      )}

      {/* Khối 1: Tổng quan cây B+Tree đa tầng */}
      {tree && (
        <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", fontSize: "12px" }}>
            <strong>Cây B+Tree đa tầng</strong>
            <span className="font-mono" style={{ color: "var(--text-muted)" }}>
              root = page #{tree.root} · {tree.pages.length} trang
            </span>
          </div>

          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(auto-fill, minmax(190px, 1fr))",
              gap: "8px",
            }}
          >
            {tree.pages.map((p) => {
              const isRoot = p.page_id === tree.root;
              const isSelected = selectedPageId === p.page_id;
              const fillPct = p.capacity > 0 ? Math.min(100, Math.round((p.used_bytes / p.capacity) * 100)) : 0;
              const hasWarn = (p.warnings?.length ?? 0) > 0;
              return (
                <button
                  key={p.page_id}
                  type="button"
                  onClick={() => setSelectedPageId(p.page_id)}
                  style={{
                    textAlign: "left",
                    padding: "9px 10px",
                    borderRadius: "7px",
                    border: hasWarn
                      ? "1px solid var(--status-err)"
                      : isSelected || isRoot
                        ? "1px solid var(--accent)"
                        : "1px solid var(--border-hairline)",
                    background: "var(--bg-elevated)",
                    color: "var(--text-primary)",
                  }}
                >
                  <div style={{ display: "flex", justifyContent: "space-between", fontSize: "11.5px", marginBottom: "4px" }}>
                    <span className="font-mono" style={{ fontWeight: 600 }}>
                      Page #{p.page_id} {isRoot ? "(Root)" : ""}
                    </span>
                    <span style={{ color: p.type === "leaf" ? "var(--status-ok)" : "var(--accent)" }}>
                      {p.type}
                    </span>
                  </div>
                  <div className="font-mono" style={{ fontSize: "11px", color: "var(--text-secondary)", marginBottom: "5px" }}>
                    nkeys={p.nkeys} · {p.used_bytes}/{p.capacity}B ({fillPct}%)
                  </div>
                  <div
                    style={{
                      height: "4px",
                      borderRadius: "2px",
                      background: "var(--border-hairline)",
                      marginBottom: "6px",
                      overflow: "hidden",
                    }}
                  >
                    <div
                      style={{
                        width: `${fillPct}%`,
                        height: "100%",
                        background: hasWarn ? "var(--status-err)" : "var(--accent)",
                      }}
                    />
                  </div>
                  {p.keys && p.keys.length > 0 && (
                    <div
                      className="font-mono"
                      style={{
                        fontSize: "10.5px",
                        color: "var(--text-muted)",
                        overflow: "hidden",
                        textOverflow: "ellipsis",
                        whiteSpace: "nowrap",
                      }}
                    >
                      [{p.keys.join(", ")}]
                    </div>
                  )}
                  {p.children && p.children.length > 0 && (
                    <div className="font-mono" style={{ fontSize: "10.5px", color: "var(--accent)", marginTop: "3px" }}>
                      con -&gt; {p.children.map((c) => `#${c}`).join(", ")}
                    </div>
                  )}
                </button>
              );
            })}
          </div>
        </div>
      )}

      {/* Khối 2: Sơ đồ byte trang 4KB BNode []byte & bảng KV Hex/ASCII */}
      {page && (
        <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", flexWrap: "wrap", gap: "6px", fontSize: "12px" }}>
            <strong>
              Bố cục trang 4KB BNode (Page #{page.page_id} · {page.type})
            </strong>
            <span className="font-mono" style={{ color: "var(--text-muted)" }}>
              btype={page.type_code} · nkeys={page.nkeys} · đã dùng {page.used_bytes}/{page.page_size} byte
            </span>
          </div>

          {page.regions && page.regions.length > 0 && (
            <div style={{ display: "flex", flexDirection: "column", gap: "6px" }}>
              <div style={{ display: "flex", flexWrap: "wrap", gap: "4px" }}>
                {page.regions.map((reg, idx) => {
                  const col = regionColor(reg.kind);
                  const active = selectedRegion === reg;
                  return (
                    <button
                      key={`${reg.name}-${idx}`}
                      type="button"
                      onClick={() => setSelectedRegion(reg)}
                      className="font-mono"
                      style={{
                        padding: "4px 8px",
                        borderRadius: "4px",
                        border: `1px solid ${active ? "var(--accent)" : col.border}`,
                        background: col.bg,
                        color: "var(--text-primary)",
                        fontSize: "11px",
                      }}
                    >
                      {reg.name} [{reg.start}..{reg.end})
                    </button>
                  );
                })}
              </div>

              {selectedRegion && (
                <div
                  className="font-mono"
                  style={{
                    padding: "7px 10px",
                    borderRadius: "5px",
                    background: "var(--bg-elevated)",
                    border: "1px solid var(--border-hairline)",
                    fontSize: "11.5px",
                    color: "var(--text-secondary)",
                  }}
                >
                  <strong>{selectedRegion.name}</strong> ({selectedRegion.start}..{selectedRegion.end},{" "}
                  {selectedRegion.end - selectedRegion.start} byte): {selectedRegion.detail}
                </div>
              )}
            </div>
          )}

          {page.entries && page.entries.length > 0 && (
            <div style={{ overflowX: "auto" }}>
              <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "11.5px" }}>
                <thead>
                  <tr style={{ textAlign: "left", color: "var(--text-muted)" }}>
                    <th style={{ padding: "4px 6px" }}>#</th>
                    <th style={{ padding: "4px 6px" }}>Offset</th>
                    <th style={{ padding: "4px 6px" }}>Key (ASCII / Hex)</th>
                    <th style={{ padding: "4px 6px" }}>Val (ASCII / Hex)</th>
                  </tr>
                </thead>
                <tbody className="font-mono">
                  {page.entries.map((e) => (
                    <tr key={e.index} style={{ borderTop: "1px solid var(--border-hairline)" }}>
                      <td style={{ padding: "5px 6px" }}>{e.index}</td>
                      <td style={{ padding: "5px 6px" }}>{e.offset}</td>
                      <td style={{ padding: "5px 6px" }}>
                        {e.key_ascii} <span style={{ color: "var(--text-muted)" }}>({e.key_hex})</span>
                      </td>
                      <td style={{ padding: "5px 6px" }}>
                        {e.val_ascii} <span style={{ color: "var(--text-muted)" }}>({e.val_hex})</span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {page.raw_hex && (
            <details style={{ fontSize: "11.5px", color: "var(--text-secondary)" }}>
              <summary style={{ cursor: "pointer" }}>Xem Raw Hex đầu trang ({page.raw_hex.length / 2} byte)</summary>
              <pre
                className="font-mono"
                style={{
                  marginTop: "6px",
                  padding: "8px",
                  borderRadius: "5px",
                  background: "var(--bg-elevated)",
                  overflowX: "auto",
                  whiteSpace: "pre-wrap",
                  wordBreak: "break-all",
                  fontSize: "11px",
                }}
              >
                {page.raw_hex.match(/.{1,2}/g)?.join(" ")}
              </pre>
            </details>
          )}
        </div>
      )}

      {state.note && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
          {state.note}
        </div>
      )}
    </div>
  );
}

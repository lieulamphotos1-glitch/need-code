import { resolveToneColor, resolveToneFill, type MVCCTimelineState } from "./types";

interface Props {
  state: MVCCTimelineState;
}

export function MVCCSnapshotVisualizer({ state }: Props) {
  const txs = state.transactions ?? [];
  const freeList = state.free_list ?? [];

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", fontSize: "12.5px" }}>
        <strong>MVCC Snapshot Isolation & OCC</strong>
        <span className="font-mono" style={{ color: "var(--accent)", fontWeight: 600 }}>
          KV.version = v{state.current_version}
        </span>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
        {txs.map((tx) => {
          const tone =
            tx.status === "committed"
              ? "ok"
              : tx.status === "conflict" || tx.status === "aborted"
                ? "err"
                : "accent";
          return (
            <div
              key={tx.id}
              style={{
                padding: "9px 11px",
                borderRadius: "7px",
                border: `1px solid ${resolveToneColor(tone)}`,
                background: resolveToneFill(tone),
                fontSize: "12px",
              }}
            >
              <div style={{ display: "flex", justifyContent: "space-between", gap: "8px", marginBottom: "4px" }}>
                <span className="font-mono" style={{ fontWeight: 700 }}>
                  {tx.id} (snapshot v{tx.start_ver}
                  {tx.commit_ver ? ` -> commit v${tx.commit_ver}` : ""})
                </span>
                <span style={{ fontWeight: 600, color: resolveToneColor(tone) }}>
                  {tx.status === "committed"
                    ? "Đã commit"
                    : tx.status === "conflict"
                      ? `Xung đột OCC${tx.conflict_with ? ` với ${tx.conflict_with}` : ""}`
                      : tx.status === "aborted"
                        ? "Đã hủy"
                        : "Đang mở"}
                </span>
              </div>
              {tx.read_ranges && tx.read_ranges.length > 0 && (
                <div className="font-mono" style={{ fontSize: "11px", color: "var(--text-secondary)" }}>
                  reads: {tx.read_ranges.join(", ")}
                </div>
              )}
              {tx.write_keys && tx.write_keys.length > 0 && (
                <div className="font-mono" style={{ fontSize: "11px", color: "var(--text-secondary)" }}>
                  writes: {tx.write_keys.join(", ")}
                </div>
              )}
            </div>
          );
        })}
      </div>

      {freeList.length > 0 && (
        <div>
          <div style={{ fontSize: "12px", fontWeight: 600, marginBottom: "6px", color: "var(--text-secondary)" }}>
            FreeList 16-byte (Ch12 — hoãn thu hồi cho tới khi vượt qua mọi snapshot đang mở)
          </div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: "6px" }}>
            {freeList.map((slot, idx) => (
              <span
                key={`${slot.page_id}-${idx}`}
                className="font-mono"
                style={{
                  padding: "3px 8px",
                  borderRadius: "5px",
                  fontSize: "11px",
                  border: `1px solid ${slot.reclaimable ? "var(--status-ok)" : "var(--status-warn)"}`,
                  background: slot.reclaimable ? "var(--status-ok-soft)" : "var(--status-warn-soft)",
                  color: "var(--text-primary)",
                }}
              >
                page #{slot.page_id} @ v{slot.version} ({slot.reclaimable ? "tái dùng được" : "đang giữ cho snapshot"})
              </span>
            ))}
          </div>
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

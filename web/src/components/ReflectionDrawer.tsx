import { useState, type FormEvent } from "react";
import { CheckCircle2, X } from "lucide-react";
import type { ActiveAttemptDTO, ProgressDTO } from "../api/types";

interface ReflectionDrawerProps {
  open: boolean;
  srsEnabled: boolean;
  attempt: ActiveAttemptDTO;
  progress: ProgressDTO;
  complexityOptions: string[];
  onClose: () => void;
  onSubmit: (payload: {
    autonomy?: string;
    complexity_time?: string;
    complexity_space?: string;
    note: string;
  }) => Promise<void>;
}

const AUTONOMY_OPTIONS = [
  { id: "solo", rank: 3, label: "Tự giải hoàn toàn (Solo)", desc: "Tăng nhịp ôn dài hơn (+0.1 ease)" },
  { id: "light_hint", rank: 2, label: "Gợi ý nhẹ (Tầng 1–2)", desc: "Ôn lại sau 1 -> 3 ngày" },
  { id: "heavy_hint", rank: 1, label: "Gợi ý sâu (Tầng 3–4)", desc: "Đánh dấu Cần ôn lại, rút ngắn chu kỳ" },
  { id: "peeked", rank: 0, label: "Đã xem lời giải", desc: "Đánh dấu Cần ôn lại ngay ngày mai" },
];

function rankOf(id: string): number {
  return AUTONOMY_OPTIONS.find((o) => o.id === id)?.rank ?? 3;
}

export function ReflectionDrawer({
  open,
  srsEnabled,
  attempt,
  progress,
  complexityOptions,
  onClose,
  onSubmit,
}: ReflectionDrawerProps) {
  const maxRank = rankOf(attempt.suggested_autonomy || "solo");
  const [autonomy, setAutonomy] = useState(attempt.suggested_autonomy || "solo");
  const [complexityTime, setComplexityTime] = useState(progress.complexity_time || "");
  const [complexitySpace, setComplexitySpace] = useState(progress.complexity_space || "");
  const [note, setNote] = useState(progress.reflection_note || "");
  const [saving, setSaving] = useState(false);

  if (!open) return null;

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await onSubmit({
        autonomy: srsEnabled ? autonomy : undefined,
        complexity_time: complexityTime,
        complexity_space: complexitySpace,
        note,
      });
      onClose();
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      role="region"
      aria-label={srsEnabled ? "Chốt tư duy 30 giây" : "Lưu ghi chú Checkpoint"}
      style={{
        borderTop: "1px solid var(--border-hairline)",
        background: "var(--bg-elevated)",
        padding: "14px 16px",
      }}
    >
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: "10px" }}>
        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <CheckCircle2 size={16} style={{ color: "var(--status-ok)" }} />
          <strong style={{ fontSize: "13.5px" }}>
            {srsEnabled ? "Chốt tư duy 30 giây & Lịch ôn SRS" : "Hoàn thành mốc — Ghi chú Checkpoint"}
          </strong>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="Đóng bảng chốt tư duy"
          style={{ border: "none", background: "transparent", color: "var(--text-muted)" }}
        >
          <X size={15} />
        </button>
      </div>

      <form onSubmit={handleSubmit} style={{ display: "flex", flexDirection: "column", gap: "10px" }}>
        {srsEnabled && (
          <div>
            <div style={{ fontSize: "12px", color: "var(--text-secondary)", marginBottom: "6px" }}>
              Mức tự chủ (chỉ có thể giữ nguyên hoặc hạ thấp hơn mức máy chủ ghi nhận:{" "}
              <strong>{attempt.suggested_autonomy}</strong>):
            </div>
            <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(170px, 1fr))", gap: "6px" }}>
              {AUTONOMY_OPTIONS.map((opt) => {
                const disabled = opt.rank > maxRank;
                const selected = autonomy === opt.id;
                return (
                  <button
                    key={opt.id}
                    type="button"
                    disabled={disabled}
                    onClick={() => setAutonomy(opt.id)}
                    style={{
                      textAlign: "left",
                      padding: "7px 9px",
                      borderRadius: "6px",
                      border: selected
                        ? "1px solid var(--accent)"
                        : "1px solid var(--border-hairline)",
                      background: selected ? "var(--accent-soft)" : "var(--bg-surface)",
                      color: "var(--text-primary)",
                    }}
                  >
                    <div style={{ fontSize: "12px", fontWeight: 600 }}>{opt.label}</div>
                    <div style={{ fontSize: "11px", color: "var(--text-muted)" }}>{opt.desc}</div>
                  </button>
                );
              })}
            </div>
          </div>
        )}

        {srsEnabled && complexityOptions.length > 0 && (
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "8px" }}>
            <label style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
              Độ phức tạp Thời gian
              <select
                value={complexityTime}
                onChange={(e) => setComplexityTime(e.target.value)}
                style={{
                  display: "block",
                  width: "100%",
                  marginTop: "4px",
                  padding: "6px 8px",
                  borderRadius: "6px",
                  border: "1px solid var(--border-hairline)",
                  background: "var(--bg-surface)",
                  color: "var(--text-primary)",
                }}
              >
                <option value="">Chọn Time Big-O</option>
                {complexityOptions.map((c) => (
                  <option key={c} value={c}>
                    {c}
                  </option>
                ))}
              </select>
            </label>
            <label style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
              Độ phức tạp Không gian
              <select
                value={complexitySpace}
                onChange={(e) => setComplexitySpace(e.target.value)}
                style={{
                  display: "block",
                  width: "100%",
                  marginTop: "4px",
                  padding: "6px 8px",
                  borderRadius: "6px",
                  border: "1px solid var(--border-hairline)",
                  background: "var(--bg-surface)",
                  color: "var(--text-primary)",
                }}
              >
                <option value="">Chọn Space Big-O</option>
                {complexityOptions.map((c) => (
                  <option key={c} value={c}>
                    {c}
                  </option>
                ))}
              </select>
            </label>
          </div>
        )}

        <textarea
          rows={2}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder={
            srsEnabled
              ? "Tóm tắt bất biến cốt lõi hoặc bẫy cần tránh trong 1–2 câu..."
              : "Ghi chú kiến trúc / quyết định thiết kế cho mốc này..."
          }
          style={{
            width: "100%",
            padding: "8px 10px",
            borderRadius: "6px",
            border: "1px solid var(--border-hairline)",
            background: "var(--bg-surface)",
            color: "var(--text-primary)",
            fontSize: "13px",
          }}
        />

        <div style={{ display: "flex", justifyContent: "flex-end", gap: "8px" }}>
          <button
            type="submit"
            disabled={saving}
            style={{
              padding: "6px 14px",
              borderRadius: "6px",
              border: "none",
              background: "var(--accent)",
              color: "var(--accent-text)",
              fontWeight: 600,
              fontSize: "12.5px",
            }}
          >
            {saving ? "Đang lưu..." : srsEnabled ? "Lưu chốt tư duy" : "Lưu Checkpoint"}
          </button>
        </div>
      </form>
    </div>
  );
}

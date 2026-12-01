import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Search, X } from "lucide-react";
import { api } from "../api/client";
import type { UnitSummaryDTO } from "../api/types";
import { StatusBadge } from "./TagBadges";

interface CommandPaletteProps {
  open: boolean;
  onClose: () => void;
}

export function CommandPalette({ open, onClose }: CommandPaletteProps) {
  const dialogRef = useRef<HTMLDialogElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const navigate = useNavigate();

  const [query, setQuery] = useState("");
  const [units, setUnits] = useState<UnitSummaryDTO[]>([]);
  const [activeIndex, setActiveIndex] = useState(0);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    if (open) {
      if (!dialog.open) {
        dialog.showModal();
      }
      setQuery("");
      setActiveIndex(0);
      setTimeout(() => inputRef.current?.focus(), 20);
      api
        .units({})
        .then((res) => setUnits(res.units))
        .catch(() => setUnits([]));
    } else if (dialog.open) {
      dialog.close();
    }
  }, [open]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return units.slice(0, 12);
    return units
      .filter(
        (u) =>
          u.title.toLowerCase().includes(q) ||
          u.slug.toLowerCase().includes(q) ||
          u.group_slug.toLowerCase().includes(q) ||
          u.signals.some((s) => s.toLowerCase().includes(q)),
      )
      .slice(0, 15);
  }, [units, query]);

  const selectUnit = (slug: string) => {
    onClose();
    navigate(`/units/${slug}`);
  };

  return (
    <dialog
      ref={dialogRef}
      className="nc-dialog"
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => {
        if (e.target === dialogRef.current) onClose();
      }}
      aria-label="Tìm nhanh bài học"
    >
      <div
        style={{
          display: "flex",
          alignItems: "center",
          gap: "10px",
          padding: "12px 14px",
          borderBottom: "1px solid var(--border-hairline)",
        }}
      >
        <Search size={16} style={{ color: "var(--text-muted)", flexShrink: 0 }} />
        <input
          ref={inputRef}
          type="text"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setActiveIndex(0);
          }}
          onKeyDown={(e) => {
            if (e.key === "ArrowDown") {
              e.preventDefault();
              setActiveIndex((i) => Math.min(filtered.length - 1, i + 1));
            } else if (e.key === "ArrowUp") {
              e.preventDefault();
              setActiveIndex((i) => Math.max(0, i - 1));
            } else if (e.key === "Enter" && filtered[activeIndex]) {
              e.preventDefault();
              selectUnit(filtered[activeIndex].slug);
            } else if (e.key === "Escape") {
              e.preventDefault();
              onClose();
            }
          }}
          placeholder="Tìm theo tên bài, slug, Pattern hoặc tín hiệu nhận diện..."
          style={{
            flex: 1,
            border: "none",
            outline: "none",
            background: "transparent",
            color: "var(--text-primary)",
            fontSize: "14px",
          }}
        />
        <button
          type="button"
          onClick={onClose}
          aria-label="Đóng tìm nhanh"
          style={{
            border: "none",
            background: "transparent",
            color: "var(--text-muted)",
            display: "flex",
            padding: "4px",
          }}
        >
          <X size={16} />
        </button>
      </div>

      <div style={{ maxHeight: "360px", overflowY: "auto", padding: "6px" }}>
        {filtered.length === 0 ? (
          <div style={{ padding: "24px", textAlign: "center", color: "var(--text-muted)" }}>
            Không tìm thấy bài phù hợp.
          </div>
        ) : (
          filtered.map((u, idx) => (
            <button
              key={u.slug}
              type="button"
              onClick={() => selectUnit(u.slug)}
              onMouseEnter={() => setActiveIndex(idx)}
              style={{
                width: "100%",
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: "12px",
                textAlign: "left",
                padding: "9px 10px",
                borderRadius: "6px",
                border: "none",
                background: idx === activeIndex ? "var(--bg-elevated)" : "transparent",
                color: "var(--text-primary)",
              }}
            >
              <div style={{ minWidth: 0 }}>
                <div style={{ fontWeight: 500, fontSize: "13.5px" }}>{u.title}</div>
                <div
                  style={{
                    fontSize: "12px",
                    color: "var(--text-muted)",
                    fontFamily: "var(--font-mono)",
                  }}
                >
                  {u.track_id} / {u.group_slug} / {u.slug}
                </div>
              </div>
              <StatusBadge status={u.status} />
            </button>
          ))
        )}
      </div>
    </dialog>
  );
}

import { useRef, useState } from "react";
import { Lock, Unlock } from "lucide-react";
import type { ActiveAttemptDTO } from "../api/types";
import { MarkdownView } from "./MarkdownView";

interface HintLadderProps {
  hintCount: number;
  hintsEnabled: boolean;
  attempt: ActiveAttemptDTO;
  interviewMode: boolean;
  onUnlockHint: (level: number) => Promise<void>;
  onExitInterviewAndUnlock?: (level: number) => Promise<void>;
}

const LEVEL_TITLES = [
  "Tầng 1 — Tín hiệu nhận diện",
  "Tầng 2 — Cách thô & Nút thắt",
  "Tầng 3 — Ý tưởng cốt lõi & Bất biến",
  "Tầng 4 — Khung thuật toán (Pseudocode)",
];

export function HintLadder({
  hintCount,
  hintsEnabled,
  attempt,
  interviewMode,
  onUnlockHint,
  onExitInterviewAndUnlock,
}: HintLadderProps) {
  const [loadingLevel, setLoadingLevel] = useState<number | null>(null);
  const [pendingLevel, setPendingLevel] = useState<number | null>(null);
  const dialogRef = useRef<HTMLDialogElement | null>(null);

  if (!hintsEnabled || hintCount === 0) {
    return (
      <div style={{ padding: "16px", color: "var(--text-secondary)", fontSize: "13px" }}>
        Nhóm bài này tập trung thực hành trực tiếp và không áp dụng thang gợi ý 4 tầng.
      </div>
    );
  }

  const unlockedByLevel = new Map(attempt.unlocked_hints.map((h) => [h.level, h]));

  const requestUnlock = async (level: number) => {
    if (interviewMode) {
      setPendingLevel(level);
      dialogRef.current?.showModal();
      return;
    }
    setLoadingLevel(level);
    try {
      await onUnlockHint(level);
    } finally {
      setLoadingLevel(null);
    }
  };

  const confirmExitInterview = async () => {
    const lv = pendingLevel;
    dialogRef.current?.close();
    setPendingLevel(null);
    if (lv === null) return;
    setLoadingLevel(lv);
    try {
      if (onExitInterviewAndUnlock) {
        await onExitInterviewAndUnlock(lv);
      } else {
        await onUnlockHint(lv);
      }
    } finally {
      setLoadingLevel(null);
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
      <p style={{ margin: 0, fontSize: "12.5px", color: "var(--text-secondary)" }}>
        Gợi ý mở tuần tự từng tầng từ tín hiệu nhận diện đến pseudocode. Tầng 1–2 tính là{" "}
        <strong>Gợi ý nhẹ</strong>, tầng 3–4 tính là <strong>Gợi ý sâu</strong> khi lên lịch ôn SRS.
      </p>

      {Array.from({ length: hintCount }, (_, idx) => {
        const level = idx + 1;
        const unlocked = unlockedByLevel.get(level);
        const canUnlock = level <= attempt.max_hint_level + 1;
        const title = unlocked?.title || LEVEL_TITLES[idx] || `Gợi ý tầng ${level}`;

        return (
          <div
            key={level}
            style={{
              border: "1px solid var(--border-hairline)",
              borderRadius: "8px",
              background: unlocked ? "var(--bg-surface)" : "var(--bg-elevated)",
              overflow: "hidden",
            }}
          >
            <div
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                padding: "10px 12px",
              }}
            >
              <div style={{ display: "flex", alignItems: "center", gap: "8px", fontWeight: 600, fontSize: "13px" }}>
                {unlocked ? (
                  <Unlock size={14} style={{ color: "var(--accent)" }} />
                ) : (
                  <Lock size={14} style={{ color: "var(--text-muted)" }} />
                )}
                <span>
                  Tầng {level}: {title}
                </span>
              </div>

              {!unlocked && (
                <button
                  type="button"
                  disabled={!canUnlock || loadingLevel === level}
                  onClick={() => requestUnlock(level)}
                  style={{
                    padding: "4px 10px",
                    borderRadius: "5px",
                    border: "1px solid var(--border-hairline)",
                    background: "var(--bg-surface)",
                    color: canUnlock ? "var(--text-primary)" : "var(--text-muted)",
                    fontSize: "12px",
                    fontWeight: 500,
                  }}
                >
                  {loadingLevel === level ? "Đang mở..." : "Mở gợi ý"}
                </button>
              )}
            </div>

            {unlocked && (
              <div style={{ padding: "0 12px 12px", borderTop: "1px solid var(--border-hairline)" }}>
                <MarkdownView content={unlocked.body_md} />
              </div>
            )}
          </div>
        );
      })}

      <dialog ref={dialogRef} className="nc-dialog">
        <div style={{ padding: "20px" }}>
          <h3 style={{ margin: "0 0 8px", fontSize: "15px", fontWeight: 600 }}>
            Mở gợi ý trong Interview Mode?
          </h3>
          <p style={{ margin: "0 0 16px", fontSize: "13px", color: "var(--text-secondary)" }}>
            Bạn đang bật <strong>Interview Mode</strong>. Nếu mở gợi ý tầng {pendingLevel}, phiên này sẽ chuyển
            về chế độ Practice và không được gắn nhãn Interview AC sạch.
          </p>
          <div style={{ display: "flex", justifyContent: "flex-end", gap: "8px" }}>
            <button
              type="button"
              onClick={() => {
                dialogRef.current?.close();
                setPendingLevel(null);
              }}
              style={{
                padding: "7px 12px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-elevated)",
                color: "var(--text-primary)",
                fontSize: "13px",
              }}
            >
              Giữ Interview Mode
            </button>
            <button
              type="button"
              onClick={confirmExitInterview}
              style={{
                padding: "7px 12px",
                borderRadius: "6px",
                border: "none",
                background: "var(--accent)",
                color: "var(--accent-text)",
                fontSize: "13px",
                fontWeight: 600,
              }}
            >
              Mở gợi ý
            </button>
          </div>
        </div>
      </dialog>
    </div>
  );
}

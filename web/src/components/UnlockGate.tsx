import { useState, type FormEvent } from "react";
import { Lock } from "lucide-react";

interface UnlockGateProps {
  onUnlock: (token: string) => Promise<void>;
  errorMessage?: string;
}

export function UnlockGate({ onUnlock, errorMessage }: UnlockGateProps) {
  const [token, setToken] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [localError, setLocalError] = useState("");

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const trimmed = token.trim();
    if (!trimmed) {
      setLocalError("Vui lòng nhập mã truy cập ACCESS_TOKEN.");
      return;
    }
    setLocalError("");
    setSubmitting(true);
    try {
      await onUnlock(trimmed);
    } catch (err) {
      setLocalError(
        err instanceof Error ? err.message : "Mã truy cập không đúng hoặc máy chủ từ chối.",
      );
    } finally {
      setSubmitting(false);
    }
  };

  const errText = localError || errorMessage;

  return (
    <main
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: "24px",
        background: "var(--bg-canvas)",
      }}
    >
      <section
        aria-label="Mở khóa phòng tập NeedCode"
        style={{
          width: "100%",
          maxWidth: "400px",
          background: "var(--bg-surface)",
          border: "1px solid var(--border-hairline)",
          borderRadius: "10px",
          padding: "28px",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "10px", marginBottom: "14px" }}>
          <div
            style={{
              width: "34px",
              height: "34px",
              borderRadius: "8px",
              background: "var(--bg-elevated)",
              border: "1px solid var(--border-hairline)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              color: "var(--accent)",
            }}
          >
            <Lock size={17} />
          </div>
          <div>
            <h1 style={{ margin: 0, fontSize: "16px", fontWeight: 600 }}>
              Mở khóa NeedCode
            </h1>
            <p style={{ margin: 0, fontSize: "12.5px", color: "var(--text-secondary)" }}>
              Phiên truy cập được bảo vệ bằng ACCESS_TOKEN
            </p>
          </div>
        </div>

        <p style={{ fontSize: "13px", color: "var(--text-secondary)", marginBottom: "18px" }}>
          Nhập mã truy cập đã cấu hình cho container/máy chủ. Trình duyệt chỉ cần xác thực một
          lần bằng cookie phiên an toàn.
        </p>

        <form onSubmit={handleSubmit}>
          <label
            htmlFor="nc-access-token"
            style={{
              display: "block",
              fontSize: "12px",
              fontWeight: 500,
              color: "var(--text-secondary)",
              marginBottom: "6px",
            }}
          >
            Mã truy cập (ACCESS_TOKEN)
          </label>
          <input
            id="nc-access-token"
            type="password"
            autoComplete="current-password"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="Nhập ACCESS_TOKEN..."
            style={{
              width: "100%",
              padding: "9px 11px",
              borderRadius: "6px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-elevated)",
              color: "var(--text-primary)",
              fontFamily: "var(--font-mono)",
              fontSize: "13px",
              marginBottom: "12px",
            }}
          />

          {errText && (
            <div
              role="alert"
              style={{
                padding: "8px 10px",
                borderRadius: "6px",
                background: "var(--status-err-soft)",
                color: "var(--status-err)",
                fontSize: "12.5px",
                marginBottom: "12px",
              }}
            >
              {errText}
            </div>
          )}

          <button
            type="submit"
            disabled={submitting}
            style={{
              width: "100%",
              padding: "9px 14px",
              borderRadius: "6px",
              border: "none",
              background: "var(--accent)",
              color: "var(--accent-text)",
              fontWeight: 600,
              fontSize: "13.5px",
            }}
          >
            {submitting ? "Đang xác thực..." : "Mở khóa phiên làm việc"}
          </button>
        </form>
      </section>
    </main>
  );
}

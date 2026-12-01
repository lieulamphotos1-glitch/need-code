import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight } from "lucide-react";
import { api } from "../api/client";
import type { PreferencesDTO, TodayResponse } from "../api/types";
import {
  DifficultyBadge,
  FrequencyBadge,
  InterviewACBadge,
  ListBadges,
  StatusBadge,
} from "../components/TagBadges";

interface TodayPageProps {
  prefs: PreferencesDTO;
  onUpdatePrefs: (patch: Partial<PreferencesDTO>) => Promise<void>;
}

export function TodayPage({ prefs, onUpdatePrefs }: TodayPageProps) {
  const [data, setData] = useState<TodayResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [expanded, setExpanded] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api.today();
      setData(res);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load, prefs.skip_toolkit]);

  if (loading || !data) {
    return (
      <main style={{ maxWidth: "960px", margin: "0 auto", padding: "32px 20px", width: "100%" }}>
        <p style={{ color: "var(--text-secondary)" }}>Đang tải kế hoạch luyện tập hôm nay...</p>
      </main>
    );
  }

  const cap = prefs.daily_review_cap > 0 ? prefs.daily_review_cap : 3;
  const visibleDue = expanded ? data.due_reviews : data.due_reviews.slice(0, cap);
  const hiddenCount = Math.max(0, data.due_reviews.length - visibleDue.length);
  const nextDSA = data.next_by_track["dsa"] ?? null;
  const nextDB = data.next_by_track["byo-db"] ?? null;

  return (
    <main
      style={{
        maxWidth: "960px",
        margin: "0 auto",
        padding: "28px 20px 48px",
        width: "100%",
        display: "flex",
        flexDirection: "column",
        gap: "24px",
      }}
    >
      {/* Dải tổng quan tinh gọn, không gây áp lực */}
      <section style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
        <div style={{ display: "flex", alignItems: "baseline", justifyContent: "space-between", flexWrap: "wrap", gap: "8px" }}>
          <h1 style={{ margin: 0, fontSize: "22px", fontWeight: 600, letterSpacing: "-0.02em" }}>
            Học hôm nay
          </h1>
          <span style={{ fontSize: "12.5px", color: "var(--text-secondary)" }}>
            Tập trung đúng thứ tự, không đếm ngược gây căng thẳng.
          </span>
        </div>

        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))",
            gap: "10px",
          }}
        >
          <div
            style={{
              padding: "14px 16px",
              borderRadius: "8px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-surface)",
            }}
          >
            <div style={{ fontSize: "12px", color: "var(--text-muted)" }}>DSA 14 Pattern</div>
            <div className="font-mono" style={{ fontSize: "20px", fontWeight: 600, marginTop: "2px" }}>
              {data.stats.solved_dsa}/{data.stats.total_dsa}
            </div>
          </div>

          <div
            style={{
              padding: "14px 16px",
              borderRadius: "8px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-surface)",
            }}
          >
            <div style={{ fontSize: "12px", color: "var(--text-muted)" }}>Interview AC</div>
            <div className="font-mono" style={{ fontSize: "20px", fontWeight: 600, marginTop: "2px", color: "var(--status-ok)" }}>
              {data.stats.interview_ac_dsa}
            </div>
          </div>

          <div
            style={{
              padding: "14px 16px",
              borderRadius: "8px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-surface)",
            }}
          >
            <div style={{ fontSize: "12px", color: "var(--text-muted)" }}>Build Your Own DB</div>
            <div className="font-mono" style={{ fontSize: "20px", fontWeight: 600, marginTop: "2px" }}>
              {data.stats.solved_byodb}/{data.stats.total_byodb}
            </div>
          </div>

          <div
            style={{
              padding: "14px 16px",
              borderRadius: "8px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-surface)",
            }}
          >
            <div style={{ fontSize: "12px", color: "var(--text-muted)" }}>Đến hạn ôn SRS</div>
            <div className="font-mono" style={{ fontSize: "20px", fontWeight: 600, marginTop: "2px", color: "var(--accent)" }}>
              {data.stats.due_today}
            </div>
          </div>
        </div>
      </section>

      {/* Hàng đợi ôn tập hôm nay (soft cap 3 bài + mở rộng trung tính) */}
      <section
        style={{
          border: "1px solid var(--border-hairline)",
          borderRadius: "10px",
          background: "var(--bg-surface)",
          overflow: "hidden",
        }}
      >
        <div
          style={{
            padding: "12px 16px",
            borderBottom: "1px solid var(--border-hairline)",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <h2 style={{ margin: 0, fontSize: "15px", fontWeight: 600 }}>
            Ôn tập ngắt quãng hôm nay (SRS)
          </h2>
          <span style={{ fontSize: "12px", color: "var(--text-muted)" }}>
            Ưu tiên bài Cần ôn lại trước
          </span>
        </div>

        {visibleDue.length === 0 ? (
          <div style={{ padding: "18px 16px", color: "var(--text-secondary)", fontSize: "13.5px" }}>
            Hôm nay chưa có bài DSA nào đến hạn ôn tập. Bạn có thể tập trung tiến tới bài mới bên dưới.
          </div>
        ) : (
          <div>
            {visibleDue.map((u, idx) => (
              <Link
                key={u.slug}
                to={`/units/${u.slug}`}
                style={{
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: "12px",
                  padding: "11px 16px",
                  borderTop: idx > 0 ? "1px solid var(--border-hairline)" : "none",
                }}
              >
                <div style={{ minWidth: 0 }}>
                  <div style={{ fontWeight: 500, fontSize: "14px" }}>{u.title}</div>
                  <div style={{ display: "flex", alignItems: "center", gap: "6px", marginTop: "4px", flexWrap: "wrap" }}>
                    <StatusBadge status={u.status} />
                    <FrequencyBadge frequency={u.frequency} />
                    <DifficultyBadge difficulty={u.difficulty} />
                    <InterviewACBadge active={u.interview_ac} />
                    {u.next_review_date && (
                      <span className="font-mono" style={{ fontSize: "11.5px", color: "var(--text-muted)" }}>
                        Lịch ôn: {u.next_review_date}
                      </span>
                    )}
                  </div>
                </div>
                <ArrowRight size={16} style={{ color: "var(--text-muted)", flexShrink: 0 }} />
              </Link>
            ))}

            {hiddenCount > 0 && (
              <div style={{ padding: "10px 16px", borderTop: "1px solid var(--border-hairline)" }}>
                <button
                  type="button"
                  onClick={() => setExpanded(true)}
                  style={{
                    border: "none",
                    background: "transparent",
                    color: "var(--text-secondary)",
                    fontSize: "12.5px",
                    padding: 0,
                  }}
                >
                  Còn thêm {hiddenCount} bài khác — bấm để xem toàn bộ
                </button>
              </div>
            )}
          </div>
        )}
      </section>

      {/* Bài tiếp theo của từng Track */}
      <section style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(300px, 1fr))", gap: "14px" }}>
        {/* Next DSA */}
        <div
          style={{
            border: "1px solid var(--border-hairline)",
            borderRadius: "10px",
            background: "var(--bg-surface)",
            padding: "18px",
            display: "flex",
            flexDirection: "column",
            justifyContent: "space-between",
            gap: "14px",
          }}
        >
          <div>
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: "8px" }}>
              <span style={{ fontSize: "12px", fontWeight: 600, color: "var(--accent)" }}>
                TIẾP THEO — DSA GOLANG
              </span>
              <button
                type="button"
                id="nc-skip-toolkit-toggle"
                onClick={async () => {
                  await onUpdatePrefs({ skip_toolkit: !prefs.skip_toolkit });
                }}
                style={{
                  border: "1px solid var(--border-hairline)",
                  background: "var(--bg-elevated)",
                  color: "var(--text-secondary)",
                  borderRadius: "5px",
                  padding: "3px 8px",
                  fontSize: "11.5px",
                }}
              >
                {prefs.skip_toolkit ? "Hiện lại Go Toolkit" : "Bỏ qua sang Chặng 1"}
              </button>
            </div>

            {nextDSA ? (
              <>
                <h3 style={{ margin: "0 0 8px", fontSize: "16px", fontWeight: 600 }}>
                  {nextDSA.title}
                </h3>
                <div style={{ display: "flex", gap: "6px", flexWrap: "wrap" }}>
                  <FrequencyBadge frequency={nextDSA.frequency} />
                  <DifficultyBadge difficulty={nextDSA.difficulty} />
                  <ListBadges lists={nextDSA.lists} />
                </div>
              </>
            ) : (
              <p style={{ margin: 0, color: "var(--text-secondary)" }}>
                Bạn đã hoàn thành toàn bộ các bài cốt lõi trong lộ trình DSA Golang.
              </p>
            )}
          </div>

          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
            <Link to="/roadmap?track=dsa" style={{ fontSize: "12.5px", color: "var(--text-secondary)" }}>
              Xem cây lộ trình 14 Pattern
            </Link>
            {nextDSA && (
              <Link
                to={`/units/${nextDSA.slug}`}
                style={{
                  display: "inline-flex",
                  alignItems: "center",
                  gap: "6px",
                  padding: "7px 14px",
                  borderRadius: "6px",
                  background: "var(--accent)",
                  color: "var(--accent-text)",
                  fontSize: "13px",
                  fontWeight: 600,
                }}
              >
                <span>Bắt đầu bài này</span>
                <ArrowRight size={14} />
              </Link>
            )}
          </div>
        </div>

        {/* Next BYO-DB */}
        <div
          style={{
            border: "1px solid var(--border-hairline)",
            borderRadius: "10px",
            background: "var(--bg-surface)",
            padding: "18px",
            display: "flex",
            flexDirection: "column",
            justifyContent: "space-between",
            gap: "14px",
          }}
        >
          <div>
            <div style={{ fontSize: "12px", fontWeight: 600, color: "var(--accent)", marginBottom: "8px" }}>
              TIẾP THEO — BUILD YOUR OWN DB
            </div>
            {nextDB ? (
              <>
                <h3 style={{ margin: "0 0 8px", fontSize: "16px", fontWeight: 600 }}>
                  {nextDB.title}
                </h3>
                <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-muted)" }}>
                  {nextDB.group_slug} / {nextDB.slug}
                </div>
              </>
            ) : (
              <p style={{ margin: 0, color: "var(--text-secondary)" }}>
                Bạn đã hoàn thành toàn bộ các mốc cốt lõi của Build Your Own Database.
              </p>
            )}
          </div>

          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
            <Link to="/roadmap?track=byo-db" style={{ fontSize: "12.5px", color: "var(--text-secondary)" }}>
              Xem 8 Giai đoạn (15 mốc)
            </Link>
            {nextDB && (
              <Link
                to={`/units/${nextDB.slug}`}
                style={{
                  display: "inline-flex",
                  alignItems: "center",
                  gap: "6px",
                  padding: "7px 14px",
                  borderRadius: "6px",
                  background: "var(--bg-elevated)",
                  border: "1px solid var(--border-hairline)",
                  color: "var(--text-primary)",
                  fontSize: "13px",
                  fontWeight: 600,
                }}
              >
                <span>Mở mốc hệ thống</span>
                <ArrowRight size={14} />
              </Link>
            )}
          </div>
        </div>
      </section>
    </main>
  );
}

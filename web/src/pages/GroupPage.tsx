import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ArrowLeft, ArrowRight } from "lucide-react";
import { api } from "../api/client";
import type { GroupDetailResponse } from "../api/types";
import { MarkdownView } from "../components/MarkdownView";
import {
  DifficultyBadge,
  FrequencyBadge,
  InterviewACBadge,
  ListBadges,
  StatusBadge,
} from "../components/TagBadges";
import { VisualizerRegistry } from "../visualizers/VisualizerRegistry";

interface GroupPageProps {
  onTrackLoaded?: (trackId: string) => void;
}

export function GroupPage({ onTrackLoaded }: GroupPageProps) {
  const { slug = "" } = useParams();
  const [data, setData] = useState<GroupDetailResponse | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let alive = true;
    setError("");
    api
      .groupDetail(slug)
      .then((res) => {
        if (!alive) return;
        setData(res);
        onTrackLoaded?.(res.group.track_id);
      })
      .catch((err) => {
        if (!alive) return;
        setError(err instanceof Error ? err.message : "Không tải được trang nhóm bài.");
      });
    return () => {
      alive = false;
    };
  }, [slug, onTrackLoaded]);

  if (error) {
    return (
      <main style={{ maxWidth: "960px", margin: "0 auto", padding: "32px 20px", width: "100%" }}>
        <p style={{ color: "var(--status-err)" }}>{error}</p>
      </main>
    );
  }
  if (!data) {
    return (
      <main style={{ maxWidth: "960px", margin: "0 auto", padding: "32px 20px", width: "100%" }}>
        <p style={{ color: "var(--text-secondary)" }}>Đang tải mô hình tư duy...</p>
      </main>
    );
  }

  const { group, units } = data;

  return (
    <main
      style={{
        maxWidth: "960px",
        margin: "0 auto",
        padding: "24px 20px 56px",
        width: "100%",
        display: "flex",
        flexDirection: "column",
        gap: "20px",
      }}
    >
      <div>
        <Link
          to={`/roadmap?track=${group.track_id}`}
          style={{
            display: "inline-flex",
            alignItems: "center",
            gap: "6px",
            fontSize: "12.5px",
            color: "var(--text-secondary)",
            marginBottom: "8px",
          }}
        >
          <ArrowLeft size={14} />
          <span>Quay lại Lộ trình</span>
        </Link>
        <h1 style={{ margin: "0 0 6px", fontSize: "22px", fontWeight: 600, letterSpacing: "-0.02em" }}>
          {group.title}
        </h1>
        <p style={{ margin: 0, color: "var(--text-secondary)", fontSize: "14px" }}>{group.summary}</p>
      </div>

      {/* Bất biến cốt lõi (Core Invariant) */}
      {group.invariant && (
        <section
          style={{
            padding: "14px 16px",
            borderRadius: "8px",
            borderLeft: "3px solid var(--accent)",
            background: "var(--bg-surface)",
            borderTop: "1px solid var(--border-hairline)",
            borderRight: "1px solid var(--border-hairline)",
            borderBottom: "1px solid var(--border-hairline)",
          }}
        >
          <div style={{ fontSize: "11.5px", fontWeight: 600, color: "var(--accent)", marginBottom: "4px" }}>
            BẤT BIẾN CỐT LÕI (CORE INVARIANT)
          </div>
          <div style={{ fontSize: "14.5px", fontWeight: 500 }}>{group.invariant}</div>
        </section>
      )}

      {/* Khi nào nghĩ tới Pattern này + Tín hiệu nhận diện */}
      {(group.when_to_use.length > 0 || group.signals.length > 0) && (
        <section
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fit, minmax(280px, 1fr))",
            gap: "12px",
          }}
        >
          {group.when_to_use.length > 0 && (
            <div
              style={{
                padding: "14px 16px",
                borderRadius: "8px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
              }}
            >
              <h2 style={{ margin: "0 0 8px", fontSize: "14px", fontWeight: 600 }}>
                Khi nào nghĩ tới Pattern này?
              </h2>
              <ul style={{ margin: 0, paddingLeft: "18px", color: "var(--text-secondary)", fontSize: "13px" }}>
                {group.when_to_use.map((item, i) => (
                  <li key={i} style={{ marginBottom: "4px" }}>
                    {item}
                  </li>
                ))}
              </ul>
            </div>
          )}

          {group.signals.length > 0 && (
            <div
              style={{
                padding: "14px 16px",
                borderRadius: "8px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
              }}
            >
              <h2 style={{ margin: "0 0 8px", fontSize: "14px", fontWeight: 600 }}>
                Tín hiệu nhận diện trong đề bài
              </h2>
              <div style={{ display: "flex", flexWrap: "wrap", gap: "6px" }}>
                {group.signals.map((sig, i) => (
                  <span
                    key={i}
                    style={{
                      padding: "3px 9px",
                      borderRadius: "5px",
                      background: "var(--bg-elevated)",
                      border: "1px solid var(--border-hairline)",
                      fontSize: "12.5px",
                      color: "var(--text-primary)",
                    }}
                  >
                    {sig}
                  </span>
                ))}
              </div>
            </div>
          )}
        </section>
      )}

      {/* Bộ trực quan hóa tương tác từng bước */}
      {group.visualizer && (
        <section>
          <h2 style={{ margin: "0 0 10px", fontSize: "15px", fontWeight: 600 }}>
            Trực quan hóa từng bước
          </h2>
          <VisualizerRegistry spec={group.visualizer} />
        </section>
      )}

      {/* Mô hình tư duy chi tiết */}
      {group.mental_model_md && (
        <section
          style={{
            padding: "16px 18px",
            borderRadius: "8px",
            border: "1px solid var(--border-hairline)",
            background: "var(--bg-surface)",
          }}
        >
          <MarkdownView content={group.mental_model_md} />
        </section>
      )}

      {/* Khung mẫu Go + 3 bẫy hay gặp */}
      {(group.go_template || group.pitfalls.length > 0) && (
        <section
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fit, minmax(280px, 1fr))",
            gap: "12px",
          }}
        >
          {group.go_template && (
            <div
              style={{
                padding: "14px 16px",
                borderRadius: "8px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
              }}
            >
              <h2 style={{ margin: "0 0 8px", fontSize: "14px", fontWeight: 600 }}>
                Khung mẫu Go chuẩn
              </h2>
              <pre
                className="font-mono"
                style={{
                  margin: 0,
                  padding: "10px 12px",
                  borderRadius: "6px",
                  background: "var(--bg-elevated)",
                  fontSize: "12px",
                  overflowX: "auto",
                }}
              >
                {group.go_template}
              </pre>
            </div>
          )}

          {group.pitfalls.length > 0 && (
            <div
              style={{
                padding: "14px 16px",
                borderRadius: "8px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
              }}
            >
              <h2 style={{ margin: "0 0 8px", fontSize: "14px", fontWeight: 600 }}>
                Bẫy hay gặp nhất trong Go
              </h2>
              <ul style={{ margin: 0, paddingLeft: "18px", color: "var(--text-secondary)", fontSize: "13px" }}>
                {group.pitfalls.map((p, i) => (
                  <li key={i} style={{ marginBottom: "5px" }}>
                    {p}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </section>
      )}

      {/* Danh sách bài học trong nhóm */}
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
            fontWeight: 600,
            fontSize: "14.5px",
          }}
        >
          Danh sách bài thực hành ({units.length})
        </div>

        {units.map((u, idx) => (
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
              <div style={{ fontWeight: 500, fontSize: "14px" }}>
                {idx + 1}. {u.title}
              </div>
              <div style={{ display: "flex", gap: "6px", marginTop: "4px", flexWrap: "wrap" }}>
                <FrequencyBadge frequency={u.frequency} />
                <DifficultyBadge difficulty={u.difficulty} />
                <ListBadges lists={u.lists} />
              </div>
            </div>
            <div style={{ display: "flex", alignItems: "center", gap: "8px", flexShrink: 0 }}>
              <StatusBadge status={u.status} />
              <InterviewACBadge active={u.interview_ac} />
              <ArrowRight size={15} style={{ color: "var(--text-muted)" }} />
            </div>
          </Link>
        ))}
      </section>
    </main>
  );
}

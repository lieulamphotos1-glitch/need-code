import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { api } from "../api/client";
import type { RoadmapResponse, UnitSummaryDTO } from "../api/types";
import { ByoDBRoadmapView } from "../components/ByoDBRoadmapView";
import { RoadmapTreeSVG } from "../components/RoadmapTreeSVG";
import {
  DifficultyBadge,
  FrequencyBadge,
  InterviewACBadge,
  ListBadges,
  StatusBadge,
} from "../components/TagBadges";

interface RoadmapPageProps {
  onTrackLoaded?: (trackId: string) => void;
}

export function RoadmapPage({ onTrackLoaded }: RoadmapPageProps) {
  const [searchParams] = useSearchParams();
  const track = searchParams.get("track") === "byo-db" ? "byo-db" : "dsa";

  const [roadmap, setRoadmap] = useState<RoadmapResponse | null>(null);
  const [units, setUnits] = useState<UnitSummaryDTO[]>([]);
  const [viewMode, setViewMode] = useState<"tree" | "table">("tree");
  const [freqFilter, setFreqFilter] = useState("");
  const [listFilter, setListFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [query, setQuery] = useState("");

  useEffect(() => {
    onTrackLoaded?.(track);
    let alive = true;
    Promise.all([api.roadmap(track), api.units({ track })])
      .then(([rm, uRes]) => {
        if (!alive) return;
        setRoadmap(rm);
        setUnits(uRes.units);
      })
      .catch(() => {
        if (!alive) return;
        setRoadmap(null);
        setUnits([]);
      });
    return () => {
      alive = false;
    };
  }, [track, onTrackLoaded]);

  const filteredUnits = units.filter((u) => {
    if (freqFilter && u.frequency !== freqFilter) return false;
    if (listFilter && !u.lists.includes(listFilter)) return false;
    if (statusFilter && u.status !== statusFilter) return false;
    if (query.trim()) {
      const q = query.trim().toLowerCase();
      if (
        !u.title.toLowerCase().includes(q) &&
        !u.slug.toLowerCase().includes(q) &&
        !u.group_slug.toLowerCase().includes(q)
      ) {
        return false;
      }
    }
    return true;
  });

  if (!roadmap) {
    return (
      <main style={{ maxWidth: "1080px", margin: "0 auto", padding: "32px 20px", width: "100%" }}>
        <p style={{ color: "var(--text-secondary)" }}>Đang tải lộ trình...</p>
      </main>
    );
  }

  return (
    <main
      style={{
        maxWidth: "1080px",
        margin: "0 auto",
        padding: "24px 20px 48px",
        width: "100%",
        display: "flex",
        flexDirection: "column",
        gap: "18px",
      }}
    >
      <div style={{ display: "flex", alignItems: "flex-end", justifyContent: "space-between", flexWrap: "wrap", gap: "12px" }}>
        <div>
          <h1 style={{ margin: "0 0 4px", fontSize: "21px", fontWeight: 600, letterSpacing: "-0.02em" }}>
            {roadmap.track.title}
          </h1>
          <p style={{ margin: 0, fontSize: "13px", color: "var(--text-secondary)", maxWidth: "680px" }}>
            {roadmap.track.description}
          </p>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "12px" }}>
          <span className="font-mono" style={{ fontSize: "13px", color: "var(--text-secondary)" }}>
            Hoàn thành: <strong>{roadmap.track.solved_count}</strong>/{roadmap.track.unit_count}
          </span>

          {track === "dsa" && (
            <div
              style={{
                display: "inline-flex",
                padding: "2px",
                borderRadius: "6px",
                background: "var(--bg-elevated)",
                border: "1px solid var(--border-hairline)",
              }}
            >
              {(
                [
                  { id: "tree", label: "Cây lộ trình" },
                  { id: "table", label: "Bảng & Ôn gấp" },
                ] as const
              ).map((m) => (
                <button
                  key={m.id}
                  type="button"
                  onClick={() => setViewMode(m.id)}
                  style={{
                    padding: "4px 10px",
                    borderRadius: "4px",
                    border: "none",
                    background: viewMode === m.id ? "var(--bg-surface)" : "transparent",
                    color: viewMode === m.id ? "var(--text-primary)" : "var(--text-secondary)",
                    fontSize: "12.5px",
                    fontWeight: viewMode === m.id ? 600 : 500,
                  }}
                >
                  {m.label}
                </button>
              ))}
            </div>
          )}
        </div>
      </div>

      {track === "byo-db" ? (
        <ByoDBRoadmapView groups={roadmap.groups} units={units} />
      ) : viewMode === "tree" ? (
        <RoadmapTreeSVG groups={roadmap.groups} />
      ) : (
        <section style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
          <div style={{ display: "flex", gap: "8px", flexWrap: "wrap", alignItems: "center" }}>
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Lọc theo tên bài hoặc Pattern..."
              style={{
                padding: "6px 10px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
                color: "var(--text-primary)",
                fontSize: "13px",
                minWidth: "220px",
              }}
            />

            <select
              value={freqFilter}
              onChange={(e) => setFreqFilter(e.target.value)}
              style={{
                padding: "6px 8px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
                color: "var(--text-primary)",
                fontSize: "12.5px",
              }}
            >
              <option value="">Mọi tần suất</option>
              <option value="must-know">Cốt lõi (must-know)</option>
              <option value="high">Tần suất cao (high)</option>
              <option value="medium">Trung bình (medium)</option>
            </select>

            <select
              value={listFilter}
              onChange={(e) => setListFilter(e.target.value)}
              style={{
                padding: "6px 8px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
                color: "var(--text-primary)",
                fontSize: "12.5px",
              }}
            >
              <option value="">Mọi danh sách</option>
              <option value="foundation">Foundation</option>
              <option value="blind-75">Blind 75</option>
              <option value="grind-75">Grind 75</option>
              <option value="neetcode-150">NeetCode 150</option>
            </select>

            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              style={{
                padding: "6px 8px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-surface)",
                color: "var(--text-primary)",
                fontSize: "12.5px",
              }}
            >
              <option value="">Mọi trạng thái</option>
              <option value="unstarted">Chưa làm</option>
              <option value="attempted">Đang làm</option>
              <option value="needs_review">Cần ôn lại</option>
              <option value="solved">Đã xong</option>
            </select>

            <span style={{ fontSize: "12px", color: "var(--text-muted)", marginLeft: "auto" }}>
              {filteredUnits.length} bài
            </span>
          </div>

          <div
            style={{
              border: "1px solid var(--border-hairline)",
              borderRadius: "10px",
              background: "var(--bg-surface)",
              overflowX: "auto",
            }}
          >
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "13px" }}>
              <thead>
                <tr style={{ textAlign: "left", background: "var(--bg-elevated)", color: "var(--text-muted)" }}>
                  <th style={{ padding: "10px 12px" }}>Bài tập</th>
                  <th style={{ padding: "10px 12px" }}>Pattern</th>
                  <th style={{ padding: "10px 12px" }}>Tần suất / Độ khó</th>
                  <th style={{ padding: "10px 12px" }}>Danh sách</th>
                  <th style={{ padding: "10px 12px" }}>Trạng thái</th>
                </tr>
              </thead>
              <tbody>
                {filteredUnits.map((u) => (
                  <tr key={u.slug} style={{ borderTop: "1px solid var(--border-hairline)" }}>
                    <td style={{ padding: "10px 12px", fontWeight: 500 }}>
                      <Link to={`/units/${u.slug}`} style={{ color: "var(--text-primary)" }}>
                        {u.title}
                      </Link>
                    </td>
                    <td style={{ padding: "10px 12px", color: "var(--text-secondary)" }}>
                      <Link to={`/groups/${u.group_slug}`}>{u.group_slug}</Link>
                    </td>
                    <td style={{ padding: "10px 12px" }}>
                      <div style={{ display: "flex", gap: "5px", flexWrap: "wrap" }}>
                        <FrequencyBadge frequency={u.frequency} />
                        <DifficultyBadge difficulty={u.difficulty} />
                      </div>
                    </td>
                    <td style={{ padding: "10px 12px" }}>
                      <div style={{ display: "flex", gap: "5px", flexWrap: "wrap" }}>
                        <ListBadges lists={u.lists} />
                      </div>
                    </td>
                    <td style={{ padding: "10px 12px" }}>
                      <div style={{ display: "flex", gap: "5px", alignItems: "center" }}>
                        <StatusBadge status={u.status} />
                        <InterviewACBadge active={u.interview_ac} />
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </main>
  );
}

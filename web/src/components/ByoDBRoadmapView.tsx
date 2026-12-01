import { Link } from "react-router-dom";
import type { RoadmapGroupDTO, UnitSummaryDTO } from "../api/types";
import { PriorityBadge, StatusBadge } from "./TagBadges";

interface ByoDBRoadmapViewProps {
  groups: RoadmapGroupDTO[];
  units: UnitSummaryDTO[];
}

export function ByoDBRoadmapView({ groups, units }: ByoDBRoadmapViewProps) {
  const unitsByGroup = new Map<string, UnitSummaryDTO[]>();
  for (const u of units) {
    const arr = unitsByGroup.get(u.group_slug) ?? [];
    arr.push(u);
    unitsByGroup.set(u.group_slug, arr);
  }

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "14px" }}>
      {groups.map((g) => {
        const gUnits = unitsByGroup.get(g.slug) ?? [];
        return (
          <section
            key={g.slug}
            style={{
              border: g.recommended_next
                ? "1px solid var(--accent)"
                : "1px solid var(--border-hairline)",
              borderRadius: "10px",
              background: "var(--bg-surface)",
              overflow: "hidden",
            }}
          >
            <div
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: "12px",
                padding: "12px 16px",
                borderBottom: "1px solid var(--border-hairline)",
                background: "var(--bg-elevated)",
              }}
            >
              <div style={{ display: "flex", alignItems: "center", gap: "10px", flexWrap: "wrap" }}>
                <Link
                  to={`/groups/${g.slug}`}
                  style={{ fontWeight: 600, fontSize: "14.5px", color: "var(--text-primary)" }}
                >
                  {g.title}
                </Link>
                <PriorityBadge priority={g.priority} />
                {g.recommended_next && (
                  <span style={{ fontSize: "11.5px", color: "var(--accent)", fontWeight: 600 }}>
                    Đang học
                  </span>
                )}
              </div>
              <div style={{ display: "flex", alignItems: "center", gap: "12px" }}>
                <Link
                  to={`/groups/${g.slug}`}
                  style={{ fontSize: "12px", color: "var(--accent)" }}
                >
                  Hướng dẫn Giai đoạn
                </Link>
                <span className="font-mono" style={{ fontSize: "12.5px", color: "var(--text-secondary)" }}>
                  {g.solved_units}/{g.total_units}
                </span>
              </div>
            </div>

            <div>
              {gUnits.length === 0 ? (
                <div style={{ padding: "12px 16px", fontSize: "12.5px", color: "var(--text-muted)" }}>
                  Chưa có mốc thực hành trong giai đoạn này.
                </div>
              ) : (
                gUnits.map((u, idx) => (
                  <Link
                    key={u.slug}
                    to={`/units/${u.slug}`}
                    style={{
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                      gap: "12px",
                      padding: "10px 16px",
                      borderTop: idx > 0 ? "1px solid var(--border-hairline)" : "none",
                    }}
                  >
                    <div style={{ display: "flex", alignItems: "center", gap: "10px", minWidth: 0 }}>
                      <span
                        className="font-mono"
                        style={{ fontSize: "12px", color: "var(--text-muted)", width: "42px" }}
                      >
                        {String(u.order).padStart(2, "0")}
                      </span>
                      <span style={{ fontWeight: 500, fontSize: "13.5px" }}>{u.title}</span>
                    </div>
                    <div style={{ display: "flex", alignItems: "center", gap: "8px", flexShrink: 0 }}>
                      <PriorityBadge priority={u.priority} />
                      <StatusBadge status={u.status} />
                    </div>
                  </Link>
                ))
              )}
            </div>
          </section>
        );
      })}
    </div>
  );
}

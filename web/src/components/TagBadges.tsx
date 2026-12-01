interface BadgeProps {
  children: string;
  tone?: "neutral" | "accent" | "ok" | "warn" | "err";
}

function Badge({ children, tone = "neutral" }: BadgeProps) {
  const styles: Record<string, { bg: string; color: string; border: string }> = {
    neutral: {
      bg: "var(--bg-elevated)",
      color: "var(--text-secondary)",
      border: "var(--border-hairline)",
    },
    accent: {
      bg: "var(--accent-soft)",
      color: "var(--accent)",
      border: "var(--border-hairline)",
    },
    ok: {
      bg: "var(--status-ok-soft)",
      color: "var(--status-ok)",
      border: "var(--border-hairline)",
    },
    warn: {
      bg: "var(--status-warn-soft)",
      color: "var(--status-warn)",
      border: "var(--border-hairline)",
    },
    err: {
      bg: "var(--status-err-soft)",
      color: "var(--status-err)",
      border: "var(--border-hairline)",
    },
  };
  const s = styles[tone] ?? styles.neutral;
  return (
    <span
      style={{
        display: "inline-flex",
        alignItems: "center",
        padding: "1px 7px",
        borderRadius: "4px",
        fontSize: "11px",
        fontWeight: 500,
        lineHeight: "18px",
        background: s.bg,
        color: s.color,
        border: `1px solid ${s.border}`,
        whiteSpace: "nowrap",
      }}
    >
      {children}
    </span>
  );
}

export function StatusBadge({ status }: { status: string }) {
  switch (status) {
    case "solved":
      return <Badge tone="ok">Đã xong</Badge>;
    case "needs_review":
      return <Badge tone="warn">Cần ôn lại</Badge>;
    case "attempted":
      return <Badge tone="accent">Đang làm</Badge>;
    default:
      return <Badge tone="neutral">Chưa làm</Badge>;
  }
}

export function FrequencyBadge({ frequency }: { frequency?: string }) {
  if (!frequency) return null;
  switch (frequency) {
    case "must-know":
      return <Badge tone="accent">Cốt lõi</Badge>;
    case "high":
      return <Badge tone="neutral">Tần suất cao</Badge>;
    case "medium":
      return <Badge tone="neutral">Trung bình</Badge>;
    default:
      return <Badge tone="neutral">{frequency}</Badge>;
  }
}

export function DifficultyBadge({ difficulty }: { difficulty?: string }) {
  if (!difficulty) return null;
  switch (difficulty) {
    case "easy":
      return <Badge tone="ok">Dễ</Badge>;
    case "medium":
      return <Badge tone="warn">Trung bình</Badge>;
    case "hard":
      return <Badge tone="err">Khó</Badge>;
    default:
      return <Badge tone="neutral">{difficulty}</Badge>;
  }
}

export function PriorityBadge({ priority }: { priority?: string }) {
  if (priority === "optional") {
    return <Badge tone="neutral">Có thể cắt nếu trễ</Badge>;
  }
  return <Badge tone="accent">Cốt lõi</Badge>;
}

export function InterviewACBadge({ active }: { active: boolean }) {
  if (!active) return null;
  return <Badge tone="ok">Interview AC</Badge>;
}

export function ListBadges({ lists }: { lists?: string[] }) {
  if (!lists || lists.length === 0) return null;
  const labelMap: Record<string, string> = {
    foundation: "Foundation",
    "blind-75": "Blind 75",
    "grind-75": "Grind 75",
    "neetcode-150": "NeetCode 150",
  };
  return (
    <>
      {lists.map((item) => (
        <Badge key={item} tone="neutral">
          {labelMap[item] ?? item}
        </Badge>
      ))}
    </>
  );
}

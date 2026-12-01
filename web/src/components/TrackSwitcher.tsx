interface TrackSwitcherProps {
  activeTrack: string;
  onSelectTrack: (trackId: string) => void;
}

export function TrackSwitcher({ activeTrack, onSelectTrack }: TrackSwitcherProps) {
  const options = [
    { id: "dsa", label: "DSA" },
    { id: "byo-db", label: "Build Your Own DB" },
  ];
  return (
    <div
      role="tablist"
      aria-label="Chọn lộ trình"
      style={{
        display: "inline-flex",
        alignItems: "center",
        padding: "2px",
        borderRadius: "6px",
        background: "var(--bg-elevated)",
        border: "1px solid var(--border-hairline)",
      }}
    >
      {options.map((opt) => {
        const selected = activeTrack === opt.id;
        return (
          <button
            key={opt.id}
            type="button"
            role="tab"
            aria-selected={selected}
            onClick={() => onSelectTrack(opt.id)}
            style={{
              padding: "3px 10px",
              borderRadius: "4px",
              border: "none",
              fontSize: "12.5px",
              fontWeight: selected ? 600 : 500,
              background: selected ? "var(--bg-surface)" : "transparent",
              color: selected ? "var(--text-primary)" : "var(--text-secondary)",
              transition: "background 0.15s ease, color 0.15s ease",
            }}
          >
            {opt.label}
          </button>
        );
      })}
    </div>
  );
}

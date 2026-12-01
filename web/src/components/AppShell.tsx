import type { ReactNode } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Moon, Search, Sun } from "lucide-react";
import { TrackSwitcher } from "./TrackSwitcher";

interface AppShellProps {
  activeTrack: string;
  onSelectTrack: (trackId: string) => void;
  theme: "dark" | "light";
  onToggleTheme: () => void;
  onOpenSearch: () => void;
  children: ReactNode;
}

export function AppShell({
  activeTrack,
  onSelectTrack,
  theme,
  onToggleTheme,
  onOpenSearch,
  children,
}: AppShellProps) {
  const location = useLocation();
  const navigate = useNavigate();

  const handleTrackSwitch = (trackId: string) => {
    onSelectTrack(trackId);
    if (location.pathname.startsWith("/roadmap")) {
      navigate(`/roadmap?track=${trackId}`);
    }
  };

  const navItems = [
    { to: "/", label: "Hôm nay", active: location.pathname === "/" },
    {
      to: `/roadmap?track=${activeTrack}`,
      label: "Lộ trình",
      active: location.pathname.startsWith("/roadmap"),
    },
    {
      to: "/groups/go-toolkit",
      label: "Go Toolkit",
      active: location.pathname === "/groups/go-toolkit",
    },
  ];

  return (
    <div style={{ display: "flex", flexDirection: "column", minHeight: "100vh" }}>
      <header
        style={{
          height: "48px",
          flexShrink: 0,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: "16px",
          padding: "0 16px",
          background: "var(--bg-surface)",
          borderBottom: "1px solid var(--border-hairline)",
          position: "sticky",
          top: 0,
          zIndex: 20,
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "18px" }}>
          <Link
            to="/"
            style={{
              fontFamily: "var(--font-mono)",
              fontWeight: 700,
              fontSize: "15px",
              letterSpacing: "-0.03em",
              color: "var(--text-primary)",
            }}
          >
            need<span style={{ color: "var(--accent)" }}>code</span>
          </Link>

          <TrackSwitcher activeTrack={activeTrack} onSelectTrack={handleTrackSwitch} />

          <nav aria-label="Điều hướng chính" style={{ display: "flex", alignItems: "center", gap: "4px" }}>
            {navItems.map((item) => (
              <Link
                key={item.label}
                to={item.to}
                style={{
                  padding: "6px 10px",
                  borderRadius: "6px",
                  fontSize: "13px",
                  fontWeight: item.active ? 600 : 500,
                  color: item.active ? "var(--text-primary)" : "var(--text-secondary)",
                  background: item.active ? "var(--bg-elevated)" : "transparent",
                }}
              >
                {item.label}
              </Link>
            ))}
          </nav>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <button
            type="button"
            id="nc-cmd-k-trigger"
            onClick={onOpenSearch}
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: "8px",
              padding: "5px 10px",
              borderRadius: "6px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-elevated)",
              color: "var(--text-secondary)",
              fontSize: "12.5px",
            }}
          >
            <Search size={14} />
            <span>Tìm nhanh</span>
            <kbd
              style={{
                fontSize: "11px",
                padding: "0 4px",
                borderRadius: "3px",
                border: "1px solid var(--border-hairline)",
                color: "var(--text-muted)",
              }}
            >
              Cmd+K
            </kbd>
          </button>

          <button
            type="button"
            id="nc-theme-toggle"
            onClick={onToggleTheme}
            aria-label={theme === "dark" ? "Chuyển sang giao diện Sáng" : "Chuyển sang giao diện Tối"}
            title={theme === "dark" ? "Giao diện Sáng" : "Giao diện Tối"}
            style={{
              display: "inline-flex",
              alignItems: "center",
              justifyContent: "center",
              width: "32px",
              height: "32px",
              borderRadius: "6px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-elevated)",
              color: "var(--text-secondary)",
            }}
          >
            {theme === "dark" ? <Sun size={15} /> : <Moon size={15} />}
          </button>
        </div>
      </header>

      <div style={{ flex: 1, display: "flex", flexDirection: "column", minHeight: 0 }}>
        {children}
      </div>
    </div>
  );
}

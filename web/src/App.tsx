import { useCallback, useEffect, useState } from "react";
import { BrowserRouter, Route, Routes } from "react-router-dom";
import { api } from "./api/client";
import { AppShell } from "./components/AppShell";
import { CommandPalette } from "./components/CommandPalette";
import { UnlockGate } from "./components/UnlockGate";
import { useKeyboardShortcuts } from "./hooks/useKeyboardShortcuts";
import { usePreferences } from "./hooks/usePreferences";
import { useTheme } from "./hooks/useTheme";
import { GroupPage } from "./pages/GroupPage";
import { RoadmapPage } from "./pages/RoadmapPage";
import { TodayPage } from "./pages/TodayPage";
import { WorkspacePage } from "./pages/WorkspacePage";

function ShellContent() {
  const [authChecked, setAuthChecked] = useState(false);
  const [locked, setLocked] = useState(false);
  const [activeTrack, setActiveTrack] = useState<string>("dsa");
  const [paletteOpen, setPaletteOpen] = useState(false);

  const { prefs, updatePrefs } = usePreferences(authChecked && !locked);
  useTheme(prefs.theme);

  const checkAuth = useCallback(async () => {
    try {
      const st = await api.authStatus();
      setLocked(st.locked);
    } catch {
      setLocked(false);
    } finally {
      setAuthChecked(true);
    }
  }, []);

  useEffect(() => {
    checkAuth();
  }, [checkAuth]);

  const openPalette = useCallback(() => setPaletteOpen((o) => !o), []);
  useKeyboardShortcuts({ onCommandPalette: openPalette });

  const handleUnlock = async (token: string) => {
    await api.unlock(token);
    setLocked(false);
  };

  if (!authChecked) {
    return (
      <div style={{ padding: "40px", textAlign: "center", color: "var(--text-secondary)" }}>
        Đang khởi tạo phòng tập NeedCode...
      </div>
    );
  }

  if (locked) {
    return <UnlockGate onUnlock={handleUnlock} />;
  }

  return (
    <AppShell
      activeTrack={activeTrack}
      onSelectTrack={setActiveTrack}
      theme={prefs.theme}
      onToggleTheme={() =>
        updatePrefs({ theme: prefs.theme === "dark" ? "light" : "dark" })
      }
      onOpenSearch={() => setPaletteOpen(true)}
    >
      <Routes>
        <Route
          path="/"
          element={<TodayPage prefs={prefs} onUpdatePrefs={updatePrefs} />}
        />
        <Route
          path="/roadmap"
          element={<RoadmapPage onTrackLoaded={setActiveTrack} />}
        />
        <Route
          path="/groups/:slug"
          element={<GroupPage onTrackLoaded={setActiveTrack} />}
        />
        <Route
          path="/units/:slug"
          element={
            <WorkspacePage
              prefs={prefs}
              onUpdatePrefs={updatePrefs}
              onTrackLoaded={setActiveTrack}
            />
          }
        />
        <Route
          path="*"
          element={<TodayPage prefs={prefs} onUpdatePrefs={updatePrefs} />}
        />
      </Routes>
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </AppShell>
  );
}

export function App() {
  return (
    <BrowserRouter>
      <ShellContent />
    </BrowserRouter>
  );
}

export default App;

import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client";
import type { PreferencesDTO } from "../api/types";

const DEFAULT_PREFS: PreferencesDTO = {
  theme: "dark",
  vim_mode: false,
  font_size: 14,
  daily_review_cap: 3,
  skip_toolkit: false,
};

export function usePreferences(enabled: boolean) {
  const [prefs, setPrefs] = useState<PreferencesDTO>(() => {
    try {
      const savedTheme = localStorage.getItem("needcode_theme");
      if (savedTheme === "light" || savedTheme === "dark") {
        return { ...DEFAULT_PREFS, theme: savedTheme };
      }
    } catch {
      // ignore
    }
    return DEFAULT_PREFS;
  });

  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    api
      .getPreferences()
      .then((res) => {
        if (alive) setPrefs(res);
      })
      .catch(() => {
        // fallback to defaults
      });
    return () => {
      alive = false;
    };
  }, [enabled]);

  const updatePrefs = useCallback(
    async (patch: Partial<PreferencesDTO>) => {
      const next = { ...prefs, ...patch };
      setPrefs(next);
      try {
        const saved = await api.updatePreferences(next);
        setPrefs(saved);
      } catch {
        // keep optimistic local state
      }
    },
    [prefs],
  );

  return { prefs, updatePrefs };
}

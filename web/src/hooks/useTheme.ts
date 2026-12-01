import { useEffect } from "react";

export function useTheme(theme: "dark" | "light") {
  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
    try {
      localStorage.setItem("needcode_theme", theme);
    } catch {
      // ignore storage errors
    }
  }, [theme]);
}

import { useEffect } from "react";

export interface ShortcutHandlers {
  onCommandPalette?: () => void;
  onRun?: () => void;
  onSubmit?: () => void;
  onSave?: () => void;
}

export function useKeyboardShortcuts(handlers: ShortcutHandlers) {
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const mod = e.metaKey || e.ctrlKey;
      if (!mod) return;

      const key = e.key.toLowerCase();
      if (key === "k" && handlers.onCommandPalette) {
        e.preventDefault();
        handlers.onCommandPalette();
        return;
      }
      if (key === "s" && handlers.onSave) {
        e.preventDefault();
        handlers.onSave();
        return;
      }
      if (e.key === "Enter" && e.shiftKey && handlers.onSubmit) {
        e.preventDefault();
        handlers.onSubmit();
        return;
      }
      if (e.key === "Enter" && !e.shiftKey && handlers.onRun) {
        e.preventDefault();
        handlers.onRun();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [handlers.onCommandPalette, handlers.onRun, handlers.onSubmit, handlers.onSave]);
}

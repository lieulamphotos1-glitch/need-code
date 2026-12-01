import { autocompletion } from "@codemirror/autocomplete";
import { go, goLanguage } from "@codemirror/lang-go";
import { HighlightStyle, LanguageSupport, syntaxHighlighting } from "@codemirror/language";
import type { Extension } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { tags as t } from "@lezer/highlight";

export function buildEditorTheme(theme: "dark" | "light", fontSize: number): Extension {
  const isDark = theme === "dark";

  const baseTheme = EditorView.theme(
    {
      "&": {
        height: "100%",
        backgroundColor: "var(--bg-canvas)",
        color: "var(--text-primary)",
        fontSize: `${fontSize}px`,
        fontFamily: "var(--font-mono)",
      },
      ".cm-scroller": {
        overflow: "auto",
        fontFamily: "var(--font-mono)",
        lineHeight: "1.6",
      },
      ".cm-content": {
        caretColor: "var(--accent)",
        padding: "12px 0",
      },
      ".cm-gutters": {
        backgroundColor: "var(--bg-surface)",
        color: "var(--text-muted)",
        borderRight: "1px solid var(--border-hairline)",
      },
      ".cm-activeLineGutter": {
        backgroundColor: "var(--bg-elevated)",
        color: "var(--text-primary)",
      },
      ".cm-activeLine": {
        backgroundColor: isDark ? "rgba(255, 255, 255, 0.035)" : "rgba(15, 23, 42, 0.035)",
      },
      ".cm-selectionBackground, &.cm-focused .cm-selectionBackground": {
        backgroundColor: isDark ? "rgba(56, 189, 248, 0.22)" : "rgba(15, 118, 110, 0.18)",
      },
      ".cm-cursor": {
        borderLeftColor: "var(--accent)",
        borderLeftWidth: "2px",
      },
      ".cm-tooltip": {
        backgroundColor: "var(--bg-surface)",
        border: "1px solid var(--border-hairline)",
        color: "var(--text-primary)",
        borderRadius: "6px",
      },
      ".cm-tooltip-autocomplete > ul > li[aria-selected]": {
        backgroundColor: "var(--accent-soft)",
        color: "var(--text-primary)",
      },
      ".cm-diagnostic-error": {
        borderLeft: "3px solid var(--status-err)",
        paddingLeft: "8px",
      },
    },
    { dark: isDark },
  );

  const highlightStyle = HighlightStyle.define(
    isDark
      ? [
          { tag: t.keyword, color: "#38BDF8" },
          { tag: [t.typeName, t.className], color: "#7DD3FC" },
          { tag: [t.function(t.variableName), t.function(t.propertyName)], color: "#ECEEF2", fontWeight: "600" },
          { tag: [t.string, t.special(t.string)], color: "#34D399" },
          { tag: [t.number, t.bool, t.null], color: "#FBBF24" },
          { tag: t.comment, color: "#7E8698", fontStyle: "italic" },
          { tag: [t.operator, t.punctuation], color: "#A0A8B8" },
        ]
      : [
          { tag: t.keyword, color: "#0F766E", fontWeight: "600" },
          { tag: [t.typeName, t.className], color: "#115E59" },
          { tag: [t.function(t.variableName), t.function(t.propertyName)], color: "#17181C", fontWeight: "600" },
          { tag: [t.string, t.special(t.string)], color: "#047857" },
          { tag: [t.number, t.bool, t.null], color: "#9A3412" },
          { tag: t.comment, color: "#666C7A", fontStyle: "italic" },
          { tag: [t.operator, t.punctuation], color: "#525866" },
        ],
  );

  return [baseTheme, syntaxHighlighting(highlightStyle)];
}

export interface GoModeOptions {
  interviewMode: boolean;
  lspExtension?: Extension | null;
}

/**
 * Xây dựng extension ngôn ngữ Go cho CodeMirror 6.
 * Ở Interview Mode: chỉ nạp goLanguage (highlight + thụt lề), tách hoàn toàn LSP,
 * autocompletion() và toàn bộ snippet/localCompletion của @codemirror/lang-go.
 */
export function buildGoModeExtensions(opts: GoModeOptions): Extension[] {
  if (opts.interviewMode) {
    return [new LanguageSupport(goLanguage)];
  }
  const exts: Extension[] = [go(), autocompletion()];
  if (opts.lspExtension) {
    exts.push(opts.lspExtension);
  }
  return exts;
}

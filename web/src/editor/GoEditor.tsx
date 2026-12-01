import { useEffect, useRef, useState } from "react";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { setDiagnostics, type Diagnostic } from "@codemirror/lint";
import { Compartment, EditorState, type Extension } from "@codemirror/state";
import {
  EditorView,
  drawSelection,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
} from "@codemirror/view";
import { vim } from "@replit/codemirror-vim";
import type { CompileErrorDTO, EditorFileDTO } from "../api/types";
import { buildEditorTheme, buildGoModeExtensions } from "./cmTheme";
import { buildLspUrl, createWebSocketLspSession, type ManagedLspSession } from "./lspTransport";

interface GoEditorProps {
  file: EditorFileDTO;
  theme: "dark" | "light";
  fontSize: number;
  vimMode: boolean;
  interviewMode: boolean;
  compileErrors: CompileErrorDTO[];
  onChange: (nextContent: string) => void;
  onLspStatusChange?: (status: "off" | "connecting" | "connected" | "disconnected") => void;
}

function deriveWorkspaceRootUri(lspUri: string): string {
  // file:///.../workspaces/<key>/<file.go> -> file:///.../workspaces
  if (!lspUri.startsWith("file://")) return "";
  const idx = lspUri.lastIndexOf("/workspaces/");
  if (idx > 0) {
    return lspUri.slice(0, idx + "/workspaces".length);
  }
  const slash = lspUri.lastIndexOf("/");
  return slash > 7 ? lspUri.slice(0, slash) : lspUri;
}

export function GoEditor({
  file,
  theme,
  fontSize,
  vimMode,
  interviewMode,
  compileErrors,
  onChange,
  onLspStatusChange,
}: GoEditorProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const viewRef = useRef<EditorView | null>(null);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;

  const themeCompRef = useRef(new Compartment());
  const modeCompRef = useRef(new Compartment());
  const vimCompRef = useRef(new Compartment());
  const readOnlyCompRef = useRef(new Compartment());

  const lspSessionRef = useRef<ManagedLspSession | null>(null);
  const [lspPluginExt, setLspPluginExt] = useState<Extension | null>(null);

  // Quản lý phiên WebSocket gopls 1:1 — tắt hẳn khi Interview Mode hoặc file chỉ đọc.
  useEffect(() => {
    if (lspSessionRef.current) {
      lspSessionRef.current.close();
      lspSessionRef.current = null;
    }

    if (interviewMode || !file.editable || !file.lsp_uri) {
      setLspPluginExt(null);
      onLspStatusChange?.("off");
      return;
    }

    if (typeof window === "undefined" || typeof WebSocket === "undefined") {
      setLspPluginExt(null);
      onLspStatusChange?.("off");
      return;
    }

    const wsUrl = buildLspUrl(window.location.protocol, window.location.host);
    const rootUri = deriveWorkspaceRootUri(file.lsp_uri);
    const session = createWebSocketLspSession(wsUrl, rootUri, (st) => {
      onLspStatusChange?.(st);
    });
    lspSessionRef.current = session;
    setLspPluginExt(session.client.plugin(file.lsp_uri, "go"));

    return () => {
      session.close();
      if (lspSessionRef.current === session) {
        lspSessionRef.current = null;
      }
    };
  }, [interviewMode, file.editable, file.lsp_uri, onLspStatusChange]);

  // Khởi tạo EditorView một lần khi đổi file.
  useEffect(() => {
    const parent = containerRef.current;
    if (!parent) return;

    const state = EditorState.create({
      doc: file.content,
      extensions: [
        lineNumbers(),
        highlightActiveLineGutter(),
        highlightActiveLine(),
        drawSelection(),
        history(),
        keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]),
        themeCompRef.current.of(buildEditorTheme(theme, fontSize)),
        vimCompRef.current.of(vimMode ? vim() : []),
        readOnlyCompRef.current.of([
          EditorState.readOnly.of(!file.editable),
          EditorView.editable.of(file.editable),
        ]),
        modeCompRef.current.of(
          buildGoModeExtensions({
            interviewMode,
            lspExtension: interviewMode ? null : lspPluginExt,
          }),
        ),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) {
            onChangeRef.current(update.state.doc.toString());
          }
        }),
      ],
    });

    const view = new EditorView({ state, parent });
    viewRef.current = view;

    return () => {
      view.destroy();
      viewRef.current = null;
    };
    // Chỉ tạo lại EditorView khi chuyển sang file khác.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [file.name]);

  // Đồng bộ nội dung bên ngoài (ví dụ sau Format, Reset hoặc Baseline).
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    const current = view.state.doc.toString();
    if (current !== file.content) {
      view.dispatch({
        changes: { from: 0, to: current.length, insert: file.content },
      });
    }
  }, [file.content]);

  // Cập nhật theme & cỡ chữ.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    view.dispatch({
      effects: themeCompRef.current.reconfigure(buildEditorTheme(theme, fontSize)),
    });
  }, [theme, fontSize]);

  // Cập nhật Vim mode.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    view.dispatch({
      effects: vimCompRef.current.reconfigure(vimMode ? vim() : []),
    });
  }, [vimMode]);

  // Cập nhật chế độ Practice / Interview + LSP plugin.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    view.dispatch({
      effects: modeCompRef.current.reconfigure(
        buildGoModeExtensions({
          interviewMode,
          lspExtension: interviewMode ? null : lspPluginExt,
        }),
      ),
    });
  }, [interviewMode, lspPluginExt]);

  // Hiển thị lỗi biên dịch inline ngay trong cả Practice lẫn Interview Mode.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    const doc = view.state.doc;
    const diags: Diagnostic[] = [];
    for (const ce of compileErrors) {
      if (ce.file && ce.file !== file.name) continue;
      if (ce.line < 1 || ce.line > doc.lines) continue;
      const lineObj = doc.line(ce.line);
      const from = Math.min(lineObj.to, lineObj.from + Math.max(0, ce.column - 1));
      const to = Math.min(lineObj.to, Math.max(from + 1, lineObj.to));
      diags.push({
        from,
        to,
        severity: "error",
        message: ce.message,
      });
    }
    view.dispatch(setDiagnostics(view.state, diags));
  }, [compileErrors, file.name]);

  return (
    <div
      ref={containerRef}
      data-testid="go-editor"
      style={{
        flex: 1,
        minHeight: 0,
        overflow: "hidden",
        background: "var(--bg-canvas)",
      }}
    />
  );
}

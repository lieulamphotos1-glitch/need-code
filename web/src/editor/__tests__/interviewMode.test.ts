import { describe, expect, it } from "vitest";
import { EditorState } from "@codemirror/state";
import { buildGoModeExtensions } from "../cmTheme";
import { buildLspUrl } from "../lspTransport";

describe("Airtight Interview Mode & WebSocket LSP Transport", () => {
  it("selects wss:// on https: and ws:// on http:", () => {
    expect(buildLspUrl("https:", "needcode.tailnet.ts.net")).toBe(
      "wss://needcode.tailnet.ts.net/api/lsp",
    );
    expect(buildLspUrl("http:", "127.0.0.1:3333")).toBe(
      "ws://127.0.0.1:3333/api/lsp",
    );
  });

  it("strips both LSP and @codemirror/lang-go completion/snippet sources in Interview Mode", () => {
    const sampleDoc = "package p\n\nfunc main() {\n\tfor\n}\n";

    const practiceState = EditorState.create({
      doc: sampleDoc,
      extensions: buildGoModeExtensions({ interviewMode: false }),
    });
    const practiceSources = practiceState.languageDataAt("autocomplete", sampleDoc.length - 3);
    expect(practiceSources.length).toBeGreaterThan(0);

    const interviewState = EditorState.create({
      doc: sampleDoc,
      extensions: buildGoModeExtensions({ interviewMode: true }),
    });
    const interviewSources = interviewState.languageDataAt("autocomplete", sampleDoc.length - 3);
    expect(interviewSources.length).toBe(0);
  });
});

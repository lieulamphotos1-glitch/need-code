import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { UnlockGate } from "../UnlockGate";
import { renderSafeMarkdown } from "../MarkdownView";
import { DifficultyBadge, FrequencyBadge, StatusBadge } from "../TagBadges";

describe("UnlockGate & Core Shell Components", () => {
  it("renders Vietnamese UnlockGate with ACCESS_TOKEN input and error state", () => {
    const html = renderToStaticMarkup(
      <UnlockGate onUnlock={async () => {}} errorMessage="Mã truy cập không chính xác." />,
    );
    expect(html).toContain("Mở khóa NeedCode");
    expect(html).toContain("ACCESS_TOKEN");
    expect(html).toContain("Mã truy cập không chính xác.");
    expect(html).toContain('type="password"');
  });

  it("renders Vietnamese badges cleanly", () => {
    const html = renderToStaticMarkup(
      <div>
        <StatusBadge status="needs_review" />
        <FrequencyBadge frequency="must-know" />
        <DifficultyBadge difficulty="hard" />
      </div>,
    );
    expect(html).toContain("Cần ôn lại");
    expect(html).toContain("Cốt lõi");
    expect(html).toContain("Khó");
  });

  it("sanitizes dangerous script tags in MarkdownView", () => {
    const html = renderSafeMarkdown("## Tiêu đề\n\n<script>alert(1)</script>An toàn");
    expect(html).toContain("Tiêu đề");
    expect(html).toContain("An toàn");
    expect(html).not.toContain("<script>");
  });
});

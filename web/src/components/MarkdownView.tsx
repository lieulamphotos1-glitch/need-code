import { useMemo } from "react";
import { marked } from "marked";
import DOMPurify from "dompurify";

interface MarkdownViewProps {
  content: string;
  className?: string;
}

export function renderSafeMarkdown(content: string): string {
  const rawHtml = marked.parse(content || "", {
    async: false,
    gfm: true,
    breaks: false,
  });
  const htmlStr = typeof rawHtml === "string" ? rawHtml : "";
  if (typeof window !== "undefined" && typeof DOMPurify.sanitize === "function") {
    return DOMPurify.sanitize(htmlStr);
  }
  // Fallback an toàn trong môi trường SSR/Node test (loại bỏ thẻ script/iframe).
  return htmlStr
    .replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, "")
    .replace(/<iframe[\s\S]*?>[\s\S]*?<\/iframe>/gi, "")
    .replace(/\son\w+="[^"]*"/gi, "");
}

export function MarkdownView({ content, className = "" }: MarkdownViewProps) {
  const html = useMemo(() => renderSafeMarkdown(content), [content]);
  return (
    <div
      className={`nc-prose ${className}`.trim()}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}

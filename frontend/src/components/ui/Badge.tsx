import type { ReactNode } from "react";
import { cx } from "../../lib/classNames";
export function Badge({ tone = "neutral", children }: { tone?: string; children: ReactNode }) {
  return <span className={cx("badge", `badge-${tone}`)}>{children}</span>;
}
export function toneFor(value?: string | null): string {
  switch (value) {
    case "won": case "resolved": case "closed": case "converted": case "success": case "done": return "success";
    case "lost": case "urgent": case "error": case "overdue": return "danger";
    case "high": case "pending": case "duplicate": case "negotiation": return "warning";
    case "new": case "open": case "qualified": return "info";
    default: return "neutral";
  }
}

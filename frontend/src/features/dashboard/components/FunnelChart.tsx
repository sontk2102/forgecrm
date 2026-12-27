import { label, STAGE_LABELS } from "../../../lib/labels";
import { formatMoney } from "../../../lib/format";
import type { DashboardData } from "../types";
export function FunnelChart({ funnel }: { funnel: DashboardData["funnel"] }) {
  const max = Math.max(1, ...funnel.map((f) => f.count));
  return (
    <section className="card">
      <h3>Phễu cơ hội theo giai đoạn</h3>
      {funnel.length === 0 ? <p className="muted">Chưa có cơ hội nào.</p> : funnel.map((f) => (
        <div className="funnel-row" key={f.stage}>
          <span>{label(STAGE_LABELS, f.stage)}</span>
          <div className="funnel-bar"><div className="funnel-fill" style={{ width: `${(f.count / max) * 100}%` }} /></div>
          <span className="muted small">{f.count} · {formatMoney(f.value)}</span>
        </div>
      ))}
    </section>
  );
}

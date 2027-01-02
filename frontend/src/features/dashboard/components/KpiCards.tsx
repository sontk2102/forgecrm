import { formatMoney, formatNumber } from "../../../lib/format";
import type { DashboardData } from "../types";
export function KpiCards({ kpis }: { kpis: DashboardData["kpis"] }) {
  const cards = [
    { label: "Liên hệ", value: formatNumber(kpis.contacts) },
    { label: "Khách tiềm năng", value: formatNumber(kpis.leads) },
    { label: "Cơ hội đang mở", value: formatNumber(kpis.open_deals) },
    { label: "Giá trị pipeline", value: formatMoney(kpis.pipeline_value) },
    { label: "Doanh thu đã thắng", value: formatMoney(kpis.won_value) },
    { label: "Phiếu đang mở", value: formatNumber(kpis.open_tickets) },
    { label: "Phiếu quá hạn SLA", value: formatNumber(kpis.overdue_tickets), alert: kpis.overdue_tickets > 0 },
    { label: "Việc đến hạn hôm nay", value: formatNumber(kpis.tasks_due_today) },
  ];
  return (
    <section className="kpi-grid" aria-label="Chỉ số chính">
      {cards.map((c) => (
        <article key={c.label} className={`kpi-card${c.alert ? " kpi-alert" : ""}`}>
          <span>{c.label}</span><strong>{c.value}</strong>
        </article>
      ))}
    </section>
  );
}

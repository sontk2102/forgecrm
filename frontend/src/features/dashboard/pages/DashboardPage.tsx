import { fetchDashboard } from "../api";
import { KpiCards } from "../components/KpiCards";
import { FunnelChart } from "../components/FunnelChart";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { Badge, toneFor } from "../../../components/ui/Badge";
import { formatDateTime } from "../../../lib/format";
import { ACTIVITY_TYPE_LABELS, PRIORITY_LABELS, label } from "../../../lib/labels";

export function DashboardPage() {
  const { data, loading, error, reload } = useAsyncData(fetchDashboard, []);
  if (loading && !data) return <><PageHeader title="Tổng quan" /><Loading /></>;
  if (error && !data) return <><PageHeader title="Tổng quan" /><ErrorState message={error} onRetry={reload} /></>;
  if (!data) return null;
  return (
    <>
      <PageHeader title="Tổng quan" subtitle="Pipeline, việc đến hạn và phiếu hỗ trợ cần chú ý hôm nay." />
      <KpiCards kpis={data.kpis} />
      <div className="dashboard-grid">
        <div className="stack">
          <FunnelChart funnel={data.funnel} />
          <section className="card">
            <h3>Hoạt động gần đây</h3>
            {data.recent_activities.length === 0 ? <p className="muted">Chưa có hoạt động.</p> : (
              <ul className="mini-list">
                {data.recent_activities.map((a) => (
                  <li key={a.id}>
                    <div><strong>{a.subject}</strong>
                      <div className="muted small">{label(ACTIVITY_TYPE_LABELS, a.type)} · {a.related_label || "—"} · {a.owner_name || "—"}</div>
                    </div>
                    <span className="muted small">{formatDateTime(a.created_at)}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
        <div className="stack">
          <section className="card">
            <h3>Công việc đến hạn</h3>
            {data.due_tasks.length === 0 ? <p className="muted">Không có việc nào đến hạn.</p> : (
              <ul className="mini-list">
                {data.due_tasks.map((t) => (
                  <li key={t.id}>
                    <div><strong>{t.subject}</strong>
                      <div className="muted small">{t.related_label || "—"} · {t.owner_name || "—"}</div>
                    </div>
                    <span className="muted small">{formatDateTime(t.due_at)}</span>
                  </li>
                ))}
              </ul>
            )}
            <p style={{ marginTop: 12 }}><a href="#/activities">Xem tất cả hoạt động →</a></p>
          </section>
          <section className="card">
            <h3>Phiếu hỗ trợ sắp/quá hạn SLA</h3>
            {data.sla_tickets.length === 0 ? <p className="muted">Không có phiếu nào cần chú ý.</p> : (
              <ul className="mini-list">
                {data.sla_tickets.map((t) => (
                  <li key={t.id}>
                    <div><strong>{t.subject}</strong>
                      <div className="muted small">{t.contact_name || "—"} · hạn {formatDateTime(t.sla_due_at)}</div>
                    </div>
                    <div className="row-gap">
                      <Badge tone={toneFor(t.priority)}>{label(PRIORITY_LABELS, t.priority)}</Badge>
                      {t.overdue && <Badge tone="danger">Quá hạn SLA</Badge>}
                    </div>
                  </li>
                ))}
              </ul>
            )}
            <p style={{ marginTop: 12 }}><a href="#/tickets">Xem phiếu hỗ trợ →</a></p>
          </section>
        </div>
      </div>
    </>
  );
}

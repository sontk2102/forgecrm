import { useState } from "react";
import { listTickets, setTicketStatus } from "../api";
import type { Ticket } from "../types";
import { TicketFormModal } from "../components/TicketFormModal";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { Button } from "../../../components/ui/Button";
import { Badge, toneFor } from "../../../components/ui/Badge";
import { DataTable } from "../../../components/ui/DataTable";
import { Pagination } from "../../../components/ui/Pagination";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { formatDateTime } from "../../../lib/format";
import { PRIORITY_LABELS, TICKET_STATUS_LABELS, label } from "../../../lib/labels";

const STATUSES = ["new", "open", "pending", "resolved", "closed"];
export function TicketsPage() {
  const toast = useToast();
  const [q, setQ] = useState(""); const [status, setStatus] = useState(""); const [priority, setPriority] = useState("");
  const [applied, setApplied] = useState({ q: "", status: "", priority: "" });
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<Ticket | null | undefined>(undefined);
  const { data, loading, error, reload } = useAsyncData(
    () => listTickets({ ...applied, page }), [applied, page]);
  const changeStatus = async (t: Ticket, next: string) => {
    try { await setTicketStatus(t.id, next); toast("Đã đổi trạng thái phiếu"); await reload(); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  return (
    <>
      <PageHeader title="Phiếu hỗ trợ" subtitle="Theo dõi yêu cầu của khách hàng và cam kết SLA."
        action={<Button onClick={() => setEditing(null)}>+ Tạo phiếu</Button>} />
      <form className="toolbar" onSubmit={(e) => {
        e.preventDefault(); setApplied({ q: q.trim(), status, priority }); setPage(1);
      }}>
        <input className="input" placeholder="Tìm theo tiêu đề phiếu…" value={q}
          onChange={(e) => setQ(e.target.value)} aria-label="Tìm phiếu hỗ trợ" />
        <select className="input" value={status} onChange={(e) => setStatus(e.target.value)} aria-label="Lọc trạng thái">
          <option value="">Mọi trạng thái</option>
          {STATUSES.map((s) => <option key={s} value={s}>{label(TICKET_STATUS_LABELS, s)}</option>)}
        </select>
        <select className="input" value={priority} onChange={(e) => setPriority(e.target.value)} aria-label="Lọc ưu tiên">
          <option value="">Mọi ưu tiên</option>
          {["low", "medium", "high", "urgent"].map((p) => (
            <option key={p} value={p}>{label(PRIORITY_LABELS, p)}</option>
          ))}
        </select>
        <Button variant="secondary" type="submit">Lọc</Button>
      </form>
      {loading && !data ? <Loading /> : error && !data ? <ErrorState message={error} onRetry={reload} />
        : !data || data.data.length === 0 ? (
          <EmptyState title="Chưa có phiếu hỗ trợ nào" action={<Button onClick={() => setEditing(null)}>Tạo phiếu</Button>} />
        ) : (
          <>
            <DataTable head={["Phiếu", "Khách hàng", "Ưu tiên", "Hạn SLA", "Phụ trách", "Trạng thái", ""]}>
              {data.data.map((t) => (
                <tr key={t.id}>
                  <td><strong>{t.subject}</strong>
                    {t.description && <div className="muted small">{t.description}</div>}</td>
                  <td>{t.contact_name || "—"}</td>
                  <td><Badge tone={toneFor(t.priority)}>{label(PRIORITY_LABELS, t.priority)}</Badge></td>
                  <td>
                    <div>{formatDateTime(t.sla_due_at)}</div>
                    {t.overdue && <Badge tone="danger">Quá hạn SLA</Badge>}
                  </td>
                  <td>{t.assignee_name || "Chưa giao"}</td>
                  <td>
                    <select className="input" style={{ width: "auto", minHeight: 36 }} value={t.status}
                      aria-label="Đổi trạng thái phiếu" onChange={(e) => void changeStatus(t, e.target.value)}>
                      {STATUSES.map((s) => <option key={s} value={s}>{label(TICKET_STATUS_LABELS, s)}</option>)}
                    </select>
                  </td>
                  <td><Button variant="ghost" size="sm" onClick={() => setEditing(t)}>Sửa</Button></td>
                </tr>
              ))}
            </DataTable>
            <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
          </>
        )}
      {editing !== undefined && (
        <TicketFormModal ticket={editing} onClose={() => setEditing(undefined)} onSaved={() => { void reload(); }} />
      )}
    </>
  );
}

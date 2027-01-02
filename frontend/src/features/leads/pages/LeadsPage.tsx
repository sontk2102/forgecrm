import { useState } from "react";
import { listLeads, setLeadStatus } from "../api";
import type { Lead } from "../types";
import { LeadFormModal } from "../components/LeadFormModal";
import { ConvertLeadModal } from "../components/ConvertLeadModal";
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
import { fullName } from "../../../lib/format";
import { LEAD_STATUS_LABELS, label } from "../../../lib/labels";

const STATUSES = ["new", "working", "qualified", "unqualified", "converted"];
export function LeadsPage() {
  const toast = useToast();
  const [q, setQ] = useState(""); const [status, setStatus] = useState(""); const [source, setSource] = useState("");
  const [applied, setApplied] = useState({ q: "", status: "", source: "" });
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<Lead | null | undefined>(undefined);
  const [converting, setConverting] = useState<Lead | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () => listLeads({ ...applied, page }), [applied, page]);
  const changeStatus = async (lead: Lead, next: string) => {
    try { await setLeadStatus(lead.id, next); toast("Đã đổi trạng thái khách tiềm năng"); await reload(); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  return (
    <>
      <PageHeader title="Khách tiềm năng" subtitle="Tiếp nhận, chấm điểm, phân công và chuyển đổi thành cơ hội."
        action={<Button onClick={() => setEditing(null)}>+ Thêm khách tiềm năng</Button>} />
      <form className="toolbar" onSubmit={(e) => {
        e.preventDefault(); setApplied({ q: q.trim(), status, source: source.trim() }); setPage(1);
      }}>
        <input className="input" placeholder="Tìm theo tên, email, công ty…" value={q}
          onChange={(e) => setQ(e.target.value)} aria-label="Tìm khách tiềm năng" />
        <select className="input" value={status} onChange={(e) => setStatus(e.target.value)} aria-label="Lọc trạng thái">
          <option value="">Mọi trạng thái</option>
          {STATUSES.map((s) => <option key={s} value={s}>{label(LEAD_STATUS_LABELS, s)}</option>)}
        </select>
        <input className="input" placeholder="Nguồn" value={source} style={{ maxWidth: 180 }}
          onChange={(e) => setSource(e.target.value)} aria-label="Lọc nguồn" />
        <Button variant="secondary" type="submit">Lọc</Button>
      </form>
      {loading && !data ? <Loading /> : error && !data ? <ErrorState message={error} onRetry={reload} />
        : !data || data.data.length === 0 ? (
          <EmptyState title="Chưa có khách tiềm năng nào" action={<Button onClick={() => setEditing(null)}>Thêm mới</Button>} />
        ) : (
          <>
            <DataTable head={["Khách tiềm năng", "Công ty / Nguồn", "Điểm", "Phụ trách", "Trạng thái", ""]}>
              {data.data.map((lead) => (
                <tr key={lead.id}>
                  <td><strong>{fullName(lead.first_name, lead.last_name)}</strong>
                    <div className="muted small">{lead.email}</div></td>
                  <td>{lead.company_name || "—"}<div className="muted small">{lead.source || ""}</div></td>
                  <td><Badge tone={lead.score >= 70 ? "success" : lead.score >= 40 ? "warning" : "neutral"}>{lead.score}</Badge></td>
                  <td>{lead.assigned_name || "Chưa giao"}
                    {lead.territory && <div className="muted small">{lead.territory}</div>}</td>
                  <td>
                    {lead.status === "converted" ? <Badge tone="success">Đã chuyển đổi</Badge> : (
                      <select className="input" style={{ width: "auto", minHeight: 36 }} value={lead.status}
                        aria-label="Đổi trạng thái" onChange={(e) => void changeStatus(lead, e.target.value)}>
                        {STATUSES.filter((s) => s !== "converted").map((s) => (
                          <option key={s} value={s}>{label(LEAD_STATUS_LABELS, s)}</option>
                        ))}
                      </select>
                    )}
                  </td>
                  <td><div className="row-gap">
                    <Button variant="ghost" size="sm" onClick={() => setEditing(lead)}>Sửa</Button>
                    {lead.status !== "converted" && (
                      <Button variant="secondary" size="sm" onClick={() => setConverting(lead)}>Chuyển đổi</Button>
                    )}
                  </div></td>
                </tr>
              ))}
            </DataTable>
            <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
          </>
        )}
      {editing !== undefined && (
        <LeadFormModal lead={editing} onClose={() => setEditing(undefined)} onSaved={() => { void reload(); }} />
      )}
      {converting && (
        <ConvertLeadModal lead={converting} onClose={() => setConverting(null)} onConverted={() => { void reload(); }} />
      )}
    </>
  );
}

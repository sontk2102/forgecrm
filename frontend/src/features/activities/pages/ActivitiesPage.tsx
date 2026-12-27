import { useState } from "react";
import { completeActivity, deleteActivity, listActivities } from "../api";
import type { Activity } from "../types";
import { ActivityFormModal } from "../components/ActivityFormModal";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { Button } from "../../../components/ui/Button";
import { Badge } from "../../../components/ui/Badge";
import { DataTable } from "../../../components/ui/DataTable";
import { Pagination } from "../../../components/ui/Pagination";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { formatDateTime } from "../../../lib/format";
import { ACTIVITY_TYPE_LABELS, label } from "../../../lib/labels";

export function ActivitiesPage() {
  const toast = useToast();
  const [type, setType] = useState(""); const [status, setStatus] = useState(""); const [mine, setMine] = useState(false);
  const [applied, setApplied] = useState({ type: "", status: "", mine: false });
  const [page, setPage] = useState(1);
  const [creating, setCreating] = useState(false);
  const { data, loading, error, reload } = useAsyncData(
    () => listActivities({ type: applied.type, status: applied.status, mine: applied.mine || undefined, page }),
    [applied, page]);
  const complete = async (a: Activity) => {
    try { await completeActivity(a.id); toast("Đã hoàn thành hoạt động"); await reload(); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  const remove = async (a: Activity) => {
    if (!window.confirm(`Xóa hoạt động "${a.subject}"?`)) return;
    try { await deleteActivity(a.id); toast("Đã xóa hoạt động"); await reload(); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  return (
    <>
      <PageHeader title="Hoạt động" subtitle="Công việc, cuộc gọi, cuộc họp và ghi chú."
        action={<Button onClick={() => setCreating(true)}>+ Thêm hoạt động</Button>} />
      <form className="toolbar" onSubmit={(e) => {
        e.preventDefault(); setApplied({ type, status, mine }); setPage(1);
      }}>
        <select className="input" value={type} onChange={(e) => setType(e.target.value)} aria-label="Lọc loại">
          <option value="">Mọi loại</option>
          {Object.entries(ACTIVITY_TYPE_LABELS).map(([v, l]) => <option key={v} value={v}>{l}</option>)}
        </select>
        <select className="input" value={status} onChange={(e) => setStatus(e.target.value)} aria-label="Lọc trạng thái">
          <option value="">Mọi trạng thái</option>
          <option value="open">Đang mở</option><option value="done">Đã xong</option>
        </select>
        <label className="row-gap">
          <input type="checkbox" checked={mine} onChange={(e) => setMine(e.target.checked)} /> Chỉ của tôi
        </label>
        <Button variant="secondary" type="submit">Lọc</Button>
      </form>
      {loading && !data ? <Loading /> : error && !data ? <ErrorState message={error} onRetry={reload} />
        : !data || data.data.length === 0 ? (
          <EmptyState title="Chưa có hoạt động nào" action={<Button onClick={() => setCreating(true)}>Thêm hoạt động</Button>} />
        ) : (
          <>
            <DataTable head={["Hoạt động", "Liên quan", "Phụ trách", "Hạn / Trạng thái", ""]}>
              {data.data.map((a) => (
                <tr key={a.id}>
                  <td><strong>{a.subject}</strong>
                    <div className="muted small">{label(ACTIVITY_TYPE_LABELS, a.type)}{a.body ? ` · ${a.body}` : ""}</div></td>
                  <td>{a.related_label || "—"}</td>
                  <td>{a.owner_name || "—"}</td>
                  <td>
                    <div>{a.due_at ? formatDateTime(a.due_at) : "—"}</div>
                    <Badge tone={a.status === "done" ? "success" : "info"}>
                      {a.status === "done" ? "Đã xong" : "Đang mở"}
                    </Badge>
                  </td>
                  <td><div className="row-gap">
                    {a.status !== "done" && (
                      <Button variant="secondary" size="sm" onClick={() => void complete(a)}>Hoàn thành</Button>
                    )}
                    <Button variant="ghost" size="sm" onClick={() => void remove(a)}>Xóa</Button>
                  </div></td>
                </tr>
              ))}
            </DataTable>
            <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
          </>
        )}
      {creating && <ActivityFormModal onClose={() => setCreating(false)} onSaved={() => { void reload(); }} />}
    </>
  );
}

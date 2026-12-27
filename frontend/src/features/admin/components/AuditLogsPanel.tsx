import { useState } from "react";
import { listAuditLogs } from "../api";
import { useAsyncData } from "../../../lib/useAsyncData";
import { DataTable } from "../../../components/ui/DataTable";
import { Pagination } from "../../../components/ui/Pagination";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { formatDateTime } from "../../../lib/format";

export function AuditLogsPanel() {
  const [page, setPage] = useState(1);
  const { data, loading, error, reload } = useAsyncData(() => listAuditLogs(page), [page]);
  if (loading && !data) return <Loading />;
  if (error && !data) return <ErrorState message={error} onRetry={reload} />;
  if (!data || data.data.length === 0) return <EmptyState title="Chưa có nhật ký kiểm toán" />;
  return (
    <>
      <DataTable head={["Người thực hiện", "Hành động", "Đối tượng", "Chi tiết", "Thời gian"]}>
        {data.data.map((log) => (
          <tr key={log.id}>
            <td>{log.actor_name || "Hệ thống"}</td>
            <td><strong>{log.action}</strong></td>
            <td>{log.entity_type || "—"}</td>
            <td>{log.detail || "—"}</td>
            <td>{formatDateTime(log.created_at)}</td>
          </tr>
        ))}
      </DataTable>
      <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
    </>
  );
}

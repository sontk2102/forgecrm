import { useState } from "react";
import { listOutbox } from "../api";
import { useAsyncData } from "../../../lib/useAsyncData";
import { Badge, toneFor } from "../../../components/ui/Badge";
import { DataTable } from "../../../components/ui/DataTable";
import { Pagination } from "../../../components/ui/Pagination";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { formatDateTime } from "../../../lib/format";

export function OutboxPanel() {
  const [page, setPage] = useState(1);
  const { data, loading, error, reload } = useAsyncData(() => listOutbox(page), [page]);
  if (loading && !data) return <Loading />;
  if (error && !data) return <ErrorState message={error} onRetry={reload} />;
  if (!data || data.data.length === 0) return <EmptyState title="Hộp thư sự kiện (outbox) đang trống" />;
  return (
    <>
      <p className="muted" style={{ marginBottom: 12 }}>
        Sự kiện ghi cùng giao dịch với dữ liệu nghiệp vụ, worker xử lý bất đồng bộ và thử lại khi lỗi.
      </p>
      <DataTable head={["Sự kiện", "Đối tượng", "Trạng thái", "Số lần thử", "Tạo lúc", "Xử lý lúc"]}>
        {data.data.map((ev) => (
          <tr key={ev.id}>
            <td><strong>{ev.event_type}</strong></td>
            <td>{ev.aggregate_type || "—"}</td>
            <td><Badge tone={toneFor(ev.status)}>{ev.status}</Badge></td>
            <td>{ev.attempts}</td>
            <td>{formatDateTime(ev.created_at)}</td>
            <td>{formatDateTime(ev.processed_at)}</td>
          </tr>
        ))}
      </DataTable>
      <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
    </>
  );
}

import { listTeam } from "../api";
import { useAsyncData } from "../../../lib/useAsyncData";
import { Badge } from "../../../components/ui/Badge";
import { DataTable } from "../../../components/ui/DataTable";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { ROLE_LABELS, label } from "../../../lib/labels";

export function TeamPanel() {
  const { data, loading, error, reload } = useAsyncData(listTeam, []);
  if (loading && !data) return <Loading />;
  if (error && !data) return <ErrorState message={error} onRetry={reload} />;
  if (!data || data.data.length === 0) return <EmptyState title="Chưa có thành viên nào" />;
  return (
    <DataTable head={["Thành viên", "Vai trò", "Khu vực", "Khách tiềm năng mở", "Cơ hội mở", "Phiếu mở"]}>
      {data.data.map((m) => (
        <tr key={m.id}>
          <td><strong>{m.full_name}</strong><div className="muted small">{m.email}</div></td>
          <td><Badge tone="info">{label(ROLE_LABELS, m.role)}</Badge></td>
          <td>{m.territory || "—"}</td>
          <td>{m.open_leads}</td><td>{m.open_deals}</td><td>{m.open_tickets}</td>
        </tr>
      ))}
    </DataTable>
  );
}

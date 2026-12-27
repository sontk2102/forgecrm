import { Badge, toneFor } from "../../../components/ui/Badge";
import { DataTable } from "../../../components/ui/DataTable";
import type { ImportJob } from "../types";

const ROW_LABELS: Record<string, string> = {
  success: "Thành công", duplicate: "Trùng lặp", error: "Lỗi",
};
export function ImportReport({ job }: { job: ImportJob }) {
  return (
    <section className="card">
      <h3>Báo cáo nhập {job.filename ? `· ${job.filename}` : ""}</h3>
      <p className="muted" style={{ marginBottom: 12 }}>
        Tổng {job.total_rows} dòng · thành công {job.success_rows} · trùng {job.duplicate_rows} · lỗi {job.error_rows}
      </p>
      {(job.rows ?? []).length === 0 ? <p className="muted">Không có chi tiết từng dòng.</p> : (
        <DataTable head={["Dòng", "Kết quả", "Thông báo"]}>
          {(job.rows ?? []).map((row) => (
            <tr key={row.row_number}>
              <td>{row.row_number}</td>
              <td><Badge tone={toneFor(row.status)}>{ROW_LABELS[row.status] ?? row.status}</Badge></td>
              <td>{row.message || "—"}</td>
            </tr>
          ))}
        </DataTable>
      )}
    </section>
  );
}

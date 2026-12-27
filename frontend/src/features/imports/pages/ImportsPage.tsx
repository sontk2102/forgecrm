import { useState, type ChangeEvent, type FormEvent } from "react";
import { getImport, importContacts, listImports } from "../api";
import type { ImportJob } from "../types";
import { ImportReport } from "../components/ImportReport";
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

const SAMPLE = "first_name,last_name,email,phone,company_name,title\nAn,Nguyen,an@example.vn,0901234567,Cong ty ABC,Giam doc";
export function ImportsPage() {
  const toast = useToast();
  const [filename, setFilename] = useState("contacts.csv");
  const [csv, setCsv] = useState(SAMPLE);
  const [saving, setSaving] = useState(false);
  const [report, setReport] = useState<ImportJob | null>(null);
  const [page, setPage] = useState(1);
  const jobs = useAsyncData(() => listImports(page), [page]);
  const onFile = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setFilename(file.name);
    setCsv(await file.text());
  };
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    try {
      const job = await importContacts(filename, csv);
      toast(`Đã nhập xong: ${job.success_rows}/${job.total_rows} dòng thành công`);
      setReport(await getImport(job.id).catch(() => job));
      await jobs.reload();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  const viewJob = async (job: ImportJob) => {
    try { setReport(await getImport(job.id)); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  return (
    <>
      <PageHeader title="Nhập dữ liệu" subtitle="Nhập liên hệ từ CSV, dòng trùng email/điện thoại sẽ được báo cáo riêng." />
      <div className="dashboard-grid">
        <form className="card stack" onSubmit={submit}>
          <h3>Nhập liên hệ từ CSV</h3>
          <p className="muted small">
            Cột bắt buộc theo thứ tự tiêu đề: first_name,last_name,email,phone,company_name,title
          </p>
          <label className="field">
            <span className="field-label">Chọn file CSV</span>
            <input className="input" type="file" accept=".csv,text/csv" onChange={(e) => void onFile(e)} />
          </label>
          <label className="field">
            <span className="field-label">Hoặc dán nội dung CSV</span>
            <textarea className="input textarea csv-area" value={csv}
              onChange={(e) => setCsv(e.target.value)} required />
          </label>
          <div><Button type="submit" disabled={saving}>{saving ? "Đang nhập…" : "Bắt đầu nhập"}</Button></div>
        </form>
        <div className="stack">
          {report && <ImportReport job={report} />}
          <section>
            <h3>Lịch sử nhập</h3>
            {jobs.loading && !jobs.data ? <Loading />
              : jobs.error && !jobs.data ? <ErrorState message={jobs.error} onRetry={jobs.reload} />
              : !jobs.data || jobs.data.data.length === 0 ? <EmptyState title="Chưa có lần nhập nào" />
              : (
                <>
                  <DataTable head={["File", "Kết quả", "Thời gian", ""]}>
                    {jobs.data.data.map((job) => (
                      <tr key={job.id}>
                        <td><strong>{job.filename || "contacts.csv"}</strong>
                          <div><Badge tone="info">{job.status}</Badge></div></td>
                        <td>{job.success_rows} thành công · {job.duplicate_rows} trùng · {job.error_rows} lỗi</td>
                        <td>{formatDateTime(job.created_at)}</td>
                        <td><Button variant="ghost" size="sm" onClick={() => void viewJob(job)}>Xem báo cáo</Button></td>
                      </tr>
                    ))}
                  </DataTable>
                  <Pagination page={page} pageSize={jobs.data.meta.page_size}
                    total={jobs.data.meta.total} onChange={setPage} />
                </>
              )}
          </section>
        </div>
      </div>
    </>
  );
}

import { useState } from "react";
import { listCompanies, deleteCompany } from "../api";
import type { Company } from "../types";
import { CompanyFormModal } from "../components/CompanyFormModal";
import { CompanyDrawer } from "../components/CompanyDrawer";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { Button } from "../../../components/ui/Button";
import { DataTable } from "../../../components/ui/DataTable";
import { Pagination } from "../../../components/ui/Pagination";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";

export function CompaniesPage() {
  const toast = useToast();
  const [q, setQ] = useState(""); const [applied, setApplied] = useState("");
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<Company | null | undefined>(undefined);
  const [selected, setSelected] = useState<Company | null>(null);
  const { data, loading, error, reload } = useAsyncData(() => listCompanies(applied, page), [applied, page]);
  const remove = async (c: Company) => {
    if (!window.confirm(`Xóa công ty ${c.name}?`)) return;
    try { await deleteCompany(c.id); toast("Đã xóa công ty"); setSelected(null); await reload(); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  return (
    <>
      <PageHeader title="Công ty" subtitle="Khách hàng doanh nghiệp và đối tác."
        action={<Button onClick={() => setEditing(null)}>+ Thêm công ty</Button>} />
      <form className="toolbar" onSubmit={(e) => { e.preventDefault(); setApplied(q.trim()); setPage(1); }}>
        <input className="input" placeholder="Tìm theo tên công ty, ngành nghề…" value={q}
          onChange={(e) => setQ(e.target.value)} aria-label="Tìm công ty" />
        <Button variant="secondary" type="submit">Tìm</Button>
      </form>
      {loading && !data ? <Loading /> : error && !data ? <ErrorState message={error} onRetry={reload} />
        : !data || data.data.length === 0 ? (
          <EmptyState title="Chưa có công ty nào" action={<Button onClick={() => setEditing(null)}>Thêm công ty</Button>} />
        ) : (
          <>
            <DataTable head={["Công ty", "Ngành / Thành phố", "Liên hệ", "Cơ hội", "Phụ trách", ""]}>
              {data.data.map((c) => (
                <tr key={c.id} className="clickable" onClick={() => setSelected(c)}>
                  <td><strong>{c.name}</strong><div className="muted small">{c.website || c.email || ""}</div></td>
                  <td>{c.industry || "—"}<div className="muted small">{c.city || ""}</div></td>
                  <td>{c.contact_count}</td><td>{c.deal_count}</td>
                  <td>{c.owner_name || "—"}</td>
                  <td><div className="row-gap" onClick={(e) => e.stopPropagation()}>
                    <Button variant="ghost" size="sm" onClick={() => setEditing(c)}>Sửa</Button>
                    <Button variant="ghost" size="sm" onClick={() => void remove(c)}>Xóa</Button>
                  </div></td>
                </tr>
              ))}
            </DataTable>
            <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
          </>
        )}
      {editing !== undefined && (
        <CompanyFormModal company={editing} onClose={() => setEditing(undefined)} onSaved={() => { void reload(); }} />
      )}
      {selected && (
        <CompanyDrawer company={selected} onClose={() => setSelected(null)}
          onEdit={(c) => { setSelected(null); setEditing(c); }} />
      )}
    </>
  );
}

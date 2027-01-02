import { useState } from "react";
import { listContacts, deleteContact } from "../api";
import type { Contact } from "../types";
import { ContactFormModal } from "../components/ContactFormModal";
import { ContactDrawer } from "../components/ContactDrawer";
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
import { fullName } from "../../../lib/format";

export function ContactsPage() {
  const toast = useToast();
  const [q, setQ] = useState(""); const [tag, setTag] = useState("");
  const [applied, setApplied] = useState({ q: "", tag: "" });
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<Contact | null | undefined>(undefined);
  const [selected, setSelected] = useState<Contact | null>(null);
  const { data, loading, error, reload } = useAsyncData(
    () => listContacts({ q: applied.q, tag: applied.tag, page }), [applied, page]);
  const apply = () => { setApplied({ q: q.trim(), tag: tag.trim() }); setPage(1); };
  const remove = async (c: Contact) => {
    if (!window.confirm(`Xóa liên hệ ${fullName(c.first_name, c.last_name)}?`)) return;
    try { await deleteContact(c.id); toast("Đã xóa liên hệ"); setSelected(null); await reload(); }
    catch (err) { toast(errorMessage(err), "error"); }
  };
  return (
    <>
      <PageHeader title="Liên hệ" subtitle="Danh bạ khách hàng của tenant."
        action={<Button onClick={() => setEditing(null)}>+ Thêm liên hệ</Button>} />
      <form className="toolbar" onSubmit={(e) => { e.preventDefault(); apply(); }}>
        <input className="input" placeholder="Tìm theo tên, email, điện thoại…" value={q}
          onChange={(e) => setQ(e.target.value)} aria-label="Tìm liên hệ" />
        <input className="input" placeholder="Lọc theo thẻ" value={tag}
          onChange={(e) => setTag(e.target.value)} aria-label="Lọc theo thẻ" style={{ maxWidth: 200 }} />
        <Button variant="secondary" type="submit">Lọc</Button>
      </form>
      {loading && !data ? <Loading /> : error && !data ? <ErrorState message={error} onRetry={reload} />
        : !data || data.data.length === 0 ? (
          <EmptyState title="Chưa có liên hệ nào" hint="Thêm liên hệ mới hoặc nhập từ CSV ở mục Nhập dữ liệu."
            action={<Button onClick={() => setEditing(null)}>Thêm liên hệ</Button>} />
        ) : (
          <>
            <DataTable head={["Họ tên", "Email / Điện thoại", "Công ty", "Phụ trách", "Thẻ", ""]}>
              {data.data.map((c) => (
                <tr key={c.id} className="clickable" onClick={() => setSelected(c)}>
                  <td><strong>{fullName(c.first_name, c.last_name)}</strong>
                    {c.title && <div className="muted small">{c.title}</div>}</td>
                  <td>{c.email}<div className="muted small">{c.phone || ""}</div></td>
                  <td>{c.company_name || "—"}</td>
                  <td>{c.owner_name || "—"}</td>
                  <td><span className="tag-list">{(c.tags ?? []).map((t) => <Badge key={t} tone="info">{t}</Badge>)}</span></td>
                  <td>
                    <div className="row-gap" onClick={(e) => e.stopPropagation()}>
                      <Button variant="ghost" size="sm" onClick={() => setEditing(c)}>Sửa</Button>
                      <Button variant="ghost" size="sm" onClick={() => void remove(c)}>Xóa</Button>
                    </div>
                  </td>
                </tr>
              ))}
            </DataTable>
            <Pagination page={page} pageSize={data.meta.page_size} total={data.meta.total} onChange={setPage} />
          </>
        )}
      {editing !== undefined && (
        <ContactFormModal contact={editing} onClose={() => setEditing(undefined)}
          onSaved={() => { void reload(); }} />
      )}
      {selected && (
        <ContactDrawer contact={selected} onClose={() => setSelected(null)}
          onEdit={(c) => { setSelected(null); setEditing(c); }} />
      )}
    </>
  );
}

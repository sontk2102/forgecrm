import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { createCompany, updateCompany } from "../api";
import type { Company } from "../types";

interface Props { company: Company | null; onClose: () => void; onSaved: () => void }
export function CompanyFormModal({ company, onClose, onSaved }: Props) {
  const toast = useToast();
  const [form, setForm] = useState({
    name: company?.name ?? "", industry: company?.industry ?? "", website: company?.website ?? "",
    phone: company?.phone ?? "", email: company?.email ?? "",
    address: company?.address ?? "", city: company?.city ?? "",
  });
  const [saving, setSaving] = useState(false);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    try {
      if (company) { await updateCompany(company.id, form); toast("Đã cập nhật công ty"); }
      else { await createCompany(form); toast("Đã tạo công ty mới"); }
      onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title={company ? "Sửa công ty" : "Thêm công ty"} onClose={onClose} wide>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Tên công ty"><TextInput required value={form.name} onChange={set("name")} /></Field>
          <Field label="Ngành nghề"><TextInput value={form.industry} onChange={set("industry")} /></Field>
          <Field label="Website"><TextInput value={form.website} onChange={set("website")} placeholder="https://…" /></Field>
          <Field label="Email"><TextInput type="email" value={form.email} onChange={set("email")} /></Field>
          <Field label="Điện thoại"><TextInput value={form.phone} onChange={set("phone")} /></Field>
          <Field label="Thành phố"><TextInput value={form.city} onChange={set("city")} /></Field>
          <div className="span-2">
            <Field label="Địa chỉ"><TextInput value={form.address} onChange={set("address")} /></Field>
          </div>
        </div>
        <FormActions onCancel={onClose} submitLabel={company ? "Lưu thay đổi" : "Tạo công ty"} saving={saving} />
      </form>
    </Modal>
  );
}

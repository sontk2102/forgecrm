import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, Select, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { createLead, updateLead } from "../api";
import { ASSIGNMENT_STRATEGIES, type Lead } from "../types";

interface Props { lead: Lead | null; onClose: () => void; onSaved: () => void }
export function LeadFormModal({ lead, onClose, onSaved }: Props) {
  const toast = useToast();
  const [form, setForm] = useState({
    first_name: lead?.first_name ?? "", last_name: lead?.last_name ?? "",
    email: lead?.email ?? "", phone: lead?.phone ?? "",
    company_name: lead?.company_name ?? "", source: lead?.source ?? "",
    territory: lead?.territory ?? "", assignment_strategy: "",
  });
  const [saving, setSaving] = useState(false);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    const body = { ...form, assignment_strategy: form.assignment_strategy || undefined };
    try {
      if (lead) { await updateLead(lead.id, body); toast("Đã cập nhật khách tiềm năng"); }
      else { const created = await createLead(body); toast(`Đã tạo và giao cho ${created.assigned_name || "nhân viên phụ trách"}`); }
      onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title={lead ? "Sửa khách tiềm năng" : "Thêm khách tiềm năng"} onClose={onClose} wide>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Họ"><TextInput required value={form.first_name} onChange={set("first_name")} /></Field>
          <Field label="Tên"><TextInput required value={form.last_name} onChange={set("last_name")} /></Field>
          <Field label="Email"><TextInput type="email" required value={form.email} onChange={set("email")} /></Field>
          <Field label="Số điện thoại"><TextInput value={form.phone} onChange={set("phone")} /></Field>
          <Field label="Công ty"><TextInput value={form.company_name} onChange={set("company_name")} /></Field>
          <Field label="Nguồn"><TextInput value={form.source} onChange={set("source")} placeholder="website, quảng cáo, sự kiện…" /></Field>
          <Field label="Khu vực (territory)"><TextInput value={form.territory} onChange={set("territory")} placeholder="Hà Nội, TP.HCM…" /></Field>
          {!lead && (
            <Field label="Cách phân công" hint="Để trống sẽ dùng cài đặt mặc định của tenant">
              <Select value={form.assignment_strategy} onChange={set("assignment_strategy")}>
                <option value="">Mặc định của tenant</option>
                {ASSIGNMENT_STRATEGIES.map((s) => <option key={s.value} value={s.value}>{s.label}</option>)}
              </Select>
            </Field>
          )}
        </div>
        <FormActions onCancel={onClose} submitLabel={lead ? "Lưu thay đổi" : "Tạo khách tiềm năng"} saving={saving} />
      </form>
    </Modal>
  );
}

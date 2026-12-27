import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, Select, TextArea, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { PRIORITY_LABELS, label } from "../../../lib/labels";
import { createTicket, updateTicket } from "../api";
import type { Ticket } from "../types";

interface Props { ticket: Ticket | null; onClose: () => void; onSaved: () => void }
export function TicketFormModal({ ticket, onClose, onSaved }: Props) {
  const toast = useToast();
  const [form, setForm] = useState({
    subject: ticket?.subject ?? "", description: ticket?.description ?? "",
    contact_id: ticket?.contact_id ?? "", priority: ticket?.priority ?? "medium",
  });
  const [saving, setSaving] = useState(false);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    const body = { ...form, contact_id: form.contact_id.trim() || undefined };
    try {
      if (ticket) { await updateTicket(ticket.id, body); toast("Đã cập nhật phiếu hỗ trợ"); }
      else { await createTicket(body); toast("Đã tạo phiếu hỗ trợ mới"); }
      onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title={ticket ? "Sửa phiếu hỗ trợ" : "Tạo phiếu hỗ trợ"} onClose={onClose}>
      <form onSubmit={submit} className="stack">
        <Field label="Tiêu đề"><TextInput required value={form.subject} onChange={set("subject")} /></Field>
        <Field label="Mô tả"><TextArea value={form.description} onChange={set("description")} /></Field>
        <div className="form-grid">
          <Field label="Mức ưu tiên">
            <Select value={form.priority} onChange={set("priority")}>
              {["low", "medium", "high", "urgent"].map((p) => (
                <option key={p} value={p}>{label(PRIORITY_LABELS, p)}</option>
              ))}
            </Select>
          </Field>
          <Field label="Mã liên hệ (contact_id)">
            <TextInput value={form.contact_id} onChange={set("contact_id")} />
          </Field>
        </div>
        <p className="muted small">Hạn SLA được hệ thống tự tính theo mức ưu tiên.</p>
        <FormActions onCancel={onClose} submitLabel={ticket ? "Lưu thay đổi" : "Tạo phiếu"} saving={saving} />
      </form>
    </Modal>
  );
}

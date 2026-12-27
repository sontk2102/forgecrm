import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, Select, TextArea, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { createActivity } from "../api";

interface Props { onClose: () => void; onSaved: () => void }
export function ActivityFormModal({ onClose, onSaved }: Props) {
  const toast = useToast();
  const [form, setForm] = useState({
    type: "task", subject: "", body: "", related_type: "none", related_id: "", due_at: "",
  });
  const [saving, setSaving] = useState(false);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    try {
      await createActivity({
        type: form.type, subject: form.subject.trim(), body: form.body.trim(),
        related_type: form.related_type,
        related_id: form.related_type === "none" ? undefined : form.related_id.trim() || undefined,
        due_at: form.due_at ? new Date(form.due_at).toISOString() : undefined,
      });
      toast("Đã tạo hoạt động mới"); onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title="Thêm hoạt động" onClose={onClose}>
      <form onSubmit={submit} className="stack">
        <div className="form-grid">
          <Field label="Loại">
            <Select value={form.type} onChange={set("type")}>
              <option value="task">Công việc</option><option value="call">Cuộc gọi</option>
              <option value="meeting">Cuộc họp</option><option value="note">Ghi chú</option>
              <option value="email">Email</option>
            </Select>
          </Field>
          <Field label="Hạn xử lý">
            <TextInput type="datetime-local" value={form.due_at} onChange={set("due_at")} />
          </Field>
          <Field label="Liên quan đến">
            <Select value={form.related_type} onChange={set("related_type")}>
              <option value="none">Không gắn</option><option value="contact">Liên hệ</option>
              <option value="company">Công ty</option><option value="lead">Khách tiềm năng</option>
              <option value="deal">Cơ hội</option><option value="ticket">Phiếu hỗ trợ</option>
            </Select>
          </Field>
          <Field label="Mã bản ghi liên quan">
            <TextInput value={form.related_id} onChange={set("related_id")} disabled={form.related_type === "none"} />
          </Field>
        </div>
        <Field label="Tiêu đề"><TextInput required value={form.subject} onChange={set("subject")} /></Field>
        <Field label="Nội dung"><TextArea value={form.body} onChange={set("body")} /></Field>
        <FormActions onCancel={onClose} submitLabel="Tạo hoạt động" saving={saving} />
      </form>
    </Modal>
  );
}

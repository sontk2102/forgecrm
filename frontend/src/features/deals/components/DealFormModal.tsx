import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, Select, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { toDateInput } from "../../../lib/format";
import { STAGE_LABELS, label } from "../../../lib/labels";
import { createDeal, updateDeal } from "../api";
import { DEAL_STAGES, type Deal } from "../types";

interface Props { deal: Deal | null; onClose: () => void; onSaved: () => void }
export function DealFormModal({ deal, onClose, onSaved }: Props) {
  const toast = useToast();
  const [form, setForm] = useState({
    title: deal?.title ?? "", company_id: deal?.company_id ?? "", contact_id: deal?.contact_id ?? "",
    stage: deal?.stage ?? "new", value: String(deal?.value ?? 50000000),
    probability: String(deal?.probability ?? 20),
    expected_close_date: toDateInput(deal?.expected_close_date),
  });
  const [saving, setSaving] = useState(false);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    const body = {
      title: form.title.trim(),
      company_id: form.company_id.trim() || undefined,
      contact_id: form.contact_id.trim() || undefined,
      stage: form.stage, value: Number(form.value) || 0,
      probability: Math.min(100, Math.max(0, Number(form.probability) || 0)),
      expected_close_date: form.expected_close_date || undefined,
    };
    try {
      if (deal) { await updateDeal(deal.id, body); toast("Đã cập nhật cơ hội"); }
      else { await createDeal(body); toast("Đã tạo cơ hội mới"); }
      onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title={deal ? "Sửa cơ hội bán hàng" : "Thêm cơ hội bán hàng"} onClose={onClose} wide>
      <form onSubmit={submit}>
        <div className="form-grid">
          <div className="span-2"><Field label="Tiêu đề cơ hội">
            <TextInput required value={form.title} onChange={set("title")} /></Field></div>
          <Field label="Giá trị, VNĐ">
            <TextInput type="number" min="0" step="1000000" required value={form.value} onChange={set("value")} /></Field>
          <Field label="Xác suất thắng, %">
            <TextInput type="number" min="0" max="100" value={form.probability} onChange={set("probability")} /></Field>
          <Field label="Giai đoạn">
            <Select value={form.stage} onChange={set("stage")}>
              {DEAL_STAGES.map((s) => <option key={s} value={s}>{label(STAGE_LABELS, s)}</option>)}
            </Select>
          </Field>
          <Field label="Ngày dự kiến chốt">
            <TextInput type="date" value={form.expected_close_date} onChange={set("expected_close_date")} /></Field>
          <Field label="Mã công ty (company_id)"><TextInput value={form.company_id} onChange={set("company_id")} /></Field>
          <Field label="Mã liên hệ (contact_id)"><TextInput value={form.contact_id} onChange={set("contact_id")} /></Field>
        </div>
        <FormActions onCancel={onClose} submitLabel={deal ? "Lưu thay đổi" : "Tạo cơ hội"} saving={saving} />
      </form>
    </Modal>
  );
}

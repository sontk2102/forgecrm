import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { fullName } from "../../../lib/format";
import { convertLead } from "../api";
import type { Lead } from "../types";

interface Props { lead: Lead; onClose: () => void; onConverted: () => void }
export function ConvertLeadModal({ lead, onClose, onConverted }: Props) {
  const toast = useToast();
  const [title, setTitle] = useState(`Cơ hội từ ${lead.company_name || fullName(lead.first_name, lead.last_name)}`);
  const [value, setValue] = useState("50000000");
  const [saving, setSaving] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    try {
      await convertLead(lead.id, title.trim(), Number(value) || 0);
      toast("Đã chuyển đổi thành liên hệ, công ty và cơ hội bán hàng");
      onConverted(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title="Chuyển đổi khách tiềm năng" onClose={onClose}>
      <p className="muted" style={{ marginBottom: 14 }}>
        Hệ thống sẽ tạo liên hệ, công ty (nếu có) và một cơ hội bán hàng cho{" "}
        <strong>{fullName(lead.first_name, lead.last_name)}</strong>.
      </p>
      <form onSubmit={submit} className="stack">
        <Field label="Tiêu đề cơ hội (deal_title)">
          <TextInput required value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field label="Giá trị cơ hội, VNĐ (deal_value)">
          <TextInput type="number" min="0" step="1000000" required value={value}
            onChange={(e) => setValue(e.target.value)} />
        </Field>
        <FormActions onCancel={onClose} submitLabel="Chuyển đổi ngay" saving={saving} />
      </form>
    </Modal>
  );
}

import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, Select, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { createRule, updateRule } from "../api";
import { ACTIONS, TRIGGERS, type AutomationRule } from "../types";

interface Props { rule: AutomationRule | null; onClose: () => void; onSaved: () => void }
export function RuleFormModal({ rule, onClose, onSaved }: Props) {
  const toast = useToast();
  const initialAction = ACTIONS.find((a) => a.value === rule?.action_type) ?? ACTIONS[0];
  const [form, setForm] = useState({
    name: rule?.name ?? "", trigger: rule?.trigger ?? "lead_created",
    condition_field: rule?.condition_field ?? "source",
    condition_operator: rule?.condition_operator ?? "eq",
    condition_value: rule?.condition_value ?? "",
    action_type: rule?.action_type ?? "create_task",
    action_value: String(rule?.action_config?.[initialAction.configKey] ?? ""),
    enabled: rule?.enabled ?? true,
  });
  const [saving, setSaving] = useState(false);
  const action = ACTIONS.find((a) => a.value === form.action_type) ?? ACTIONS[0];
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    const body = {
      name: form.name.trim(), trigger: form.trigger,
      condition_field: form.condition_field.trim(),
      condition_operator: form.condition_operator,
      condition_value: form.condition_value.trim(),
      action_type: form.action_type,
      action_config: { [action.configKey]: form.action_value.trim() },
      enabled: form.enabled,
    };
    try {
      if (rule) { await updateRule(rule.id, body); toast("Đã cập nhật quy tắc"); }
      else { await createRule(body); toast("Đã tạo quy tắc tự động hóa"); }
      onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title={rule ? "Sửa quy tắc tự động hóa" : "Tạo quy tắc tự động hóa"} onClose={onClose} wide>
      <form onSubmit={submit} className="stack">
        <Field label="Tên quy tắc"><TextInput required value={form.name}
          onChange={(e) => setForm({ ...form, name: e.target.value })} /></Field>
        <div className="form-grid">
          <Field label="Sự kiện kích hoạt (trigger)">
            <Select value={form.trigger} onChange={(e) => setForm({ ...form, trigger: e.target.value })}>
              {TRIGGERS.map((t) => <option key={t.value} value={t.value}>{t.label}</option>)}
            </Select>
          </Field>
          <Field label="Hành động (action)">
            <Select value={form.action_type} onChange={(e) => setForm({ ...form, action_type: e.target.value })}>
              {ACTIONS.map((a) => <option key={a.value} value={a.value}>{a.label}</option>)}
            </Select>
          </Field>
          <Field label="Trường điều kiện" hint="Ví dụ: source, score, stage, priority">
            <TextInput required value={form.condition_field}
              onChange={(e) => setForm({ ...form, condition_field: e.target.value })} />
          </Field>
          <Field label="Toán tử">
            <Select value={form.condition_operator}
              onChange={(e) => setForm({ ...form, condition_operator: e.target.value })}>
              <option value="eq">Bằng (eq)</option>
              <option value="contains">Chứa (contains)</option>
              <option value="gte">Lớn hơn hoặc bằng (gte)</option>
            </Select>
          </Field>
          <Field label="Giá trị điều kiện">
            <TextInput value={form.condition_value}
              onChange={(e) => setForm({ ...form, condition_value: e.target.value })} />
          </Field>
          <Field label={action.configLabel}>
            <TextInput value={form.action_value}
              onChange={(e) => setForm({ ...form, action_value: e.target.value })} />
          </Field>
        </div>
        <label className="row-gap">
          <input type="checkbox" checked={form.enabled}
            onChange={(e) => setForm({ ...form, enabled: e.target.checked })} />
          Bật quy tắc ngay
        </label>
        <FormActions onCancel={onClose} submitLabel={rule ? "Lưu thay đổi" : "Tạo quy tắc"} saving={saving} />
      </form>
    </Modal>
  );
}

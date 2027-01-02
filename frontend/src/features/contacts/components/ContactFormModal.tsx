import { useState, type FormEvent } from "react";
import { Modal } from "../../../components/ui/Modal";
import { Field, FormActions, TextInput } from "../../../components/ui/FormField";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { createContact, updateContact } from "../api";
import type { Contact } from "../types";
import { CustomFieldsEditor, objectToPairs, pairsToObject, type KvPair } from "./CustomFieldsEditor";

interface Props { contact: Contact | null; onClose: () => void; onSaved: () => void }
export function ContactFormModal({ contact, onClose, onSaved }: Props) {
  const toast = useToast();
  const [form, setForm] = useState({
    first_name: contact?.first_name ?? "", last_name: contact?.last_name ?? "",
    email: contact?.email ?? "", phone: contact?.phone ?? "",
    title: contact?.title ?? "", source: contact?.source ?? "",
    company_id: contact?.company_id ?? "", tags: (contact?.tags ?? []).join(", "),
  });
  const [pairs, setPairs] = useState<KvPair[]>(objectToPairs(contact?.custom_fields));
  const [saving, setSaving] = useState(false);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    const body = {
      first_name: form.first_name.trim(), last_name: form.last_name.trim(),
      email: form.email.trim(), phone: form.phone.trim(), title: form.title.trim(),
      source: form.source.trim(), company_id: form.company_id.trim() || undefined,
      tags: form.tags.split(",").map((t) => t.trim()).filter(Boolean),
      custom_fields: pairsToObject(pairs),
    };
    try {
      if (contact) { await updateContact(contact.id, body); toast("Đã cập nhật liên hệ"); }
      else { await createContact(body); toast("Đã tạo liên hệ mới"); }
      onSaved(); onClose();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <Modal title={contact ? "Sửa liên hệ" : "Thêm liên hệ"} onClose={onClose} wide>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Họ"><TextInput required value={form.first_name} onChange={set("first_name")} /></Field>
          <Field label="Tên"><TextInput required value={form.last_name} onChange={set("last_name")} /></Field>
          <Field label="Email"><TextInput type="email" required value={form.email} onChange={set("email")} /></Field>
          <Field label="Số điện thoại"><TextInput value={form.phone} onChange={set("phone")} /></Field>
          <Field label="Chức danh"><TextInput value={form.title} onChange={set("title")} /></Field>
          <Field label="Nguồn"><TextInput value={form.source} onChange={set("source")} placeholder="website, giới thiệu…" /></Field>
          <Field label="Mã công ty (company_id)" hint="Để trống nếu chưa gắn công ty">
            <TextInput value={form.company_id} onChange={set("company_id")} />
          </Field>
          <Field label="Thẻ (tags)" hint="Ngăn cách bằng dấu phẩy">
            <TextInput value={form.tags} onChange={set("tags")} placeholder="vip, doanh nghiệp" />
          </Field>
          <div className="span-2"><CustomFieldsEditor pairs={pairs} onChange={setPairs} /></div>
        </div>
        <FormActions onCancel={onClose} submitLabel={contact ? "Lưu thay đổi" : "Tạo liên hệ"} saving={saving} />
      </form>
    </Modal>
  );
}

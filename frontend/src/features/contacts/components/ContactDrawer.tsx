import { useState, type FormEvent } from "react";
import { Drawer } from "../../../components/ui/Drawer";
import { Badge } from "../../../components/ui/Badge";
import { Button } from "../../../components/ui/Button";
import { Field, Select, TextArea, TextInput } from "../../../components/ui/FormField";
import { Loading } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { useAsyncData } from "../../../lib/useAsyncData";
import { errorMessage } from "../../../lib/apiClient";
import { formatDate, formatDateTime, fullName } from "../../../lib/format";
import { ACTIVITY_TYPE_LABELS, label } from "../../../lib/labels";
import { createActivity, listActivities } from "../../activities/api";
import type { Contact } from "../types";

interface Props { contact: Contact; onClose: () => void; onEdit: (c: Contact) => void }
export function ContactDrawer({ contact, onClose, onEdit }: Props) {
  const toast = useToast();
  const timeline = useAsyncData(
    () => listActivities({ related_type: "contact", related_id: contact.id, page: 1 }), [contact.id]);
  const [kind, setKind] = useState("note");
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [dueAt, setDueAt] = useState("");
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    try {
      await createActivity({
        type: kind, subject: subject.trim(), body: body.trim(),
        related_type: "contact", related_id: contact.id,
        due_at: dueAt ? new Date(dueAt).toISOString() : undefined,
      });
      toast(kind === "task" ? "Đã tạo công việc" : "Đã thêm ghi chú");
      setSubject(""); setBody(""); setDueAt("");
      await timeline.reload();
    } catch (err) { toast(errorMessage(err), "error"); }
  };
  const custom = Object.entries(contact.custom_fields ?? {});
  return (
    <Drawer title={fullName(contact.first_name, contact.last_name)}
      subtitle={contact.title || contact.email} onClose={onClose}>
      <dl className="detail-grid">
        <dt>Email</dt><dd>{contact.email}</dd>
        <dt>Điện thoại</dt><dd>{contact.phone || "—"}</dd>
        <dt>Công ty</dt><dd>{contact.company_name || "—"}</dd>
        <dt>Phụ trách</dt><dd>{contact.owner_name || "—"}</dd>
        <dt>Nguồn</dt><dd>{contact.source || "—"}</dd>
        <dt>Ngày tạo</dt><dd>{formatDate(contact.created_at)}</dd>
        <dt>Thẻ</dt>
        <dd><span className="tag-list">{(contact.tags ?? []).map((t) => <Badge key={t} tone="info">{t}</Badge>)}</span></dd>
        {custom.map(([k, v]) => (<div key={k} style={{ display: "contents" }}><dt>{k}</dt><dd>{String(v)}</dd></div>))}
      </dl>
      <div><Button variant="secondary" size="sm" onClick={() => onEdit(contact)}>Sửa liên hệ</Button></div>
      <section>
        <h3>Thêm ghi chú / công việc</h3>
        <form className="stack" onSubmit={submit}>
          <div className="form-grid">
            <Field label="Loại">
              <Select value={kind} onChange={(e) => setKind(e.target.value)}>
                <option value="note">Ghi chú</option><option value="task">Công việc</option>
                <option value="call">Cuộc gọi</option><option value="meeting">Cuộc họp</option>
              </Select>
            </Field>
            <Field label="Hạn xử lý"><TextInput type="datetime-local" value={dueAt} onChange={(e) => setDueAt(e.target.value)} /></Field>
          </div>
          <Field label="Tiêu đề"><TextInput required value={subject} onChange={(e) => setSubject(e.target.value)} /></Field>
          <Field label="Nội dung"><TextArea value={body} onChange={(e) => setBody(e.target.value)} /></Field>
          <div><Button type="submit" size="sm">Thêm vào dòng thời gian</Button></div>
        </form>
      </section>
      <section>
        <h3>Dòng thời gian hoạt động</h3>
        {timeline.loading ? <Loading /> : timeline.error ? <p className="form-error">{timeline.error}</p>
          : (timeline.data?.data.length ?? 0) === 0 ? <p className="muted">Chưa có hoạt động nào.</p> : (
            <ul className="timeline">
              {timeline.data!.data.map((a) => (
                <li key={a.id}>
                  <strong>{a.subject}</strong>{" "}
                  <Badge tone={a.status === "done" ? "success" : "info"}>{a.status === "done" ? "Đã xong" : "Đang mở"}</Badge>
                  <div className="muted small">
                    {label(ACTIVITY_TYPE_LABELS, a.type)} · {a.owner_name || "—"} · {formatDateTime(a.created_at)}
                    {a.due_at ? ` · hạn ${formatDateTime(a.due_at)}` : ""}
                  </div>
                  {a.body && <p>{a.body}</p>}
                </li>
              ))}
            </ul>
          )}
      </section>
    </Drawer>
  );
}

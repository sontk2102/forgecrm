import { useEffect, useState, type FormEvent } from "react";
import { getSettings, updateSettings } from "../api";
import { ASSIGNMENT_STRATEGIES } from "../../leads/types";
import { useAsyncData } from "../../../lib/useAsyncData";
import { Button } from "../../../components/ui/Button";
import { Field, Select } from "../../../components/ui/FormField";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";

export function SettingsPanel({ canEdit }: { canEdit: boolean }) {
  const toast = useToast();
  const { data, loading, error, reload } = useAsyncData(getSettings, []);
  const [strategy, setStrategy] = useState("");
  const [saving, setSaving] = useState(false);
  useEffect(() => { if (data) setStrategy(data.assignment_strategy); }, [data]);
  if (loading && !data) return <Loading />;
  if (error && !data) return <ErrorState message={error} onRetry={reload} />;
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true);
    try {
      await updateSettings(strategy);
      toast("Đã cập nhật cách phân công mặc định");
      await reload();
    } catch (err) { toast(errorMessage(err), "error"); }
    finally { setSaving(false); }
  };
  return (
    <form className="card stack" onSubmit={submit} style={{ maxWidth: 560 }}>
      <h3>Cài đặt tenant {data ? `· ${data.tenant_name}` : ""}</h3>
      <Field label="Cách phân công khách tiềm năng mặc định"
        hint={canEdit ? "Áp dụng khi tạo lead mà không chọn cách phân công riêng."
          : "Chỉ quản trị viên mới sửa được cài đặt này."}>
        <Select value={strategy} disabled={!canEdit}
          onChange={(e) => setStrategy(e.target.value)}>
          {ASSIGNMENT_STRATEGIES.map((s) => <option key={s.value} value={s.value}>{s.label}</option>)}
        </Select>
      </Field>
      {canEdit && <div><Button type="submit" disabled={saving}>{saving ? "Đang lưu…" : "Lưu cài đặt"}</Button></div>}
    </form>
  );
}

import { useState } from "react";
import { listExecutions, listRules, toggleRule } from "../api";
import { ACTIONS, TRIGGERS, type AutomationRule } from "../types";
import { RuleFormModal } from "../components/RuleFormModal";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { Button } from "../../../components/ui/Button";
import { Badge, toneFor } from "../../../components/ui/Badge";
import { DataTable } from "../../../components/ui/DataTable";
import { Pagination } from "../../../components/ui/Pagination";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { formatDateTime } from "../../../lib/format";

export function AutomationPage() {
  const toast = useToast();
  const [editing, setEditing] = useState<AutomationRule | null | undefined>(undefined);
  const [execPage, setExecPage] = useState(1);
  const rules = useAsyncData(listRules, []);
  const executions = useAsyncData(() => listExecutions(execPage), [execPage]);
  const toggle = async (rule: AutomationRule) => {
    try {
      await toggleRule(rule.id, !rule.enabled);
      toast(rule.enabled ? "Đã tắt quy tắc" : "Đã bật quy tắc");
      await rules.reload();
    } catch (err) { toast(errorMessage(err), "error"); }
  };
  const triggerLabel = (v: string) => TRIGGERS.find((t) => t.value === v)?.label ?? v;
  const actionLabel = (v: string) => ACTIONS.find((a) => a.value === v)?.label ?? v;
  return (
    <>
      <PageHeader title="Tự động hóa" subtitle="Quy tắc kích hoạt theo sự kiện và lịch sử thực thi."
        action={<Button onClick={() => setEditing(null)}>+ Tạo quy tắc</Button>} />
      {rules.loading && !rules.data ? <Loading />
        : rules.error && !rules.data ? <ErrorState message={rules.error} onRetry={rules.reload} />
        : !rules.data || rules.data.data.length === 0 ? (
          <EmptyState title="Chưa có quy tắc nào"
            hint="Ví dụ: khách tiềm năng từ website thì tự tạo công việc gọi lại."
            action={<Button onClick={() => setEditing(null)}>Tạo quy tắc</Button>} />
        ) : (
          <div className="stack">
            {rules.data.data.map((rule) => (
              <article className="card" key={rule.id}>
                <div className="switch-row" style={{ border: 0, padding: 0 }}>
                  <div>
                    <strong>{rule.name}</strong>{" "}
                    <Badge tone={rule.enabled ? "success" : "neutral"}>{rule.enabled ? "Đang bật" : "Đã tắt"}</Badge>
                    <div className="muted small">
                      {triggerLabel(rule.trigger)} · nếu {rule.condition_field} {rule.condition_operator}{" "}
                      “{rule.condition_value}” · thì {actionLabel(rule.action_type).toLowerCase()}
                      {Object.values(rule.action_config ?? {}).length > 0
                        ? `: ${Object.values(rule.action_config).join(", ")}` : ""}
                    </div>
                  </div>
                  <div className="row-gap">
                    <Button variant="secondary" size="sm" onClick={() => void toggle(rule)}>
                      {rule.enabled ? "Tắt" : "Bật"}
                    </Button>
                    <Button variant="ghost" size="sm" onClick={() => setEditing(rule)}>Sửa</Button>
                  </div>
                </div>
              </article>
            ))}
          </div>
        )}
      <section style={{ marginTop: 26 }}>
        <h3>Lịch sử thực thi</h3>
        {executions.loading && !executions.data ? <Loading />
          : executions.error && !executions.data ? <ErrorState message={executions.error} onRetry={executions.reload} />
          : !executions.data || executions.data.data.length === 0 ? (
            <EmptyState title="Chưa có lần thực thi nào" hint="Khi sự kiện khớp điều kiện, kết quả sẽ hiện ở đây." />
          ) : (
            <>
              <DataTable head={["Quy tắc", "Sự kiện", "Kết quả", "Chi tiết", "Thời gian"]}>
                {executions.data.data.map((ex) => (
                  <tr key={ex.id}>
                    <td><strong>{ex.rule_name}</strong></td>
                    <td>{triggerLabel(ex.event_type)}</td>
                    <td><Badge tone={toneFor(ex.status)}>{ex.status}</Badge></td>
                    <td>{ex.detail || "—"}</td>
                    <td>{formatDateTime(ex.created_at)}</td>
                  </tr>
                ))}
              </DataTable>
              <Pagination page={execPage} pageSize={executions.data.meta.page_size}
                total={executions.data.meta.total} onChange={setExecPage} />
            </>
          )}
      </section>
      {editing !== undefined && (
        <RuleFormModal rule={editing} onClose={() => setEditing(undefined)} onSaved={() => { void rules.reload(); }} />
      )}
    </>
  );
}

import { api, type ListResult } from "../../lib/apiClient";
import type { AutomationRule, RuleExecution, RuleInput } from "./types";
export function listRules(): Promise<ListResult<AutomationRule>> {
  return api.list<AutomationRule>("/automation/rules", { page: 1, page_size: 100 });
}
export function createRule(body: RuleInput): Promise<AutomationRule> {
  return api.post<AutomationRule>("/automation/rules", body);
}
export function updateRule(id: string, body: RuleInput): Promise<AutomationRule> {
  return api.put<AutomationRule>(`/automation/rules/${id}`, body);
}
export function toggleRule(id: string, enabled: boolean): Promise<AutomationRule> {
  return api.post<AutomationRule>(`/automation/rules/${id}/toggle`, { enabled });
}
export function listExecutions(page: number): Promise<ListResult<RuleExecution>> {
  return api.list<RuleExecution>("/automation/executions", { page, page_size: 20 });
}

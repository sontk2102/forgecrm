import { api, type ListResult } from "../../lib/apiClient";
import type { AuditLog, OutboxEvent, TeamMember, TenantSettings } from "./types";
export function listAuditLogs(page: number): Promise<ListResult<AuditLog>> {
  return api.list<AuditLog>("/audit-logs", { page, page_size: 20 });
}
export function listOutbox(page: number): Promise<ListResult<OutboxEvent>> {
  return api.list<OutboxEvent>("/outbox", { page, page_size: 20 });
}
export function listTeam(): Promise<ListResult<TeamMember>> {
  return api.list<TeamMember>("/team", { page: 1, page_size: 100 });
}
export function getSettings(): Promise<TenantSettings> { return api.get<TenantSettings>("/settings"); }
export function updateSettings(assignmentStrategy: string): Promise<TenantSettings> {
  return api.put<TenantSettings>("/settings", { assignment_strategy: assignmentStrategy });
}

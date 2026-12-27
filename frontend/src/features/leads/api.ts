import { api, type ListResult } from "../../lib/apiClient";
import type { Lead, LeadInput } from "./types";
export interface LeadQuery { q?: string; status?: string; source?: string; page?: number }
export function listLeads(q: LeadQuery): Promise<ListResult<Lead>> {
  return api.list<Lead>("/leads", { ...q, page_size: 20 });
}
export function createLead(body: LeadInput): Promise<Lead> { return api.post<Lead>("/leads", body); }
export function updateLead(id: string, body: LeadInput): Promise<Lead> { return api.put<Lead>(`/leads/${id}`, body); }
export function setLeadStatus(id: string, status: string): Promise<Lead> {
  return api.post<Lead>(`/leads/${id}/status`, { status });
}
export function convertLead(id: string, dealTitle: string, dealValue: number) {
  return api.post<{ contact_id: string; company_id: string; deal_id: string }>(
    `/leads/${id}/convert`, { deal_title: dealTitle, deal_value: dealValue });
}

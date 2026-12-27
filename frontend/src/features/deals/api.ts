import { api, type ListResult } from "../../lib/apiClient";
import type { Deal, DealInput } from "./types";
export function listDeals(q: string): Promise<ListResult<Deal>> {
  return api.list<Deal>("/deals", { q, page: 1, page_size: 200 });
}
export function createDeal(body: DealInput): Promise<Deal> { return api.post<Deal>("/deals", body); }
export function updateDeal(id: string, body: DealInput): Promise<Deal> { return api.put<Deal>(`/deals/${id}`, body); }
export function setDealStage(id: string, stage: string, lostReason?: string): Promise<Deal> {
  return api.post<Deal>(`/deals/${id}/stage`, { stage, lost_reason: lostReason });
}

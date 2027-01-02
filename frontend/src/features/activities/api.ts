import { api, type ListResult } from "../../lib/apiClient";
import type { Activity, ActivityInput } from "./types";
export interface ActivityQuery { type?: string; status?: string; mine?: boolean; related_type?: string; related_id?: string; page?: number }
export function listActivities(q: ActivityQuery): Promise<ListResult<Activity>> {
  return api.list<Activity>("/activities", { ...q, page_size: 20 });
}
export function createActivity(body: ActivityInput): Promise<Activity> {
  return api.post<Activity>("/activities", body);
}
export function completeActivity(id: string): Promise<Activity> {
  return api.post<Activity>(`/activities/${id}/complete`);
}
export function deleteActivity(id: string): Promise<unknown> {
  return api.del(`/activities/${id}`);
}

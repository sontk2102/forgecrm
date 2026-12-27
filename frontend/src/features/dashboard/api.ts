import { api } from "../../lib/apiClient";
import type { DashboardData } from "./types";
export function fetchDashboard(): Promise<DashboardData> {
  return api.get<DashboardData>("/dashboard");
}

import type { Activity } from "../activities/types";
import type { Ticket } from "../tickets/types";
export interface DashboardData {
  kpis: {
    contacts: number; leads: number; open_deals: number; pipeline_value: number;
    won_value: number; open_tickets: number; overdue_tickets: number; tasks_due_today: number;
  };
  funnel: Array<{ stage: string; count: number; value: number }>;
  due_tasks: Activity[];
  sla_tickets: Ticket[];
  recent_activities: Activity[];
}

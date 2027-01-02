export interface Ticket {
  id: string; subject: string; description?: string;
  contact_id?: string; contact_name?: string; company_id?: string;
  priority: string; status: string;
  assignee_id?: string; assignee_name?: string;
  sla_due_at?: string | null; overdue: boolean; created_at: string;
}
export interface TicketInput {
  subject: string; description?: string; contact_id?: string;
  priority: string; status?: string;
}

export interface AuditLog {
  id: string; actor_name?: string; action: string;
  entity_type?: string; entity_id?: string; detail?: string; created_at: string;
}
export interface OutboxEvent {
  id: string; event_type: string; aggregate_type?: string; aggregate_id?: string;
  status: string; attempts: number; created_at: string; processed_at?: string | null;
}
export interface TeamMember {
  id: string; email: string; full_name: string; role: string; territory?: string;
  open_leads: number; open_deals: number; open_tickets: number;
}
export interface TenantSettings { tenant_name: string; assignment_strategy: string }

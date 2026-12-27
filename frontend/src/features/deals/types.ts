export interface Deal {
  id: string; title: string; company_id?: string; company_name?: string;
  contact_id?: string; contact_name?: string;
  owner_id?: string; owner_name?: string;
  stage: string; value: number; probability: number;
  expected_close_date?: string | null; lost_reason?: string;
  created_at: string; updated_at?: string;
}
export interface DealInput {
  title: string; company_id?: string; contact_id?: string;
  stage: string; value: number; probability: number;
  expected_close_date?: string;
}
export const DEAL_STAGES = ["new", "qualified", "proposal", "negotiation", "won", "lost"];

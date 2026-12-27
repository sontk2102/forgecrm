export interface Lead {
  id: string; first_name: string; last_name: string; email: string; phone?: string;
  company_name?: string; source?: string; status: string; score: number;
  territory?: string; assigned_to?: string; assigned_name?: string;
  converted_contact_id?: string; converted_deal_id?: string; created_at: string;
}
export interface LeadInput {
  first_name: string; last_name: string; email: string; phone?: string;
  company_name?: string; source?: string; territory?: string;
  assignment_strategy?: string;
}
export const ASSIGNMENT_STRATEGIES = [
  { value: "round_robin", label: "Luân phiên (round robin)" },
  { value: "least_loaded", label: "Ít việc nhất (least loaded)" },
  { value: "territory", label: "Theo khu vực (territory)" },
];

export interface Contact {
  id: string; tenant_id?: string; company_id?: string; company_name?: string;
  owner_id?: string; owner_name?: string;
  first_name: string; last_name: string; email: string; phone?: string;
  title?: string; source?: string; tags: string[];
  custom_fields: Record<string, unknown>;
  created_at: string; updated_at?: string;
}
export interface ContactInput {
  first_name: string; last_name: string; email: string; phone?: string;
  title?: string; source?: string; company_id?: string;
  tags: string[]; custom_fields: Record<string, string>;
}

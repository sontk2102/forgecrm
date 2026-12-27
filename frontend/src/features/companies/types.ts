import type { Contact } from "../contacts/types";
import type { Deal } from "../deals/types";
export interface Company {
  id: string; name: string; industry?: string; website?: string;
  phone?: string; email?: string; address?: string; city?: string;
  owner_id?: string; owner_name?: string;
  contact_count: number; deal_count: number; created_at: string;
  contacts?: Contact[]; deals?: Deal[];
}
export interface CompanyInput {
  name: string; industry?: string; website?: string; phone?: string;
  email?: string; address?: string; city?: string;
}

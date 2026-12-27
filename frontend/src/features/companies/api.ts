import { api, type ListResult } from "../../lib/apiClient";
import type { Company, CompanyInput } from "./types";
export function listCompanies(q: string, page: number): Promise<ListResult<Company>> {
  return api.list<Company>("/companies", { q, page, page_size: 20 });
}
export function getCompany(id: string): Promise<Company> { return api.get<Company>(`/companies/${id}`); }
export function createCompany(body: CompanyInput): Promise<Company> { return api.post<Company>("/companies", body); }
export function updateCompany(id: string, body: CompanyInput): Promise<Company> {
  return api.put<Company>(`/companies/${id}`, body);
}
export function deleteCompany(id: string): Promise<unknown> { return api.del(`/companies/${id}`); }

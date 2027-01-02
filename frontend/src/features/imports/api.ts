import { api, type ListResult } from "../../lib/apiClient";
import type { ImportJob } from "./types";
export function listImports(page: number): Promise<ListResult<ImportJob>> {
  return api.list<ImportJob>("/imports", { page, page_size: 20 });
}
export function getImport(id: string): Promise<ImportJob> { return api.get<ImportJob>(`/imports/${id}`); }
export function importContacts(filename: string, csvContent: string): Promise<ImportJob> {
  return api.post<ImportJob>("/imports/contacts", { filename, csv_content: csvContent });
}

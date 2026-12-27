import { api, type ListResult } from "../../lib/apiClient";
import type { Contact, ContactInput } from "./types";
export interface ContactQuery { q?: string; tag?: string; company_id?: string; page?: number }
export function listContacts(q: ContactQuery): Promise<ListResult<Contact>> {
  return api.list<Contact>("/contacts", { ...q, page_size: 20 });
}
export function getContact(id: string): Promise<Contact> { return api.get<Contact>(`/contacts/${id}`); }
export function createContact(body: ContactInput): Promise<Contact> { return api.post<Contact>("/contacts", body); }
export function updateContact(id: string, body: ContactInput): Promise<Contact> {
  return api.put<Contact>(`/contacts/${id}`, body);
}
export function deleteContact(id: string): Promise<unknown> { return api.del(`/contacts/${id}`); }

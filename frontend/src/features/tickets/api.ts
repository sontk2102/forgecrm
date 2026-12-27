import { api, type ListResult } from "../../lib/apiClient";
import type { Ticket, TicketInput } from "./types";
export interface TicketQuery { q?: string; status?: string; priority?: string; page?: number }
export function listTickets(q: TicketQuery): Promise<ListResult<Ticket>> {
  return api.list<Ticket>("/tickets", { ...q, page_size: 20 });
}
export function createTicket(body: TicketInput): Promise<Ticket> { return api.post<Ticket>("/tickets", body); }
export function updateTicket(id: string, body: TicketInput): Promise<Ticket> { return api.put<Ticket>(`/tickets/${id}`, body); }
export function setTicketStatus(id: string, status: string): Promise<Ticket> {
  return api.post<Ticket>(`/tickets/${id}/status`, { status });
}

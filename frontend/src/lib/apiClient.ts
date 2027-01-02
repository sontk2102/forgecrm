import { clearSession, getToken } from "./authStorage";

export class ApiError extends Error {
  code: string; status: number;
  constructor(message: string, code: string, status: number) {
    super(message); this.code = code; this.status = status;
  }
}
export interface ListMeta { page: number; page_size: number; total: number }
export interface ListResult<T> { data: T[]; meta: ListMeta }

type Query = Record<string, string | number | boolean | undefined | null>;
function buildUrl(path: string, query?: Query): string {
  const params = new URLSearchParams();
  if (query) for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== "") params.set(k, String(v));
  }
  const qs = params.toString();
  return `/api/v1${path}${qs ? `?${qs}` : ""}`;
}
async function request<T>(method: string, path: string, body?: unknown, query?: Query): Promise<T> {
  const token = getToken();
  const res = await fetch(buildUrl(path, query), {
    method,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const payload = (await res.json().catch(() => null)) as
    | { data?: T; meta?: ListMeta; error?: { code?: string; message?: string } } | null;
  if (!res.ok) {
    if (res.status === 401) { clearSession(); window.dispatchEvent(new Event("forgecrm:unauthorized")); }
    throw new ApiError(payload?.error?.message || `Lỗi ${res.status}`, payload?.error?.code || "internal", res.status);
  }
  return payload as T;
}
export const api = {
  async get<T>(path: string, query?: Query): Promise<T> {
    const r = await request<{ data: T }>("GET", path, undefined, query); return r.data;
  },
  async list<T>(path: string, query?: Query): Promise<ListResult<T>> {
    const r = await request<{ data: T[]; meta?: ListMeta }>("GET", path, undefined, query);
    return { data: r.data ?? [], meta: r.meta ?? { page: 1, page_size: (r.data ?? []).length, total: (r.data ?? []).length } };
  },
  async post<T>(path: string, body?: unknown): Promise<T> {
    const r = await request<{ data: T }>("POST", path, body ?? {}); return r.data;
  },
  async put<T>(path: string, body?: unknown): Promise<T> {
    const r = await request<{ data: T }>("PUT", path, body ?? {}); return r.data;
  },
  async del<T>(path: string): Promise<T> {
    const r = await request<{ data: T }>("DELETE", path); return r.data;
  },
};
export function errorMessage(err: unknown): string {
  return err instanceof Error ? err.message : "Đã xảy ra lỗi không xác định";
}

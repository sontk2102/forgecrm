const TOKEN_KEY = "forgecrm.token";
const USER_KEY = "forgecrm.user";
export interface StoredUser {
  id: string; tenant_id: string; tenant_name: string;
  email: string; full_name: string; role: string; territory?: string;
}
export function getToken(): string | null { return localStorage.getItem(TOKEN_KEY); }
export function getStoredUser(): StoredUser | null {
  try { const raw = localStorage.getItem(USER_KEY); return raw ? (JSON.parse(raw) as StoredUser) : null; }
  catch { return null; }
}
export function saveSession(token: string, user: StoredUser): void {
  localStorage.setItem(TOKEN_KEY, token);
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}
export function clearSession(): void {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

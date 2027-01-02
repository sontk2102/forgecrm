import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { api } from "../lib/apiClient";
import { clearSession, getStoredUser, getToken, saveSession, type StoredUser } from "../lib/authStorage";

interface AuthState {
  user: StoredUser | null;
  login: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
}
const AuthContext = createContext<AuthState>({ user: null, login: async () => {}, logout: async () => {} });
export function useAuth() { return useContext(AuthContext); }

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<StoredUser | null>(() => (getToken() ? getStoredUser() : null));
  useEffect(() => {
    const onUnauthorized = () => setUser(null);
    window.addEventListener("forgecrm:unauthorized", onUnauthorized);
    if (getToken()) {
      api.get<StoredUser>("/auth/me").then((me) => {
        setUser(me);
        const token = getToken(); if (token) saveSession(token, me);
      }).catch(() => setUser(null));
    }
    return () => window.removeEventListener("forgecrm:unauthorized", onUnauthorized);
  }, []);
  const login = useCallback(async (email: string, password: string) => {
    const res = await api.post<{ token: string; user: StoredUser }>("/auth/login", { email, password });
    saveSession(res.token, res.user);
    setUser(res.user);
  }, []);
  const logout = useCallback(async () => {
    try { await api.post("/auth/logout"); } catch { /* vẫn đăng xuất local */ }
    clearSession(); setUser(null);
    window.location.hash = "/dashboard";
  }, []);
  return <AuthContext.Provider value={{ user, login, logout }}>{children}</AuthContext.Provider>;
}

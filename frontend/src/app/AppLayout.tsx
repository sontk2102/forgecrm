import { useState, type FormEvent, type ReactNode } from "react";
import { useAuth } from "./AuthProvider";
import { menuForRole } from "./menu";
import { navigate } from "./router";
import { label, ROLE_LABELS } from "../lib/labels";
import { cx } from "../lib/classNames";

export function AppLayout({ path, children }: { path: string; children: ReactNode }) {
  const { user, logout } = useAuth();
  const [open, setOpen] = useState(false);
  const [keyword, setKeyword] = useState("");
  if (!user) return null;
  const submitSearch = (e: FormEvent) => {
    e.preventDefault();
    if (keyword.trim()) navigate(`/search?q=${encodeURIComponent(keyword.trim())}`);
  };
  return (
    <div className="shell">
      <aside className={cx("sidebar", open && "sidebar-open")}>
        <div className="brand">
          <span className="brand-mark">F</span>
          <div><strong>ForgeCRM</strong><span>{user.tenant_name}</span></div>
        </div>
        <nav className="nav">
          {menuForRole(user.role).map((item) => (
            <a key={item.path} href={`#${item.path}`}
              className={cx("nav-item", path === item.path && "nav-active")}
              onClick={() => setOpen(false)}>
              <span className="nav-icon" aria-hidden="true">{item.icon}</span>{item.label}
            </a>
          ))}
        </nav>
        <div className="sidebar-user">
          <strong>{user.full_name}</strong>
          <span>{label(ROLE_LABELS, user.role)}{user.territory ? ` · ${user.territory}` : ""}</span>
          <span className="muted small">{user.email}</span>
          <button className="btn btn-ghost btn-sm" onClick={() => void logout()}>Đăng xuất</button>
        </div>
      </aside>
      {open && <button className="scrim" aria-label="Đóng menu" onClick={() => setOpen(false)} />}
      <div className="main-col">
        <header className="topbar">
          <button className="icon-btn menu-btn" aria-label="Mở menu" onClick={() => setOpen(true)}>☰</button>
          <form className="topbar-search" onSubmit={submitSearch}>
            <input className="input" placeholder="Tìm liên hệ, công ty, cơ hội, phiếu hỗ trợ…"
              value={keyword} onChange={(e) => setKeyword(e.target.value)} aria-label="Tìm kiếm toàn cục" />
            <button className="btn btn-secondary btn-sm" type="submit">Tìm</button>
          </form>
          <span className="tenant-chip">{user.tenant_name}</span>
        </header>
        <main className="content">{children}</main>
      </div>
    </div>
  );
}

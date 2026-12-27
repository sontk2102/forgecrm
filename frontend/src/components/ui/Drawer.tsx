import { useEffect, type ReactNode } from "react";
interface Props { title: string; subtitle?: string; onClose: () => void; children: ReactNode }
export function Drawer({ title, subtitle, onClose, children }: Props) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onClose(); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);
  return (
    <div className="overlay overlay-drawer" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <aside className="drawer" role="dialog" aria-modal="true" aria-label={title}>
        <div className="modal-head">
          <div><h2>{title}</h2>{subtitle && <p className="muted">{subtitle}</p>}</div>
          <button className="icon-btn" onClick={onClose} aria-label="Đóng">×</button>
        </div>
        <div className="drawer-body">{children}</div>
      </aside>
    </div>
  );
}

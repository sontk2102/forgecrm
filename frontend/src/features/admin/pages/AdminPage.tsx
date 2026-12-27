import { useState } from "react";
import { useAuth } from "../../../app/AuthProvider";
import { PageHeader } from "../../../components/ui/PageHeader";
import { EmptyState } from "../../../components/ui/EmptyState";
import { cx } from "../../../lib/classNames";
import { AuditLogsPanel } from "../components/AuditLogsPanel";
import { OutboxPanel } from "../components/OutboxPanel";
import { TeamPanel } from "../components/TeamPanel";
import { SettingsPanel } from "../components/SettingsPanel";

const TABS = [
  { key: "audit", label: "Nhật ký kiểm toán" },
  { key: "outbox", label: "Hộp thư sự kiện" },
  { key: "team", label: "Đội ngũ" },
  { key: "settings", label: "Cài đặt" },
] as const;
export function AdminPage() {
  const { user } = useAuth();
  const [tab, setTab] = useState<(typeof TABS)[number]["key"]>("audit");
  if (!user || !["admin", "manager"].includes(user.role)) {
    return (
      <>
        <PageHeader title="Quản trị" />
        <EmptyState title="Bạn không có quyền xem trang quản trị"
          hint="Chỉ quản trị viên và quản lý mới truy cập được khu vực này." />
      </>
    );
  }
  return (
    <>
      <PageHeader title="Quản trị hệ thống"
        subtitle="Kiểm toán, sự kiện outbox, đội ngũ và cài đặt tenant." />
      <div className="tabs" role="tablist">
        {TABS.map((t) => (
          <button key={t.key} role="tab" aria-selected={tab === t.key}
            className={cx("tab", tab === t.key && "tab-active")} onClick={() => setTab(t.key)}>
            {t.label}
          </button>
        ))}
      </div>
      {tab === "audit" && <AuditLogsPanel />}
      {tab === "outbox" && <OutboxPanel />}
      {tab === "team" && <TeamPanel />}
      {tab === "settings" && <SettingsPanel canEdit={user.role === "admin"} />}
    </>
  );
}

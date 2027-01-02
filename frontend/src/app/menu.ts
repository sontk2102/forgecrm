export interface MenuItem { path: string; label: string; icon: string; roles: string[] }
const ALL = ["admin", "manager", "sales", "support"];
const SALES_UP = ["admin", "manager", "sales"];
export const MENU: MenuItem[] = [
  { path: "/dashboard", label: "Tổng quan", icon: "◈", roles: ALL },
  { path: "/contacts", label: "Liên hệ", icon: "◎", roles: ALL },
  { path: "/companies", label: "Công ty", icon: "▦", roles: ALL },
  { path: "/leads", label: "Khách tiềm năng", icon: "◇", roles: SALES_UP },
  { path: "/deals", label: "Cơ hội bán hàng", icon: "▤", roles: SALES_UP },
  { path: "/activities", label: "Hoạt động", icon: "✓", roles: ALL },
  { path: "/tickets", label: "Phiếu hỗ trợ", icon: "✉", roles: ALL },
  { path: "/automation", label: "Tự động hóa", icon: "⚙", roles: SALES_UP },
  { path: "/imports", label: "Nhập dữ liệu", icon: "⇪", roles: SALES_UP },
  { path: "/admin", label: "Quản trị", icon: "♟", roles: ["admin", "manager"] },
];
export function menuForRole(role: string): MenuItem[] {
  return MENU.filter((m) => m.roles.includes(role));
}

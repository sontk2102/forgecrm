export const ROLE_LABELS: Record<string, string> = {
  admin: "Quản trị viên", manager: "Quản lý", sales: "Kinh doanh", support: "Hỗ trợ",
};
export const STAGE_LABELS: Record<string, string> = {
  new: "Mới", qualified: "Đủ điều kiện", proposal: "Đề xuất",
  negotiation: "Đàm phán", won: "Thắng", lost: "Thua",
};
export const LEAD_STATUS_LABELS: Record<string, string> = {
  new: "Mới", working: "Đang xử lý", qualified: "Đủ điều kiện",
  unqualified: "Không phù hợp", converted: "Đã chuyển đổi",
};
export const TICKET_STATUS_LABELS: Record<string, string> = {
  new: "Mới", open: "Đang mở", pending: "Chờ phản hồi", resolved: "Đã giải quyết", closed: "Đã đóng",
};
export const PRIORITY_LABELS: Record<string, string> = {
  low: "Thấp", medium: "Trung bình", high: "Cao", urgent: "Khẩn cấp",
};
export const ACTIVITY_TYPE_LABELS: Record<string, string> = {
  task: "Công việc", call: "Cuộc gọi", meeting: "Cuộc họp", note: "Ghi chú", email: "Email",
};
export function label(map: Record<string, string>, key?: string | null): string {
  if (!key) return "—";
  return map[key] ?? key;
}

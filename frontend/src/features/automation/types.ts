export interface AutomationRule {
  id: string; name: string; trigger: string;
  condition_field: string; condition_operator: string; condition_value: string;
  action_type: string; action_config: Record<string, unknown>;
  enabled: boolean; created_at: string;
}
export interface RuleInput {
  name: string; trigger: string; condition_field: string;
  condition_operator: string; condition_value: string;
  action_type: string; action_config: Record<string, string>; enabled: boolean;
}
export interface RuleExecution {
  id: string; rule_id: string; rule_name: string; event_type: string;
  status: string; detail?: string; created_at: string;
}
export const TRIGGERS = [
  { value: "lead_created", label: "Khi có khách tiềm năng mới" },
  { value: "deal_stage_changed", label: "Khi cơ hội đổi giai đoạn" },
  { value: "ticket_created", label: "Khi có phiếu hỗ trợ mới" },
  { value: "contact_created", label: "Khi có liên hệ mới" },
];
export const ACTIONS = [
  { value: "create_task", label: "Tạo công việc", configKey: "title", configLabel: "Tiêu đề công việc" },
  { value: "send_email", label: "Gửi email", configKey: "subject", configLabel: "Tiêu đề email" },
  { value: "add_tag", label: "Gắn thẻ", configKey: "tag", configLabel: "Tên thẻ" },
  { value: "assign_owner", label: "Giao người phụ trách", configKey: "owner_email", configLabel: "Email người phụ trách" },
];

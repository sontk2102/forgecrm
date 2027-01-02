package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedAutomation(ctx context.Context, pool *pgxpool.Pool, _ string) error {
	rules := []struct {
		id, name, trigger, field, operator, value, action, config string
	}{
		{"rule_lead_task", "Lead mới: tạo task gọi điện", "lead_created", "", "eq", "",
			"create_task", `{"title":"Gọi điện cho lead mới"}`},
		{"rule_lead_email", "Lead từ website: gửi email chào", "lead_created", "source", "eq", "website",
			"send_email", `{"subject":"Chào mừng bạn đến với ForgeTech","body":"Cảm ơn bạn đã để lại thông tin, đội ngũ sẽ liên hệ trong 15 phút."}`},
		{"rule_hot_lead", "Lead nóng điểm >= 80: gán manager", "lead_created", "score", "gte", "80",
			"assign_owner", `{"owner_email":"manager@forgecrm.vn"}`},
		{"rule_deal_won", "Deal thắng: tạo task onboarding", "deal_stage_changed", "stage", "eq", "won",
			"create_task", `{"title":"Onboarding khách hàng mới"}`},
		{"rule_ticket_urgent", "Ticket khẩn: tạo task xử lý ngay", "ticket_created", "priority", "eq", "urgent",
			"create_task", `{"title":"Xử lý ticket khẩn"}`},
	}
	for _, rule := range rules {
		_, err := pool.Exec(ctx, `
			INSERT INTO automation_rules (id, tenant_id, name, trigger, condition_field,
				condition_operator, condition_value, action_type, action_config, enabled)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,TRUE)
			ON CONFLICT (id) DO NOTHING`,
			rule.id, TenantForge, rule.name, rule.trigger, rule.field,
			rule.operator, rule.value, rule.action, rule.config)
		if err != nil {
			return fmt.Errorf("seed rule %s: %w", rule.id, err)
		}
	}
	return nil
}

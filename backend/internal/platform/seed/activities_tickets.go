package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedActivitiesTickets(ctx context.Context, pool *pgxpool.Pool, _ string) error {
	activities := []struct {
		id, typ, subject, relatedType, relatedID, owner, due string
	}{
		{"act_01", "task", "Gọi lại anh Anh về báo giá CRM", "contact", "ct_anh", Sales1ID, "now()"},
		{"act_02", "meeting", "Demo pipeline cho VinMart", "deal", "deal_01", Sales1ID, "now() + interval '1 day'"},
		{"act_03", "call", "Trao đổi nhu cầu automation FPT", "deal", "deal_02", Sales1ID, "now() - interval '2 hours'"},
		{"act_04", "task", "Gửi hợp đồng mẫu cho Mekong Foods", "deal", "deal_03", Sales2ID, "now() + interval '4 hours'"},
		{"act_05", "note", "Khách ưu tiên triển khai trước Tết", "contact", "ct_dung", Sales2ID, "now()"},
		{"act_06", "task", "Chăm sóc lead My Cosmetics", "lead", "lead_03", Sales1ID, "now() + interval '2 hours'"},
	}
	for _, a := range activities {
		_, err := pool.Exec(ctx, fmt.Sprintf(`
			INSERT INTO activities (id, tenant_id, type, subject, body, related_type,
				related_id, owner_id, due_at, status)
			VALUES ($1,$2,$3,$4,'Dữ liệu demo ForgeCRM',$5,$6,$7,%s,'open')
			ON CONFLICT (id) DO NOTHING`, a.due),
			a.id, TenantForge, a.typ, a.subject, a.relatedType, a.relatedID, a.owner)
		if err != nil {
			return fmt.Errorf("seed activity %s: %w", a.id, err)
		}
	}

	tickets := []struct {
		id, contact, company, subject, priority, status, sla string
	}{
		{"tkt_01", "ct_anh", "co_vinmart", "Không đồng bộ được dữ liệu kho", "urgent", "open", "now() - interval '2 hours'"},
		{"tkt_02", "ct_chi", "co_fpt", "Hỏi cách cấu hình automation", "medium", "new", "now() + interval '20 hours'"},
		{"tkt_03", "ct_em", "co_skyline", "Ticket bị trùng khi khách gửi email", "high", "pending", "now() + interval '6 hours'"},
		{"tkt_04", "ct_dung", "co_mekong", "Yêu cầu xuất báo cáo doanh thu", "low", "resolved", "now() - interval '1 day'"},
	}
	for _, t := range tickets {
		_, err := pool.Exec(ctx, fmt.Sprintf(`
			INSERT INTO tickets (id, tenant_id, contact_id, company_id, subject,
				description, priority, status, assignee_id, sla_due_at)
			VALUES ($1,$2,$3,$4,$5,'Mô tả demo từ khách hàng',$6,$7,$8,%s)
			ON CONFLICT (id) DO NOTHING`, t.sla),
			t.id, TenantForge, t.contact, t.company, t.subject,
			t.priority, t.status, SupportID)
		if err != nil {
			return fmt.Errorf("seed ticket %s: %w", t.id, err)
		}
	}
	return nil
}

package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedLeadsDeals(ctx context.Context, pool *pgxpool.Pool, _ string) error {
	leads := []struct {
		id, first, last, email, company, source, status, territory, assigned string
		score                                                                int
	}{
		{"lead_01", "Ngô", "Thảo", "thao.ngo@example.vn", "Thảo Nguyên Spa", "website", "new", "Hà Nội", Sales1ID, 70},
		{"lead_02", "Đặng", "Khoa", "khoa.dang@example.vn", "Khoa Tech", "referral", "working", "TP.HCM", Sales2ID, 85},
		{"lead_03", "Lý", "My", "my.ly@example.vn", "My Cosmetics", "event", "qualified", "Hà Nội", Sales1ID, 90},
		{"lead_04", "Trịnh", "Nam", "nam.trinh@example.vn", "Nam Hải Seafood", "website", "new", "Đà Nẵng", Sales2ID, 55},
		{"lead_05", "Chu", "Lan", "lan.chu@example.vn", "Lan Anh Fashion", "cold_call", "unqualified", "TP.HCM", Sales2ID, 20},
		{"lead_lotus", "Mai", "Quỳnh", "quynh.mai@lotus.example.vn", "Lotus Partner", "website", "new", "Hà Nội", LotusAdmin, 60},
	}
	for _, l := range leads {
		tenant := TenantForge
		if l.id == "lead_lotus" {
			tenant = TenantLotus
		}
		_, err := pool.Exec(ctx, `
			INSERT INTO leads (id, tenant_id, first_name, last_name, email, phone,
				company_name, source, status, score, territory, assigned_to)
			VALUES ($1,$2,$3,$4,$5,'0912000000',$6,$7,$8,$9,$10,$11)
			ON CONFLICT (id) DO NOTHING`,
			l.id, tenant, l.first, l.last, l.email, l.company, l.source,
			l.status, l.score, l.territory, l.assigned)
		if err != nil {
			return fmt.Errorf("seed lead %s: %w", l.id, err)
		}
	}

	deals := []struct {
		id, company, contact, owner, title, stage string
		value                                     int64
		probability                               int
	}{
		{"deal_01", "co_vinmart", "ct_anh", Sales1ID, "Triển khai CRM cho 200 sale VinMart", "negotiation", 850_000_000, 75},
		{"deal_02", "co_fpt", "ct_chi", Sales1ID, "Gói automation chăm sóc khách hàng", "proposal", 420_000_000, 50},
		{"deal_03", "co_mekong", "ct_dung", Sales2ID, "CRM phân phối Mekong Foods", "qualified", 300_000_000, 25},
		{"deal_04", "co_skyline", "ct_em", Sales2ID, "Hệ thống ticket Skyline Travel", "new", 180_000_000, 10},
		{"deal_05", "co_anphat", "ct_phuc", Sales1ID, "CRM dự án An Phát", "won", 560_000_000, 100},
		{"deal_06", "co_skyline", "ct_em", Sales2ID, "Gói email marketing Skyline", "lost", 95_000_000, 0},
	}
	for _, d := range deals {
		_, err := pool.Exec(ctx, `
			INSERT INTO deals (id, tenant_id, company_id, contact_id, owner_id,
				title, stage, value, probability, expected_close_date, lost_reason)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9, CURRENT_DATE + 21,
				CASE WHEN $7='lost' THEN 'Khách chọn đối thủ rẻ hơn' ELSE '' END)
			ON CONFLICT (id) DO NOTHING`,
			d.id, TenantForge, d.company, d.contact, d.owner, d.title,
			d.stage, d.value, d.probability)
		if err != nil {
			return fmt.Errorf("seed deal %s: %w", d.id, err)
		}
	}
	return nil
}

package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedCompaniesContacts(ctx context.Context, pool *pgxpool.Pool, _ string) error {
	companies := []struct {
		id, tenant, owner, name, industry, city string
	}{
		{"co_vinmart", TenantForge, Sales1ID, "VinMart Logistics", "Bán lẻ & logistics", "Hà Nội"},
		{"co_fpt", TenantForge, Sales1ID, "FPT Software Đà Nẵng", "Công nghệ", "Đà Nẵng"},
		{"co_mekong", TenantForge, Sales2ID, "Mekong Foods", "Thực phẩm", "Cần Thơ"},
		{"co_skyline", TenantForge, Sales2ID, "Skyline Travel", "Du lịch", "TP.HCM"},
		{"co_anphat", TenantForge, Sales1ID, "An Phát Construction", "Xây dựng", "Hải Phòng"},
		{"co_lotus1", TenantLotus, LotusAdmin, "Lotus Supplier A", "Bán lẻ", "Hà Nội"},
	}
	for _, c := range companies {
		_, err := pool.Exec(ctx, `
			INSERT INTO companies (id, tenant_id, owner_id, name, industry, city, email, phone)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO NOTHING`,
			c.id, c.tenant, c.owner, c.name, c.industry, c.city,
			"hello@"+c.id+".example.vn", "02473000000")
		if err != nil {
			return fmt.Errorf("seed company %s: %w", c.id, err)
		}
	}

	contacts := []struct {
		id, tenant, company, owner, first, last, email, phone, title string
	}{
		{"ct_anh", TenantForge, "co_vinmart", Sales1ID, "Nguyễn Văn", "Anh", "anh.nv@vinmart.example.vn", "0901000001", "Giám đốc vận hành"},
		{"ct_binh", TenantForge, "co_vinmart", Sales1ID, "Trần Thanh", "Bình", "binh.tt@vinmart.example.vn", "0901000002", "Trưởng phòng mua hàng"},
		{"ct_chi", TenantForge, "co_fpt", Sales1ID, "Lê Phương", "Chi", "chi.lp@fpt.example.vn", "0901000003", "CTO"},
		{"ct_dung", TenantForge, "co_mekong", Sales2ID, "Phạm Quốc", "Dũng", "dung.pq@mekong.example.vn", "0901000004", "CEO"},
		{"ct_em", TenantForge, "co_skyline", Sales2ID, "Hoàng Thu", "Em", "em.ht@skyline.example.vn", "0901000005", "Head of Sales"},
		{"ct_phuc", TenantForge, "co_anphat", Sales1ID, "Vũ Hồng", "Phúc", "phuc.vh@anphat.example.vn", "0901000006", "Giám đốc dự án"},
		{"ct_giang", TenantForge, "", Sales2ID, "Đỗ Hương", "Giang", "giang.dh@example.vn", "0901000007", "Founder"},
		{"ct_lotus", TenantLotus, "co_lotus1", LotusAdmin, "Bùi Lan", "Hương", "huong.bl@lotus.example.vn", "0902000001", "Quản lý chuỗi"},
	}
	for _, c := range contacts {
		var companyID any
		if c.company != "" {
			companyID = c.company
		}
		_, err := pool.Exec(ctx, `
			INSERT INTO contacts (id, tenant_id, company_id, owner_id, first_name,
				last_name, email, phone, title, source, tags, custom_fields)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'seed','["vip"]'::jsonb,
				'{"segment":"SME","preferred_channel":"zalo"}'::jsonb)
			ON CONFLICT (id) DO NOTHING`,
			c.id, c.tenant, companyID, c.owner, c.first, c.last, c.email, c.phone, c.title)
		if err != nil {
			return fmt.Errorf("seed contact %s: %w", c.id, err)
		}
	}
	return nil
}

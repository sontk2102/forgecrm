package application

import (
	"testing"

	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/shared/kernel"
)

func TestSegmentBuilderAlwaysScopesTenantAndSalesOwner(t *testing.T) {
	sales := kernel.Actor{UserID: "user_sales", TenantID: "tenant_1", Role: kernel.RoleSales}
	spec := NewSegmentBuilder(sales).Search("anh").Tag("vip").Build()
	and, ok := spec.(domain.AndSpec)
	if !ok {
		t.Fatalf("expected AndSpec, got %T", spec)
	}
	var hasTenant, hasScope bool
	for _, part := range and.Parts {
		switch part.(type) {
		case domain.TenantSpec:
			hasTenant = true
		case domain.OwnerScopeSpec:
			hasScope = true
		}
	}
	if !hasTenant || !hasScope {
		t.Fatal("sales segment must contain tenant + owner scope specs")
	}

	admin := kernel.Actor{UserID: "user_admin", TenantID: "tenant_1", Role: kernel.RoleAdmin}
	adminSpec := NewSegmentBuilder(admin).Build().(domain.AndSpec)
	for _, part := range adminSpec.Parts {
		if _, isScope := part.(domain.OwnerScopeSpec); isScope {
			t.Fatal("admin segment must not be owner-scoped")
		}
	}
}

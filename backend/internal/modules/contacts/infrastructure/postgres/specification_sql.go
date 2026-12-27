// Package postgres is the PostgreSQL adapter for contacts/companies.
// It translates domain specifications into parameterized SQL.
package postgres

import (
	"fmt"
	"strings"

	"forgecrm/internal/modules/contacts/domain"
)

// specTranslator accumulates WHERE clauses with positional parameters.
// Values are never interpolated into SQL text.
type specTranslator struct {
	clauses []string
	args    []any
}

func (t *specTranslator) add(clause string, arg any) {
	t.args = append(t.args, arg)
	t.clauses = append(t.clauses, fmt.Sprintf(clause, len(t.args)))
}

func (t *specTranslator) apply(spec domain.ContactSpecification) {
	switch s := spec.(type) {
	case domain.AndSpec:
		for _, part := range s.Parts {
			t.apply(part)
		}
	case domain.TenantSpec:
		t.add("c.tenant_id = $%d", s.TenantID)
	case domain.OwnerScopeSpec:
		if s.OwnerID != "" {
			t.add("c.owner_id = $%d", s.OwnerID)
		}
	case domain.OwnerSpec:
		t.add("c.owner_id = $%d", s.OwnerID)
	case domain.CompanySpec:
		t.add("c.company_id = $%d", s.CompanyID)
	case domain.TagSpec:
		t.add("c.tags @> jsonb_build_array($%d::text)", s.Tag)
	case domain.SearchSpec:
		t.args = append(t.args, "%"+strings.ToLower(s.Query)+"%")
		n := len(t.args)
		t.clauses = append(t.clauses, fmt.Sprintf(
			"(lower(c.first_name || ' ' || c.last_name) LIKE $%d OR lower(c.email) LIKE $%d OR c.phone LIKE $%d)",
			n, n, n))
	}
}

func translateSpec(spec domain.ContactSpecification) (string, []any) {
	t := &specTranslator{}
	t.apply(spec)
	if len(t.clauses) == 0 {
		return "TRUE", t.args
	}
	return strings.Join(t.clauses, " AND "), t.args
}

package domain

// ContactSpecification is the Specification pattern: composable query
// criteria expressed in domain language. The postgres adapter translates a
// specification tree into parameterized SQL; the domain never sees SQL.
type ContactSpecification interface {
	isContactSpecification()
}

// AndSpec combines specifications with AND.
type AndSpec struct{ Parts []ContactSpecification }

func And(parts ...ContactSpecification) AndSpec {
	var kept []ContactSpecification
	for _, p := range parts {
		if p != nil {
			kept = append(kept, p)
		}
	}
	return AndSpec{Parts: kept}
}

func (AndSpec) isContactSpecification() {}

// TenantSpec is mandatory for every query: tenant isolation is a
// specification, not an afterthought in each handler.
type TenantSpec struct{ TenantID string }

func (TenantSpec) isContactSpecification() {}

// OwnerScopeSpec restricts sales users to their own records. A nil/empty
// OwnerID means no restriction (admin/manager/support read).
type OwnerScopeSpec struct{ OwnerID string }

func (OwnerScopeSpec) isContactSpecification() {}

type SearchSpec struct{ Query string }

func (SearchSpec) isContactSpecification() {}

type CompanySpec struct{ CompanyID string }

func (CompanySpec) isContactSpecification() {}

type OwnerSpec struct{ OwnerID string }

func (OwnerSpec) isContactSpecification() {}

type TagSpec struct{ Tag string }

func (TagSpec) isContactSpecification() {}

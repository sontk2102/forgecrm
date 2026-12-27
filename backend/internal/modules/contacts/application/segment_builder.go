package application

import (
	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/shared/kernel"
)

// SegmentBuilder is the Builder pattern for audience segments: it assembles
// a validated specification tree step by step, always starting from tenant
// isolation and the actor's data scope so callers cannot forget them.
type SegmentBuilder struct {
	parts []domain.ContactSpecification
}

func NewSegmentBuilder(actor kernel.Actor) *SegmentBuilder {
	b := &SegmentBuilder{}
	b.parts = append(b.parts, domain.TenantSpec{TenantID: actor.TenantID})
	if actor.Role == kernel.RoleSales {
		b.parts = append(b.parts, domain.OwnerScopeSpec{OwnerID: actor.UserID})
	}
	return b
}

func (b *SegmentBuilder) Search(query string) *SegmentBuilder {
	if query != "" {
		b.parts = append(b.parts, domain.SearchSpec{Query: query})
	}
	return b
}

func (b *SegmentBuilder) Company(companyID string) *SegmentBuilder {
	if companyID != "" {
		b.parts = append(b.parts, domain.CompanySpec{CompanyID: companyID})
	}
	return b
}

func (b *SegmentBuilder) Owner(ownerID string) *SegmentBuilder {
	if ownerID != "" {
		b.parts = append(b.parts, domain.OwnerSpec{OwnerID: ownerID})
	}
	return b
}

func (b *SegmentBuilder) Tag(tag string) *SegmentBuilder {
	if tag != "" {
		b.parts = append(b.parts, domain.TagSpec{Tag: tag})
	}
	return b
}

func (b *SegmentBuilder) Build() domain.ContactSpecification {
	return domain.And(b.parts...)
}

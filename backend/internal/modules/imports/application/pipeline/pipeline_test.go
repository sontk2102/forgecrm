package pipeline

import (
	"context"
	"testing"

	contactdomain "forgecrm/internal/modules/contacts/domain"
)

type fakeStore struct {
	existing map[string]bool
	created  []contactdomain.Contact
}

func (s *fakeStore) FindDuplicate(_ context.Context, _, email, _ string) (contactdomain.Contact, bool, error) {
	if s.existing[email] {
		return contactdomain.Contact{FirstName: "Cũ", Email: email}, true, nil
	}
	return contactdomain.Contact{}, false, nil
}
func (s *fakeStore) Create(_ context.Context, contact contactdomain.Contact) error {
	s.created = append(s.created, contact)
	s.existing[contact.Email] = true
	return nil
}
func (s *fakeStore) FindCompanyByName(_ context.Context, _, _ string) (contactdomain.Company, bool, error) {
	return contactdomain.Company{}, false, nil
}
func (s *fakeStore) CreateCompany(_ context.Context, company contactdomain.Company) error {
	return nil
}

func TestImportPipelineOutcomes(t *testing.T) {
	store := &fakeStore{existing: map[string]bool{"cu@example.vn": true}}
	pipe := New(
		ValidateStep{}, NormalizeStep{},
		DedupeStep{Store: store}, EnrichStep{Store: store},
		PersistStep{Store: store},
	)
	cases := []struct {
		fields map[string]string
		status string
	}{
		{map[string]string{"first_name": "Mới", "email": "moi@example.vn", "company_name": "ABC"}, "success"},
		{map[string]string{"first_name": "Cũ", "email": "cu@example.vn"}, "duplicate"},
		{map[string]string{"first_name": "", "email": "thieu-ten@example.vn"}, "error"},
		{map[string]string{"first_name": "Sai", "email": "khong-phai-email"}, "error"},
		// Re-importing the first row is a duplicate, not a copy.
		{map[string]string{"first_name": "Mới", "email": "moi@example.vn"}, "duplicate"},
	}
	for i, tc := range cases {
		result, err := pipe.Run(context.Background(), &RowContext{
			TenantID: "tenant_1", OwnerID: "user_1",
			RowNumber: i + 2, Fields: tc.fields,
		})
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if result.Status != tc.status {
			t.Fatalf("row %d: expected %s, got %s (%s)", i, tc.status, result.Status, result.Message)
		}
	}
	if len(store.created) != 1 {
		t.Fatalf("expected exactly 1 contact created, got %d", len(store.created))
	}
}

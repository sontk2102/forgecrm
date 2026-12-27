package security

import (
	"testing"
	"time"

	"forgecrm/internal/shared/kernel"
)

func TestJWTIssueVerifyAndTamper(t *testing.T) {
	clock := kernel.FixedClock{Instant: time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)}
	service := NewTokenService("test-secret", "forgecrm", time.Hour, clock)
	actor := kernel.Actor{
		UserID: "user_1", TenantID: "tenant_1", Email: "a@example.vn",
		FullName: "A", Role: kernel.RoleSales, Territory: "Hà Nội",
	}
	token, err := service.Issue(actor)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := service.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Actor() != actor {
		t.Fatalf("actor mismatch: %+v", claims.Actor())
	}
	if _, err := service.Verify(token + "x"); err == nil {
		t.Fatal("tampered token must fail")
	}
	expired := NewTokenService("test-secret", "forgecrm", time.Hour,
		kernel.FixedClock{Instant: clock.Instant.Add(2 * time.Hour)})
	if _, err := expired.Verify(token); err == nil {
		t.Fatal("expired token must fail")
	}
}

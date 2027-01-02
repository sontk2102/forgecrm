package database

import "testing"

func TestValidateSchema(t *testing.T) {
	for _, ok := range []string{"public", "forgecrm", "forge_crm2"} {
		if err := ValidateSchema(ok); err != nil {
			t.Fatalf("%s should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "ForgeCRM", "forge-crm", "1abc", `a"; DROP TABLE users`} {
		if err := ValidateSchema(bad); err == nil {
			t.Fatalf("%q should be invalid", bad)
		}
	}
}

func TestMigrationLockKeyPerSchema(t *testing.T) {
	if migrationLockKey("forgecrm") != migrationLockKey("forgecrm") {
		t.Fatal("lock key must be stable")
	}
	if migrationLockKey("forgecrm") == migrationLockKey("kingdom") ||
		migrationLockKey("forgecrm") == migrationLockKey("public") {
		t.Fatal("lock key must differ per schema")
	}
}

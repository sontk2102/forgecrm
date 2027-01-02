package database

import (
	"fmt"
	"hash/fnv"
	"regexp"
)

var schemaPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ValidateSchema is defense in depth: config already validates DB_SCHEMA,
// but the database layer refuses unsafe identifiers on its own because the
// schema name is interpolated into DDL where bind parameters cannot be used.
func ValidateSchema(schema string) error {
	if !schemaPattern.MatchString(schema) {
		return fmt.Errorf("invalid database schema %q: must match ^[a-z][a-z0-9_]*$", schema)
	}
	return nil
}

func quotedSchema(schema string) string {
	// Safe because ValidateSchema only allows [a-z0-9_].
	return `"` + schema + `"`
}

// migrationLockKey derives a stable per-schema advisory lock key so apps
// sharing one database (different schemas) never block each other's
// migrations, while replicas of the same app still serialize.
func migrationLockKey(schema string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte("forgecrm:migrations:" + schema))
	return int64(h.Sum64())
}

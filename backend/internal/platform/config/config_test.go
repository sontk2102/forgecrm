package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"HTTP_ADDR", "PORT", "DB_SCHEMA", "STATIC_DIR", "EMBED_WORKER",
		"SEED_DEMO", "APP_ENV", "JWT_SECRET", "JWT_TTL_HOURS",
	} {
		t.Setenv(key, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8080" || cfg.DBSchema != "public" || cfg.EmbedWorker {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRenderPort(t *testing.T) {
	clearEnv(t)
	t.Setenv("PORT", "10000")
	t.Setenv("DB_SCHEMA", "forgecrm")
	t.Setenv("STATIC_DIR", "/app/public")
	t.Setenv("EMBED_WORKER", "true")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":10000" || cfg.DBSchema != "forgecrm" ||
		cfg.StaticDir != "/app/public" || !cfg.EmbedWorker {
		t.Fatalf("unexpected render config: %+v", cfg)
	}
}

func TestHTTPAddrWinsOverPort(t *testing.T) {
	clearEnv(t)
	t.Setenv("HTTP_ADDR", "127.0.0.1:9090")
	t.Setenv("PORT", "10000")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != "127.0.0.1:9090" {
		t.Fatalf("HTTP_ADDR should win, got %s", cfg.HTTPAddr)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	cases := []struct{ key, value string }{
		{"PORT", "abc"},
		{"PORT", "0"},
		{"PORT", "70000"},
		{"HTTP_ADDR", ":99999"},
		{"DB_SCHEMA", "ForgeCRM"},
		{"DB_SCHEMA", "forge-crm"},
		{"DB_SCHEMA", `forgecrm"; DROP TABLE users; --`},
		{"EMBED_WORKER", "yes-please"},
	}
	for _, tc := range cases {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(tc.key, tc.value)
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s=%q", tc.key, tc.value)
			}
		})
	}
}

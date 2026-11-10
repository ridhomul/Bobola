package config

import "testing"

func setAuthEnv(t *testing.T) {
	t.Helper()
	t.Setenv("CLERK_ISSUER", "https://clerk.example.test")
	t.Setenv("CLERK_JWKS_URL", "https://clerk.example.test/.well-known/jwks.json")
	t.Setenv("CLERK_AUTHORIZED_PARTIES", "http://127.0.0.1:8090, http://localhost:8090")
	t.Setenv("CLERK_AUDIENCE", "")
	t.Setenv("INTERNAL_SERVICE_TOKEN", "internal-service")
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("SERVICE_NAME", "")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_contract")
	setAuthEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ServiceName != "contract" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "contract")
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want %d", cfg.Port, 8080)
	}
	if cfg.PlayerServiceURL != "http://player:8080" {
		t.Errorf("PlayerServiceURL = %q, want http://player:8080", cfg.PlayerServiceURL)
	}
	if cfg.DatabaseURL == "" {
		t.Error("DatabaseURL is empty")
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("SERVICE_NAME", "contract-test")
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_contract")
	setAuthEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ServiceName != "contract-test" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "contract-test")
	}
	if cfg.Port != 9090 {
		t.Errorf("Port = %d, want %d", cfg.Port, 9090)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_contract")
	setAuthEnv(t)

	for _, port := range []string{"not-a-number", "0", "-1", "70000"} {
		t.Run(port, func(t *testing.T) {
			t.Setenv("PORT", port)

			if _, err := Load(); err == nil {
				t.Fatalf("Load() with PORT=%q succeeded, want error", port)
			}
		})
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	setAuthEnv(t)

	if _, err := Load(); err == nil {
		t.Fatal("Load() without DATABASE_URL succeeded, want error")
	}
}

func TestLoadRequiresClerkConfiguration(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos")
	setAuthEnv(t)

	for _, variable := range []string{
		"CLERK_ISSUER",
		"CLERK_JWKS_URL",
		"CLERK_AUTHORIZED_PARTIES",
	} {
		t.Run(variable, func(t *testing.T) {
			setAuthEnv(t)
			t.Setenv(variable, "")

			if _, err := Load(); err == nil {
				t.Fatalf("Load() without %s succeeded, want error", variable)
			}
		})
	}
}

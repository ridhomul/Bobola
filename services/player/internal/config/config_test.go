package config

import "testing"

func setAuthEnv(t *testing.T) {
	t.Helper()
	t.Setenv("CLERK_ISSUER", "https://clerk.example.test")
	t.Setenv("CLERK_JWKS_URL", "https://clerk.example.test/.well-known/jwks.json")
	t.Setenv("CLERK_AUTHORIZED_PARTIES", "http://127.0.0.1:8090, http://localhost:8090")
	t.Setenv("CLERK_AUDIENCE", "")
	t.Setenv("INTERNAL_PERFORMANCE_TOKEN", "internal-performance")
	t.Setenv("INTERNAL_MEDICAL_TOKEN", "internal-medical")
	t.Setenv("INTERNAL_CONTRACT_TOKEN", "internal-contract")
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("SERVICE_NAME", "")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_player")
	setAuthEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ServiceName != "player" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "player")
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want %d", cfg.Port, 8080)
	}
	if cfg.DatabaseURL == "" {
		t.Error("DatabaseURL is empty")
	}
	if cfg.ProfilePhotoDir != "data/profile-photos" {
		t.Errorf("ProfilePhotoDir = %q", cfg.ProfilePhotoDir)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("SERVICE_NAME", "player-test")
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_player")
	setAuthEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ServiceName != "player-test" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "player-test")
	}
	if cfg.Port != 9090 {
		t.Errorf("Port = %d, want %d", cfg.Port, 9090)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_player")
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
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_player")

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

func TestLoadParsesAuthorizedParties(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/fcos_player")
	setAuthEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.ClerkParties) != 2 {
		t.Fatalf("ClerkParties = %v, want 2 entries", cfg.ClerkParties)
	}
	if cfg.ClerkParties[0] != "http://127.0.0.1:8090" || cfg.ClerkParties[1] != "http://localhost:8090" {
		t.Errorf("ClerkParties = %v", cfg.ClerkParties)
	}
}

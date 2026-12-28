package database

import (
	"strings"
	"testing"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
)

func TestEnsureDatabaseExists_Validation(t *testing.T) {
	tests := []struct {
		name      string
		dbName    string
		shouldErr bool
	}{
		{"valid standard", "lumistudio_go_service", false},
		{"valid alphanumeric", "db123_prod", false},
		{"invalid with backtick", "db`name", true},
		{"invalid with semicolon", "db;DROP TABLE users;--", true},
		{"invalid with space", "db name", true},
		{"invalid with hyphen", "db-name", true},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				DBName: tt.dbName,
				DBHost: "127.0.0.1",
				DBPort: "99999", // Invalid port so network connection fails fast if validation passes
			}
			err := ensureDatabaseExists(cfg)
			if tt.shouldErr {
				if err == nil {
					t.Fatalf("expected error for dbName %q, got nil", tt.dbName)
				}
				expectedSubstr := "invalid database name"
				if !strings.Contains(err.Error(), expectedSubstr) {
					t.Fatalf("expected error containing %q, got %q", expectedSubstr, err.Error())
				}
			}
		})
	}
}

func TestValidateInitialAdminSeedConfig(t *testing.T) {
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "production", AdminPassword: "adminpassword123"}); err == nil {
		t.Fatal("expected error when seeding default password in production")
	}
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "production", AdminPassword: ""}); err == nil {
		t.Fatal("expected error when seeding empty password in production")
	}
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "production", AdminPassword: "StrongProdPassword!2026"}); err != nil {
		t.Fatalf("expected strong production password to pass, got: %v", err)
	}
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "development", AdminPassword: "adminpassword123"}); err != nil {
		t.Fatalf("expected default dev password to pass in development, got: %v", err)
	}
}

func TestBuildDSN_MultiStatementsIsolation(t *testing.T) {
	cfg := &config.Config{
		DBUser:     "app",
		DBPassword: "secret",
		DBHost:     "127.0.0.1",
		DBPort:     "3306",
		DBName:     "lumistudio",
	}

	migDSN := buildDSN(cfg, true)
	if !strings.Contains(migDSN, "multiStatements=true") {
		t.Fatalf("expected migration DSN to include multiStatements=true, got %q", migDSN)
	}

	runtimeDSN := buildDSN(cfg, false)
	if !strings.Contains(runtimeDSN, "multiStatements=false") {
		t.Fatalf("expected runtime DSN to include multiStatements=false, got %q", runtimeDSN)
	}
}

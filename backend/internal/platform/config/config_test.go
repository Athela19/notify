package config

import (
	"strings"
	"testing"
)

func TestLoadRejectsSmokeDevicesInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ENGINE_SMOKE_DEVICE_IDS", "11111111-1111-1111-1111-111111111111")
	t.Setenv("OTP_PEPPER", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "ENGINE_SMOKE_DEVICE_IDS") {
		t.Fatalf("want production smoke rejection, got %v", err)
	}
}

func TestLoadAllowsSmokeDevicesOutsideProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "development")
	t.Setenv("ENGINE_SMOKE_DEVICE_IDS", "11111111-1111-1111-1111-111111111111")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.EngineSmokeDevices) != 1 {
		t.Fatalf("smoke devices=%v", cfg.EngineSmokeDevices)
	}
}

func TestSwaggerDisabledByDefault(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "development")
	t.Setenv("SWAGGER_ENABLED", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SwaggerEnabled {
		t.Fatal("SWAGGER_ENABLED harus false secara default")
	}
}

func TestSwaggerCanBeEnabled(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "development")
	t.Setenv("SWAGGER_ENABLED", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SwaggerEnabled {
		t.Fatal("SWAGGER_ENABLED=true tidak terbaca")
	}
}

func TestEnginePollIntervalDefaultAndBounds(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "development")
	t.Setenv("ENGINE_POLL_INTERVAL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EnginePollInterval.String() != "200ms" {
		t.Fatalf("ENGINE_POLL_INTERVAL default = %v, ingin 200ms", cfg.EnginePollInterval)
	}

	t.Setenv("ENGINE_POLL_INTERVAL", "250ms")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EnginePollInterval.String() != "250ms" {
		t.Fatalf("ENGINE_POLL_INTERVAL = %v, ingin 250ms", cfg.EnginePollInterval)
	}

	t.Setenv("ENGINE_POLL_INTERVAL", "50ms")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "ENGINE_POLL_INTERVAL") {
		t.Fatalf("want ENGINE_POLL_INTERVAL lower bound rejection, got %v", err)
	}

	t.Setenv("ENGINE_POLL_INTERVAL", "2m")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "ENGINE_POLL_INTERVAL") {
		t.Fatalf("want ENGINE_POLL_INTERVAL upper bound rejection, got %v", err)
	}
}

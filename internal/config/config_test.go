package config

import "testing"

func TestLoadConfigFromEnvironment(t *testing.T) {
	t.Setenv("LAKE_DATABASE_HOST", "mysql-env")
	t.Setenv("LAKE_DATABASE_PORT", "3307")
	t.Setenv("LAKE_DATABASE_USER", "lake-env")
	t.Setenv("LAKE_DATABASE_PASSWORD", "secret")
	t.Setenv("LAKE_DATABASE_DBNAME", "lake_env")
	t.Setenv("LAKE_FUYAO_API_KEY", "test-key")
	t.Setenv("LAKE_CHAN_SERVICE_URL", "http://chan-env:9081")

	cfg, err := LoadConfig("/path/that/does/not/exist.yaml")
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.Database.Host != "mysql-env" || cfg.Database.Port != 3307 {
		t.Fatalf("unexpected database config: %#v", cfg.Database)
	}
	if cfg.Database.User != "lake-env" || cfg.Database.DBName != "lake_env" {
		t.Fatalf("unexpected database identity: %#v", cfg.Database)
	}
	if cfg.Fuyao.APIKey != "test-key" {
		t.Fatalf("Fuyao API key = %q", cfg.Fuyao.APIKey)
	}
	if cfg.ChanService.URL != "http://chan-env:9081" {
		t.Fatalf("chan service URL = %q", cfg.ChanService.URL)
	}
}

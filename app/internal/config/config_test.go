package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("PORT", "")
	t.Setenv("DATA_DIR", "")
	t.Setenv("CORP_ID", "")
	t.Setenv("AGENT_ID", "")
	t.Setenv("SECRET", "")
	t.Setenv("SYNC_INTERVAL_MINUTES", "")
	t.Setenv("RETENTION_DAYS", "")
	t.Setenv("ENABLE_FILE_BACKUP", "")

	cfg := Load()

	if cfg.AppEnv != "production" {
		t.Fatalf("expected default APP_ENV=production, got %q", cfg.AppEnv)
	}
	if cfg.Port != 18080 {
		t.Fatalf("expected default PORT=18080, got %d", cfg.Port)
	}
	if cfg.DataDir != "/data" {
		t.Fatalf("expected default DATA_DIR=/data, got %q", cfg.DataDir)
	}
	if cfg.SyncIntervalMinutes != 5 {
		t.Fatalf("expected default SYNC_INTERVAL_MINUTES=5, got %d", cfg.SyncIntervalMinutes)
	}
	if cfg.RetentionDays != 365 {
		t.Fatalf("expected default RETENTION_DAYS=365, got %d", cfg.RetentionDays)
	}
	if cfg.EnableFileBackup != true {
		t.Fatalf("expected default ENABLE_FILE_BACKUP=true, got %v", cfg.EnableFileBackup)
	}
}

func TestLoadFromEnvAndFallbackOnInvalid(t *testing.T) {
	t.Setenv("APP_ENV", "debug")
	t.Setenv("PORT", "19090")
	t.Setenv("DATA_DIR", "/tmp/wecom")
	t.Setenv("CORP_ID", "ww1")
	t.Setenv("AGENT_ID", "100001")
	t.Setenv("SECRET", "sec")
	t.Setenv("SYNC_INTERVAL_MINUTES", "x")
	t.Setenv("RETENTION_DAYS", "bad")
	t.Setenv("ENABLE_FILE_BACKUP", "nope")

	cfg := Load()

	if cfg.AppEnv != "debug" || cfg.Port != 19090 || cfg.DataDir != "/tmp/wecom" {
		t.Fatalf("unexpected runtime values: %+v", cfg)
	}
	if cfg.CorpID != "ww1" || cfg.AgentID != "100001" || cfg.Secret != "sec" {
		t.Fatalf("unexpected credential values: %+v", cfg)
	}
	if cfg.SyncIntervalMinutes != 5 {
		t.Fatalf("expected invalid SYNC_INTERVAL_MINUTES fallback to 5, got %d", cfg.SyncIntervalMinutes)
	}
	if cfg.RetentionDays != 365 {
		t.Fatalf("expected invalid RETENTION_DAYS fallback to 365, got %d", cfg.RetentionDays)
	}
	if cfg.EnableFileBackup != true {
		t.Fatalf("expected invalid ENABLE_FILE_BACKUP fallback to true, got %v", cfg.EnableFileBackup)
	}
}

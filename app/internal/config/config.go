package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppEnv              string
	Port                int
	DataDir             string
	CorpID              string
	AgentID             string
	Secret              string
	SyncIntervalMinutes int
	RetentionDays       int
	EnableFileBackup    bool
}

func Load() Config {
	return Config{
		AppEnv:              getEnv("APP_ENV", "production"),
		Port:                getInt("PORT", 18080),
		DataDir:             getEnv("DATA_DIR", "/data"),
		CorpID:              getEnv("CORP_ID", ""),
		AgentID:             getEnv("AGENT_ID", ""),
		Secret:              getEnv("SECRET", ""),
		SyncIntervalMinutes: getInt("SYNC_INTERVAL_MINUTES", 5),
		RetentionDays:       getInt("RETENTION_DAYS", 365),
		EnableFileBackup:    getBool("ENABLE_FILE_BACKUP", true),
	}
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

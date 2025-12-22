package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ServerAddress          string
	TorrentStorageDir      string
	ZipStorageDir          string
	SupabaseURL            string
	SupabaseAudience       string
	SupabaseAnonKey        string
	SupabaseServiceRoleKey string
	SupabaseJWTSecret      string
}

var current *Config

func Load() (*Config, error) {
	supabaseURL := strings.TrimSuffix(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")

	cfg := &Config{
		ServerAddress:          envOrDefault("SERVER_ADDRESS", ":8080"),
		TorrentStorageDir:      envOrDefault("TORRENT_STORAGE_DIR", "internal/storage/torrents"),
		ZipStorageDir:          envOrDefault("ZIP_STORAGE_DIR", "internal/storage/zips"),
		SupabaseURL:            supabaseURL,
		SupabaseAudience:       envOrDefault("SUPABASE_AUDIENCE", "authenticated"),
		SupabaseAnonKey:        os.Getenv("SUPABASE_ANON_KEY"),
		SupabaseServiceRoleKey: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		SupabaseJWTSecret:      os.Getenv("SUPABASE_JWT_SECRET"),
	}

	if cfg.SupabaseURL == "" {
		return nil, fmt.Errorf("SUPABASE_URL must be set")
	}
	if cfg.SupabaseAnonKey == "" {
		return nil, fmt.Errorf("SUPABASE_ANON_KEY must be set")
	}
	if cfg.SupabaseJWTSecret == "" {
		return nil, fmt.Errorf("SUPABASE_JWT_SECRET must be set")
	}

	current = cfg

	return cfg, nil
}

func Current() *Config {
	return current
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

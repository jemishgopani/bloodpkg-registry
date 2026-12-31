package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port            int
	DatabaseURL     string
	PublicBaseURL   string
	AllowedOrigins  []string
	WorkerEnabled   bool
	WorkerPollEvery time.Duration
	SyncEnabled     bool
	SyncInterval    time.Duration
	SyncBatchSize   int
	SyncPollEvery   time.Duration
	GitHubToken     string
	GitHubAPIBase   string
	TurnstileSecret    string
	IPHashSalt         string
	ResendAPIKey       string
	ResendFrom         string
	AdminEmails        []string
	AdminNotifyEmails  []string
	AdminSessionSecret string
}

func Load() Config {
	originsRaw := envOr("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}

	return Config{
		Port:            envInt("PORT", envInt("API_PORT", 8080)),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		PublicBaseURL:   strings.TrimRight(envOr("PUBLIC_BASE_URL", "https://bloodpkg.com"), "/"),
		AllowedOrigins:  origins,
		WorkerEnabled:   envBool("WORKER_ENABLED", true),
		WorkerPollEvery: envDuration("WORKER_POLL_EVERY", 5*time.Second),
		SyncEnabled:     envBool("SYNC_ENABLED", true),
		SyncInterval:    envDuration("SYNC_INTERVAL", 6*time.Hour),
		SyncBatchSize:   clampInt(envInt("SYNC_BATCH_SIZE", 10), 1, 100),
		SyncPollEvery:   envDuration("SYNC_POLL_EVERY", 10*time.Minute),
		GitHubToken:     os.Getenv("GITHUB_TOKEN"),
		GitHubAPIBase:   strings.TrimRight(envOr("GITHUB_API_BASE", "https://api.github.com"), "/"),
		TurnstileSecret:    os.Getenv("TURNSTILE_SECRET"),
		IPHashSalt:         envOr("IP_HASH_SALT", "bloodpkg-dev-salt"),
		ResendAPIKey:       strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		ResendFrom:         envOr("RESEND_FROM", "onboarding@resend.dev"),
		AdminEmails:        parseEmailList(os.Getenv("ADMIN_EMAILS")),
		AdminNotifyEmails:  parseEmailList(os.Getenv("ADMIN_NOTIFY_EMAIL")),
		AdminSessionSecret: envOr("ADMIN_SESSION_SECRET", envOr("IP_HASH_SALT", "bloodpkg-dev-admin-secret")),
	}
}

func parseEmailList(raw string) []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range strings.Split(raw, ",") {
		e = strings.ToLower(strings.TrimSpace(e))
		if e != "" && !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	return out
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

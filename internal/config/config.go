// Package config reads runtime settings from environment variables.
package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr          string // HTTP listen address
	DatabaseURL   string // postgres://user:pass@host:5432/db?sslmode=disable
	MediaDir      string // where uploaded/imported photos and videos live
	SecureCookies bool   // set true behind HTTPS
	MaxUploadMB   int64
}

func Load() Config {
	return Config{
		Addr:          env("ADDR", ":8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://boutique:boutique@localhost:5432/boutique?sslmode=disable"),
		MediaDir:      env("MEDIA_DIR", "./data/media"),
		SecureCookies: envBool("SECURE_COOKIES", false),
		MaxUploadMB:   int64(envInt("MAX_UPLOAD_MB", 300)),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	if b, err := strconv.ParseBool(os.Getenv(key)); err == nil {
		return b
	}
	return def
}

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return def
}

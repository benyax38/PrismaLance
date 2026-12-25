// Package config carga la configuración desde variables de entorno.
package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppEnv string
	Port   string

	// DatabaseURL usa el rol de la aplicación (sujeto a RLS).
	DatabaseURL string
	// MigrationDatabaseURL usa el rol dueño del esquema; solo se usa para migrar.
	MigrationDatabaseURL string

	R2Endpoint        string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2Bucket          string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:               getenv("APP_ENV", "local"),
		Port:                 getenv("PORT", "8080"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		MigrationDatabaseURL: os.Getenv("MIGRATION_DATABASE_URL"),
		R2Endpoint:           os.Getenv("R2_ENDPOINT"),
		R2AccessKeyID:        os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey:    os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2Bucket:             os.Getenv("R2_BUCKET"),
	}

	var missing []string
	for name, value := range map[string]string{
		"DATABASE_URL":           cfg.DatabaseURL,
		"MIGRATION_DATABASE_URL": cfg.MigrationDatabaseURL,
		"R2_ENDPOINT":            cfg.R2Endpoint,
		"R2_ACCESS_KEY_ID":       cfg.R2AccessKeyID,
		"R2_SECRET_ACCESS_KEY":   cfg.R2SecretAccessKey,
		"R2_BUCKET":              cfg.R2Bucket,
	} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("faltan variables de entorno: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

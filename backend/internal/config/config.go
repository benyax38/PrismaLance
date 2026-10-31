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

	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:               getenv("APP_ENV", "local"),
		Port:                 getenv("PORT", "8080"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		MigrationDatabaseURL: os.Getenv("MIGRATION_DATABASE_URL"),
		MinioEndpoint:        os.Getenv("MINIO_ENDPOINT"),
		MinioAccessKey:       os.Getenv("MINIO_ACCESS_KEY"),
		MinioSecretKey:       os.Getenv("MINIO_SECRET_KEY"),
		MinioBucket:          getenv("MINIO_BUCKET", "vault"),
		MinioUseSSL:          os.Getenv("MINIO_USE_SSL") == "true",
	}

	var missing []string
	for name, value := range map[string]string{
		"DATABASE_URL":           cfg.DatabaseURL,
		"MIGRATION_DATABASE_URL": cfg.MigrationDatabaseURL,
		"MINIO_ENDPOINT":         cfg.MinioEndpoint,
		"MINIO_ACCESS_KEY":       cfg.MinioAccessKey,
		"MINIO_SECRET_KEY":       cfg.MinioSecretKey,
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

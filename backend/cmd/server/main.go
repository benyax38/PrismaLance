package main

import (
	"context"
	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"net/http"
	"os"
	"tendersecure/db"
	"tendersecure/internal/modules/identidad/handler"
	"tendersecure/internal/modules/identidad/service"
	"tendersecure/internal/platform/config"
	"tendersecure/internal/platform/database"
	"time"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	migrationURL := getenv("MIGRATION_DATABASE_URL", cfg.DatabaseURL)
	if err = database.Migrate(ctx, migrationURL, db.Migrations); err != nil {
		log.Fatal(err)
	}
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	h := handler.New(service.New(pool, time.Duration(cfg.SessionTTLHours)*time.Hour))
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.GET("/health", h.Health)
	auth := r.Group("/api/v1/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	log.Printf("backend listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

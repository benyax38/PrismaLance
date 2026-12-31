package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"tendersecure/internal/config"
	"tendersecure/internal/database"
	"tendersecure/internal/domain"
	"tendersecure/internal/handlers"
	"tendersecure/internal/infra/zitadel"
	"tendersecure/internal/jobs"
	"tendersecure/internal/middlewares"
	"tendersecure/internal/storage"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("el servidor terminó con error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := database.Migrate(ctx, cfg.MigrationDatabaseURL); err != nil {
		return err
	}
	slog.Info("migraciones aplicadas")

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	store, err := storage.New(cfg.R2Endpoint, cfg.R2AccessKeyID, cfg.R2SecretAccessKey, cfg.R2Bucket)
	if err != nil {
		return err
	}
	if err := store.Ping(ctx); err != nil {
		return fmt.Errorf("verificar bucket de R2: %w", err)
	}

	insecurePort := ""
	if cfg.AppEnv == "local" {
		insecurePort = os.Getenv("ZITADEL_PORT")
	}
	verifier, err := zitadel.New(ctx,
		os.Getenv("ZITADEL_DOMAIN"), insecurePort, os.Getenv("ZITADEL_KEY"))
	if err != nil {
		return fmt.Errorf("iniciar Zitadel: %w", err)
	}

	riverClient, err := jobs.NewClient(pool)
	if err != nil {
		return err
	}
	if err := riverClient.Start(ctx); err != nil {
		return err
	}

	if cfg.AppEnv != "local" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery(), middlewares.RequestID())

	api := router.Group("/api")
	api.GET("/health", (&handlers.HealthHandler{DB: pool, Storage: store}).Get)
	api.GET("/prueba", middlewares.Require(verifier, domain.CrearLicitacion),
		func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		slog.Info("servidor escuchando", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("error del servidor HTTP", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("apagando")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	return riverClient.Stop(shutdownCtx)
}

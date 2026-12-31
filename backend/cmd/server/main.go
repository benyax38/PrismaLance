package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"tendersecure/db"
	identidadhandler "tendersecure/internal/modules/identidad/handler"
	identidadrepo "tendersecure/internal/modules/identidad/repository"
	identidadservice "tendersecure/internal/modules/identidad/service"
	licithandler "tendersecure/internal/modules/licitaciones/handler"
	licitrepo "tendersecure/internal/modules/licitaciones/repository"
	licitservice "tendersecure/internal/modules/licitaciones/service"
	"tendersecure/internal/platform/config"
	"tendersecure/internal/platform/database"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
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

	identidadH := identidadhandler.NewIdentidadHandler(
		identidadservice.NewIdentidadService(
			identidadrepo.NewIdentidadRepository(pool),
			time.Duration(cfg.SessionTTLHours)*time.Hour,
		),
	)
	licitH := licithandler.NewLicitacionHandler(
		licitservice.NewLicitacionService(
			licitrepo.NewLicitacionRepository(pool),
		),
	)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.GET("/health", identidadH.Health)

	authGroup := r.Group("/api/v1/auth")
	authGroup.POST("/register", identidadH.Register)
	authGroup.POST("/login", identidadH.Login)

	r.GET("/api/v1/usuarios", identidadH.ListUsers)
	r.GET("/api/v1/usuarios/:id", identidadH.GetUserByID)

	lic := r.Group("/api/v1/licitaciones")
	{
		lic.POST("", licitH.Create)
		lic.GET("", licitH.List)
		lic.GET("/:id", licitH.GetDetalle)
		lic.GET("/:id/invitaciones", licitH.ListInvitaciones)
		lic.PUT("/:id", licitH.UpdateDraft)
		lic.POST("/:id/requisitos", licitH.AddRequisito)
		lic.POST("/:id/invitaciones", licitH.InviteProveedor)
		lic.POST("/:id/publicar", licitH.Publish)
		lic.PATCH("/:id/estado", licitH.ChangeEstado)
		lic.PATCH("/:id/invitacion", licitH.RespondInvitacion)
	}

	log.Printf("backend listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

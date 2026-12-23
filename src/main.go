package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "ambanistrasi/docs"
	"ambanistrasi/src/config"
	"ambanistrasi/src/container"
	"ambanistrasi/src/database"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/routes"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Ambanistrasi API
// @version         1.0
// @description     Backend sistem administrasi pembelajaran & supervisi guru.
// @BasePath        /api
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("gagal memuat konfigurasi: %v", err)
	}

	helper.InitValidator()

	db, err := database.InitPostgres(cfg.DB)
	if err != nil {
		log.Fatalf("gagal inisialisasi postgres: %v", err)
	}

	rdb, err := database.InitRedis(cfg.Redis)
	if err != nil {
		log.Fatalf("gagal inisialisasi redis: %v", err)
	}

	if cfg.App.AutoMigrate {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("gagal menjalankan migrasi: %v", err)
		}

		if err := database.SeedComponents(db); err != nil {
			log.Fatalf("gagal mengisi komponen awal: %v", err)
		}
	}

	if cfg.App.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	app := gin.New()
	app.Use(
		gin.Logger(),
		middleware.Recovery(),
		middleware.CORS(cfg.CORS),
		middleware.ErrorHandler(),
	)
	app.MaxMultipartMemory = 8 << 20

	for _, dir := range []string{"uploads/school", "uploads/avatars"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatalf("gagal menyiapkan folder uploads: %v", err)
		}
	}
	app.Static("/uploads", "./uploads")

	c := container.New(cfg, db, rdb)
	authMiddleware := middleware.NewAuthMiddleware(c.JWT)

	routes.Register(app, c, authMiddleware)

	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	srv := &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           app,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("%s berjalan di port %s (%s)", cfg.App.Name, cfg.App.Port, cfg.App.Env)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("gagal menjalankan server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("mematikan server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server gagal shutdown dengan rapi: %v", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}

	_ = rdb.Close()

	log.Println("server berhenti")
}

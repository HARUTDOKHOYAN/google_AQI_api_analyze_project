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

	_ "github.com/aircase/api-service/docs"
	"github.com/aircase/api-service/internal/config"
	"github.com/aircase/api-service/internal/db"
	"github.com/aircase/api-service/internal/external/google"
	"github.com/aircase/api-service/internal/handler"
	"github.com/aircase/api-service/internal/repository"
	"github.com/aircase/api-service/internal/router"
	"github.com/aircase/api-service/internal/service"
)

// @title           AirCase API Service
// @version         1.0
// @description     Fetches Google Maps Platform data and persists it per user. Auth is delegated to auth-service via token introspection.

// @contact.name   API Support
// @contact.email  harutyun.dokhoyan@picsart.com

// @license.name  MIT

// @host      localhost:8082
// @BasePath  /

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and your JWT, e.g. "Bearer eyJhbGci...".

func main() {
	cfg := config.Load()

	// Connect to MongoDB.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	client, err := db.Connect(ctx, cfg)
	cancel()
	if err != nil {
		log.Fatalf("mongo: %v", err)
	}
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("mongo disconnect: %v", err)
		}
	}()
	log.Printf("connected to MongoDB database %q", cfg.MongoDB)

	// Ensure the domain collection indexes exist.
	initCtx, initCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer initCancel()
	mongoDB := client.Database(cfg.MongoDB)
	if err := db.EnsureIndexes(initCtx, mongoDB); err != nil {
		log.Fatalf("db: ensure indexes: %v", err)
	}

	// External-API ingestion graph: Google client + repository -> service -> handler.
	googleClient := google.NewClient(cfg.GoogleAPIKey)
	airQualitySvc := service.NewAirQualityService(googleClient, repository.NewAirQualityRepository(mongoDB))
	weatherSvc := service.NewWeatherService(googleClient, repository.NewWeatherRepository(mongoDB))
	routeSvc := service.NewRouteService(googleClient, repository.NewRouteRepository(mongoDB))
	locationSvc := service.NewLocationService(googleClient, repository.NewLocationRepository(mongoDB))
	environmentalSvc := service.NewEnvironmentalContextService(googleClient, repository.NewEnvironmentalContextRepository(mongoDB))
	ingestHandler := handler.NewIngestHandler(airQualitySvc, weatherSvc, routeSvc, locationSvc, environmentalSvc)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(cfg, ingestHandler),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the server in a goroutine so it doesn't block graceful shutdown.
	go func() {
		log.Printf("api-service listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for an interrupt signal to gracefully shut down the server.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	log.Println("server stopped")
}

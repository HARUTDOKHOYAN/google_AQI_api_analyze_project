package router

import (
	"github.com/aircase/api-service/internal/config"
	"github.com/aircase/api-service/internal/handler"
	"github.com/aircase/api-service/internal/middleware"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
)

// New builds the Gin engine with all api-service routes and middleware registered.
func New(cfg *config.Config, ingestHandler *handler.IngestHandler) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Swagger UI, served at /swagger/index.html.
	r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))

	// Health check.
	r.GET("/health", handler.Health)

	// Protected API group — every route below requires a token that auth-service
	// confirms via introspection.
	v1 := r.Group("/api/v1")
	v1.Use(middleware.Introspect(cfg))
	{
		v1.GET("/ping", handler.Ping)

		// External-API ingestion: fetch from Google and persist to MongoDB.
		ingest := v1.Group("/ingest")
		{
			ingest.POST("/air-quality", ingestHandler.IngestAirQuality)
			ingest.POST("/weather", ingestHandler.IngestWeather)
			ingest.POST("/route", ingestHandler.IngestRoute)
			ingest.POST("/location", ingestHandler.IngestLocation)
			ingest.POST("/environmental", ingestHandler.IngestEnvironmental)
		}
	}

	return r
}

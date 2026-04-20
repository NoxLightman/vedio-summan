package main

import (
	"fmt"
	"log"
	"vedio-summan/config"
	"vedio-summan/internal/handler"
	"vedio-summan/internal/middleware"
	"vedio-summan/pkg/database"
	"vedio-summan/pkg/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize configuration
	config.Init()
	cfg := config.Settings

	// Initialize database
	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Println("Database initialized successfully")

	// Initialize storage
	storage.Init(cfg)
	log.Println("Storage initialized successfully")

	// Set Gin mode
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin app
	app := gin.New()

	// Apply middleware
	app.Use(middleware.Recovery())
	app.Use(middleware.Logger())
	app.Use(middleware.CORS(cfg.CORSOrigins))

	// Initialize handlers
	videoHandler := handler.NewVideoHandler()
	jobHandler := handler.NewJobHandler()
	summaryHandler := handler.NewSummaryHandler()
	healthHandler := handler.NewHealthHandler()
	platformHandler := handler.NewPlatformHandler()

	// Seed default platforms
	platformHandler.SeedPlatforms()

	// API routes
	v1 := app.Group("/api/v1")
	{
		// Health
		v1.GET("/health", healthHandler.HealthCheck)
		v1.GET("/health/ready", healthHandler.ReadinessCheck)

		// Videos
		videos := v1.Group("/videos")
		{
			videos.POST("/upload", videoHandler.UploadVideo)
			videos.POST("/url", videoHandler.SubmitURL)
			videos.GET("/info", videoHandler.GetVideoInfo)
			videos.GET("/proxy/thumbnail", videoHandler.ProxyThumbnail)
			videos.GET("/thumbnail/:video_id", videoHandler.GetLocalThumbnail)
			videos.POST("/cookie", videoHandler.UploadCookie)
			videos.GET("/:video_id", videoHandler.GetVideo)
			videos.GET("/:video_id/download", videoHandler.DownloadVideo)
			videos.DELETE("/:video_id", videoHandler.DeleteVideo)
			videos.GET("", videoHandler.ListVideos)
		}

		// Cookies
		cookies := v1.Group("/cookies")
		{
			cookies.GET("", videoHandler.ListCookies)
			cookies.DELETE("/:platform", videoHandler.DeleteCookie)
			cookies.POST("/validate", videoHandler.ValidateCookie)
		}

		// Jobs
		jobs := v1.Group("/jobs")
		{
			jobs.GET("/:job_id", jobHandler.GetJobStatus)
			jobs.GET("/:job_id/stream", jobHandler.StreamJobStatus)
		}

		// Summaries
		summaries := v1.Group("/summaries")
		{
			summaries.GET("/:video_id", summaryHandler.GetSummary)
		}

		// Platforms
		platforms := v1.Group("/platforms")
		{
			platforms.GET("", platformHandler.ListPlatforms)
			platforms.GET("/:name", platformHandler.GetPlatform)
			platforms.POST("", platformHandler.CreatePlatform)
			platforms.PUT("/:name", platformHandler.UpdatePlatform)
			platforms.DELETE("/:name", platformHandler.DeletePlatform)
		}
	}

	// Start server
	addr := fmt.Sprintf(":8080")
	log.Printf("Server starting on %s", addr)
	if err := app.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

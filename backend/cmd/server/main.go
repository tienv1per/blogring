package main

import (
	"context"
	"log"
	"os"

	"github.com/blogring/backend/internal/config"
	"github.com/blogring/backend/internal/database"
	"github.com/blogring/backend/internal/handlers"
	"github.com/blogring/backend/internal/middleware"
	"github.com/blogring/backend/internal/migrations"
	"github.com/blogring/backend/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Printf("Config file not found, using defaults: %v", err)
		cfg = config.LoadFromDefaults()
	}

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Initialize MySQL
	db, err := database.NewMySQL(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}

	// Run seeds
	if err := migrations.RunSeeds(db); err != nil {
		log.Printf("Warning: seed error: %v", err)
	}

	// Initialize Redis
	redisClient, err := database.NewRedis(&cfg.Redis)
	if err != nil {
		log.Printf("Warning: Redis connection failed: %v", err)
	}

	// Initialize ElasticSearch
	esClient, err := database.NewElasticSearch(&cfg.ElasticSearch)
	if err != nil {
		log.Printf("Warning: ElasticSearch connection failed: %v", err)
	}

	// Initialize services
	authService := services.NewAuthService(db, &cfg.JWT)
	postService := services.NewPostService(db)

	var cacheService *services.CacheService
	if redisClient != nil {
		cacheService = services.NewCacheService(redisClient)
	}

	var searchService *services.SearchService
	if esClient != nil {
		searchService = services.NewSearchService(esClient)
		if err := searchService.EnsureIndex(context.Background()); err != nil {
			log.Printf("Warning: Failed to ensure ES index: %v", err)
		}
	}

	var imageService *services.ImageService
	imageService, err = services.NewImageService(&cfg.MinIO)
	if err != nil {
		log.Printf("Warning: MinIO connection failed: %v", err)
	} else {
		if err := imageService.EnsureBucket(context.Background()); err != nil {
			log.Printf("Warning: Failed to ensure MinIO bucket: %v", err)
		}
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	postHandler := handlers.NewPostHandler(postService)
	seriesHandler := handlers.NewSeriesHandler(db)
	tagHandler := handlers.NewTagHandler(db)
	categoryHandler := handlers.NewCategoryHandler(db)

	var searchHandler *handlers.SearchHandler
	if searchService != nil {
		searchHandler = handlers.NewSearchHandler(searchService)
	}

	var imageHandler *handlers.ImageHandler
	if imageService != nil {
		imageHandler = handlers.NewImageHandler(imageService)
	}

	// Setup router
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	if cacheService != nil {
		r.Use(middleware.CacheMiddleware(cacheService))
	}

	// Health check
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "blogring-api"})
	})

	// === PUBLIC routes (Reader) ===
	api := r.Group("/api")
	{
		api.GET("/posts", postHandler.List)
		api.GET("/posts/featured", postHandler.ListFeatured)
		api.GET("/posts/:slug", postHandler.GetBySlug)
		api.GET("/series", seriesHandler.List)
		api.GET("/series/:slug", seriesHandler.GetBySlug)
		api.GET("/tags", tagHandler.List)
		api.GET("/categories", categoryHandler.List)

		if searchHandler != nil {
			api.GET("/search", searchHandler.Search)
		}
	}

	// === AUTH routes ===
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", authHandler.Login)
	}

	// === ADMIN routes (JWT required) ===
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(authService))
	{
		// Profile
		admin.GET("/profile", authHandler.GetProfile)

		// Accounts
		admin.POST("/accounts", authHandler.CreateAdmin)
		admin.GET("/accounts", authHandler.ListAdmins)

		// Posts
		admin.POST("/posts", postHandler.Create)
		admin.PUT("/posts/:id", postHandler.Update)
		admin.DELETE("/posts/:id", postHandler.Delete)
		admin.GET("/posts", postHandler.ListByAdmin)
		admin.GET("/posts/:id", postHandler.GetByID)
		admin.GET("/posts/:id/versions", postHandler.GetVersions)

		// Series
		admin.POST("/series", seriesHandler.Create)
		admin.PUT("/series/:id", seriesHandler.Update)

		// Tags & Categories
		admin.POST("/tags", tagHandler.Create)
		admin.POST("/categories", categoryHandler.Create)

		// Images
		if imageHandler != nil {
			admin.POST("/upload", imageHandler.Upload)
		}
	}

	// Start server
	port := cfg.Server.Port
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	log.Printf("BlogRing API starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

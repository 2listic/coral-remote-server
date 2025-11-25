// @title Coral Remote Server API
// @version 1.0
// @description API for managing projects and user sharing
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"coral-remote-server/auth"
	"coral-remote-server/database"
	"coral-remote-server/handlers"
	"coral-remote-server/middleware"
	"log"
	"os"

	_ "coral-remote-server/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// Set Gin mode based on environment variable
	// Default to "debug" mode for development, "release" for production
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize the database connection
	// Use "coral.db" as the default database file name
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "coral.db"
	}

	// Create database connection and initialize schema
	db, err := database.NewDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Set JWT secret from environment variable for security
	// In production, always use a secure, randomly generated secret
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret != "" {
		auth.SetJWTSecret(jwtSecret)
	} else {
		log.Println("Warning: Using default JWT secret. Set JWT_SECRET environment variable for production.")
	}

	// Initialize Gin router with middleware
	r := gin.New()

	// Add global middleware
	r.Use(middleware.LoggingMiddleware())       // Log all HTTP requests
	r.Use(middleware.ErrorHandlingMiddleware()) // Handle panics gracefully
	r.Use(middleware.CORSMiddleware())          // Enable CORS for web clients

	// Load HTML templates
	r.LoadHTMLGlob("static/pages/*.html")

	// Serve static files
	r.Static("/static", "./static")

	// Frontend routes
	// Serve dashboard page
	r.GET("/", func(c *gin.Context) {
		// Always serve the dashboard page - let the frontend handle auth checks
		c.HTML(200, "index.html", gin.H{
			"title": "Dashboard - Coral Remote Server",
		})
	})

	// Serve login page
	r.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.html", gin.H{
			"title": "Login - Coral Remote Server",
		})
	})

	// Serve profile page (protected)
	r.GET("/profile", func(c *gin.Context) {
		c.HTML(200, "profile.html", gin.H{
			"title": "Profile - Coral Remote Server",
		})
	})

	// Serve project detail page (protected)
	r.GET("/project/:id", func(c *gin.Context) {
		c.HTML(200, "project.html", gin.H{
			"title": "Project Detail - Coral Remote Server",
		})
	})

	// Health check endpoint (no authentication required)
	r.GET("/alive", func(c *gin.Context) {
		// Check database health
		dbHealthy := db.HealthCheck()

		// Get database statistics
		stats, err := db.GetDBStats()
		if err != nil {
			c.JSON(500, gin.H{
				"status": "unhealthy",
				"error":  "Failed to get database stats",
			})
			return
		}

		c.JSON(200, gin.H{
			"status": "healthy",
			"database": gin.H{
				"connected": dbHealthy,
				"stats":     stats,
			},
		})
	})

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Create API router group
	api := r.Group("/api")

	// Initialize handlers
	userHandler := handlers.NewUserHandler(db)
	projectHandler := handlers.NewProjectHandler(db)
	sharingHandler := handlers.NewSharingHandler(db)

	// Public routes (no authentication required)
	public := api.Group("/users")
	{
		public.POST("/register", userHandler.Register) // Register a new user
		public.POST("/login", userHandler.Login)       // Login and get JWT token
	}

	// Protected routes (authentication required)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware()) // Apply JWT authentication middleware
	{
		// User management routes
		users := protected.Group("/users")
		{
			users.GET("/profile", userHandler.GetProfile)    // Get current user profile
			users.PUT("/profile", userHandler.UpdateProfile) // Update current user profile
		}

		// Project management routes
		projects := protected.Group("/projects")
		{
			projects.POST("", projectHandler.CreateProject)       // Create a new project
			projects.GET("", projectHandler.GetProjects)          // Get all accessible projects
			projects.GET("/:id", projectHandler.GetProject)       // Get a specific project
			projects.PUT("/:id", projectHandler.UpdateProject)    // Update a project
			projects.DELETE("/:id", projectHandler.DeleteProject) // Delete a project

			// Project sharing routes
			projects.POST("/:id/share", sharingHandler.ShareProject)                   // Share project with user
			projects.PUT("/:id/share/:userId", sharingHandler.UpdateProjectPermission) // Update user permission
			projects.DELETE("/:id/share/:userId", sharingHandler.UnshareProject)       // Remove user access
			projects.GET("/:id/shares", sharingHandler.GetProjectShares)               // Get all project shares
		}

		// User search for sharing
		protected.GET("/users/search", sharingHandler.SearchUsers) // Search users to share with
	}

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start the server
	log.Printf("Starting server on port %s", port)
	log.Printf("Database file: %s", dbPath)
	log.Printf("API endpoints:")
	log.Printf("  Health check: GET /alive")
	log.Printf("  User registration: POST /api/users/register")
	log.Printf("  User login: POST /api/users/login")
	log.Printf("  Protected endpoints require Authorization: Bearer <token> header")

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

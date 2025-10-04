package main

import (
	"log"
	"os"

	"github.com/example/dbconnectionpool-demo/config"
	"github.com/example/dbconnectionpool-demo/controller"
	"github.com/example/dbconnectionpool-demo/database"
	"github.com/example/dbconnectionpool-demo/repository"
	"github.com/example/dbconnectionpool-demo/service"
	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting Connection Pool Demo Application...")

	// Load configuration
	cfg := config.Load()
	cfg.Print()

	// Initialize database
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	// Initialize repository
	productRepo := repository.NewProductRepository(database.GetDB())

	// Initialize services
	productService := service.NewProductService(productRepo, cfg)
	mockAPIService := service.NewMockAPIService(cfg)

	// Initialize controllers
	productController := controller.NewProductController(productService, mockAPIService)
	monitoringController := controller.NewMonitoringController()
	dashboardController := controller.NewDashboardController()

	// Setup router
	router := setupRouter(productController, monitoringController, dashboardController)

	// Start server
	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("API Base URL: http://localhost:%s/api", port)
	log.Printf("Health Check: http://localhost:%s/api/products/health", port)
	log.Printf("Monitoring: http://localhost:%s/api/monitoring/hikari", port)
	log.Printf("Dashboard: http://localhost:%s/dashboard/hikari", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(productController *controller.ProductController, monitoringController *controller.MonitoringController, dashboardController *controller.DashboardController) *gin.Engine {
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API routes
	api := router.Group("/api")
	{
		// Product endpoints
		products := api.Group("/products")
		{
			products.GET("/health", productController.Health)
			products.POST("", productController.CreateProduct)
			products.GET("", productController.GetAllProducts)
			products.GET("/:id", productController.GetProductByID)
			products.POST("/:id/process", productController.ProcessProduct)
			products.DELETE("/:id", productController.DeleteProduct)
		}

		// Monitoring endpoints
		monitoring := api.Group("/monitoring")
		{
			monitoring.GET("/health", monitoringController.Health)
			monitoring.GET("/hikari", monitoringController.GetHikariMetrics)
			monitoring.GET("/hikari/details", monitoringController.GetHikariDetailsMap)
			monitoring.GET("/hikari/status", monitoringController.GetQuickStatus)
			monitoring.GET("/hikari/stream", monitoringController.StreamHikariMetrics)
		}
	}

	// Dashboard routes
	dashboard := router.Group("/dashboard")
	{
		dashboard.GET("/hikari", dashboardController.HikariDashboard)
	}

	// Root health check
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Connection Pool Demo API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	return router
}

func init() {
	// Load .env file if it exists (optional, for development)
	if _, err := os.Stat("application.properties"); err == nil {
		log.Println("Loading configuration from application.properties")
	}
}

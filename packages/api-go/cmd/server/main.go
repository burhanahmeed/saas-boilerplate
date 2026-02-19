package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"

	"github.com/saas-boilerplate/api-go/internal/config"
	"github.com/saas-boilerplate/api-go/internal/database"
	"github.com/saas-boilerplate/api-go/internal/handlers"
	"github.com/saas-boilerplate/api-go/internal/middleware"
	"github.com/saas-boilerplate/api-go/internal/repository"
	"github.com/saas-boilerplate/api-go/internal/routes"
	"github.com/saas-boilerplate/api-go/internal/services"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Initialize configuration
	cfg := config.New()

	// Initialize database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close(db)

	// Initialize Redis
	redisClient := database.NewRedisClient(cfg)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		DisableStartupMessage: false,
		ErrorHandler:          middleware.ErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} - ${method} ${path} - ${latency}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowCredentials: true,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
	}))

	// Initialize middleware
	rateLimiter := middleware.NewRateLimiter(redisClient, cfg)
	authMiddleware := middleware.NewAuthMiddleware(db, cfg)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	// Initialize services
	userService := services.NewUserService(userRepo)
	teamService := services.NewTeamService(teamRepo, userRepo)
	authService := services.NewAuthService(userRepo, sessionRepo, cfg)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	teamHandler := handlers.NewTeamHandler(teamService)
	healthHandler := handlers.NewHealthHandler(db, redisClient)

	// Setup routes
	routes.SetupRoutes(app, authHandler, userHandler, teamHandler, healthHandler, authMiddleware, rateLimiter)

	// Start server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = cfg.AppPort
	}

	log.Printf("Server starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

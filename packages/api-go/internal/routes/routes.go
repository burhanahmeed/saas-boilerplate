package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/saas-boilerplate/api-go/internal/handlers"
	"github.com/saas-boilerplate/api-go/internal/middleware"
)

func SetupRoutes(
	app *fiber.App,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	teamHandler *handlers.TeamHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimiter *middleware.RateLimiter,
) {
	// Apply rate limiting to all routes
	app.Use(rateLimiter.Middleware())

	// Health check (no auth required)
	app.Get("/health", healthHandler.GetHealth)
	app.Get("/health/ready", healthHandler.GetReady)
	app.Get("/health/live", healthHandler.GetLive)

	// API v1 routes
	v1 := app.Group("/v1")

	// Auth routes (no auth required)
	auth := v1.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Post("/logout", authHandler.Logout)
	auth.Get("/verify", authHandler.Verify)

	// Protected routes (auth required)
	protected := v1.Group("")
	protected.Use(authMiddleware.Authenticate())

	// User routes
	users := protected.Group("/users")
	users.Get("/me", userHandler.GetMe)
	users.Patch("/me", userHandler.UpdateMe)
	users.Get("/:userId", userHandler.GetUserById)

	// Team routes
	teams := protected.Group("/teams")
	teams.Get("/", teamHandler.ListTeams)
	teams.Post("/", teamHandler.CreateTeam)
	teams.Get("/:teamId", teamHandler.GetTeam)
	teams.Patch("/:teamId", teamHandler.UpdateTeam)
	teams.Delete("/:teamId", teamHandler.DeleteTeam)
	teams.Post("/switch", teamHandler.SwitchTeam)

	// Team members
	teams.Get("/:teamId/members", teamHandler.ListMembers)
	teams.Post("/:teamId/members", teamHandler.AddMember)
	teams.Delete("/:teamId/members/:memberId", teamHandler.RemoveMember)
	teams.Patch("/:teamId/members/:memberId", teamHandler.UpdateMemberRole)
}

package middleware

import (
	"database/sql"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/saas-boilerplate/api-go/internal/config"
	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/utils"
)

type AuthMiddleware struct {
	db  *sql.DB
	jwt *utils.JWTUtils
}

func NewAuthMiddleware(db *sql.DB, cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{
		db:  db,
		jwt: utils.NewJWTUtils(cfg),
	}
}

// Authenticate validates the JWT token and sets the user context
func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)

		if token == "" {
			return Unauthorized("No token provided")
		}

		claims, err := m.jwt.VerifyToken(token)
		if err != nil {
			return Unauthorized("Invalid or expired token")
		}

		// Store user info in context
		c.Locals("userId", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("teamId", claims.TeamID)

		return c.Next()
	}
}

// GetCurrentUser returns the authenticated user from context
func GetCurrentUser(c *fiber.Ctx) *models.JWTClaims {
	return &models.JWTClaims{
		UserID: c.Locals("userId").(string),
		Email:  c.Locals("email").(string),
		TeamID: c.Locals("teamId").(string),
	}
}

// RequireTeamMembership checks if user has an active team context
func RequireTeamMembership() fiber.Handler {
	return func(c *fiber.Ctx) error {
		teamId := c.Locals("teamId")
		if teamId == nil || teamId == "" {
			return Unauthorized("Team membership required")
		}
		return c.Next()
	}
}

func extractToken(c *fiber.Ctx) string {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}

	return parts[1]
}

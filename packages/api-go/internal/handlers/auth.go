package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/saas-boilerplate/api-go/internal/middleware"
	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	// Validate
	if req.Email == "" || len(req.Password) < 8 {
		return middleware.ValidationError("email and password (min 8 chars) required")
	}

	if req.Name == "" {
		req.Name = req.Email
	}

	resp, err := h.authService.Register(req.Email, req.Password, req.Name)
	if err != nil {
		if err.Error() == "user with this email already exists" {
			return middleware.Conflict(err.Error(), nil)
		}
		return middleware.InternalError(err.Error())
	}

	return c.Status(201).JSON(resp)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	resp, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		return middleware.Unauthorized("Invalid credentials")
	}

	return c.JSON(resp)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req models.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	tokens, err := h.authService.Refresh(req.RefreshToken)
	if err != nil {
		return middleware.Unauthorized("Invalid refresh token")
	}

	return c.JSON(fiber.Map{"tokens": tokens})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// In production, you might want to blacklist the token
	return c.JSON(fiber.Map{"success": true})
}

func (h *AuthHandler) Verify(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	user, err := h.authService.Verify(userId)
	if err != nil {
		return middleware.NotFound("User")
	}

	return c.JSON(fiber.Map{"user": user})
}

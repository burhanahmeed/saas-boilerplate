package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/saas-boilerplate/api-go/internal/middleware"
	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/services"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetMe(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	user, err := h.userService.GetMe(userId)
	if err != nil {
		return middleware.InternalError(err.Error())
	}

	return c.JSON(fiber.Map{"user": user})
}

func (h *UserHandler) UpdateMe(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	user, err := h.userService.UpdateMe(userId, req.Name)
	if err != nil {
		return middleware.InternalError(err.Error())
	}

	return c.JSON(fiber.Map{"user": user})
}

func (h *UserHandler) GetUserById(c *fiber.Ctx) error {
	requesterId := c.Locals("userId").(string)
	userId := c.Params("userId")

	user, err := h.userService.GetUserById(userId, requesterId)
	if err != nil {
		return middleware.NotFound("User")
	}

	return c.JSON(fiber.Map{"user": user})
}

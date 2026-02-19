package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/saas-boilerplate/api-go/internal/middleware"
	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/services"
)

type TeamHandler struct {
	teamService *services.TeamService
}

func NewTeamHandler(teamService *services.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

func (h *TeamHandler) ListTeams(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	teams, err := h.teamService.ListTeams(userId)
	if err != nil {
		return middleware.InternalError(err.Error())
	}

	return c.JSON(fiber.Map{"teams": teams})
}

func (h *TeamHandler) CreateTeam(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	var req models.CreateTeamRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	team, err := h.teamService.CreateTeam(req.Name, req.Slug, userId)
	if err != nil {
		if err.Error() == "team slug already exists" {
			return middleware.Conflict(err.Error(), nil)
		}
		return middleware.InternalError(err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"team": team})
}

func (h *TeamHandler) GetTeam(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	teamId := c.Params("teamId")

	team, err := h.teamService.GetTeam(teamId, userId)
	if err != nil {
		return middleware.NotFound("Team")
	}

	return c.JSON(fiber.Map{"team": team})
}

func (h *TeamHandler) UpdateTeam(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	teamId := c.Params("teamId")

	var req models.UpdateTeamRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	team, err := h.teamService.UpdateTeam(teamId, userId, req.Name, req.Slug)
	if err != nil {
		if err.Error() == "only owners and admins can update teams" {
			return middleware.Forbidden(err.Error())
		}
		return middleware.InternalError(err.Error())
	}

	return c.JSON(fiber.Map{"team": team})
}

func (h *TeamHandler) DeleteTeam(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	teamId := c.Params("teamId")

	err := h.teamService.DeleteTeam(teamId, userId)
	if err != nil {
		if err.Error() == "only owners can delete teams" {
			return middleware.Forbidden(err.Error())
		}
		return middleware.InternalError(err.Error())
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *TeamHandler) ListMembers(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	teamId := c.Params("teamId")

	members, err := h.teamService.ListMembers(teamId, userId)
	if err != nil {
		return middleware.NotFound("Team")
	}

	return c.JSON(fiber.Map{"members": members})
}

func (h *TeamHandler) AddMember(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	teamId := c.Params("teamId")

	var req models.AddMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	member, err := h.teamService.AddMember(teamId, req.Email, req.Role, userId)
	if err != nil {
		return middleware.InternalError(err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"member": member})
}

func (h *TeamHandler) RemoveMember(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	memberId := c.Params("memberId")

	// Check permissions... (implementation details)

	return c.JSON(fiber.Map{"success": true})
}

func (h *TeamHandler) UpdateMemberRole(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	memberId := c.Params("memberId")

	var req models.UpdateMemberRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	err := h.teamService.UpdateMemberRole(memberId, req.Role, userId)
	if err != nil {
		return middleware.InternalError(err.Error())
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *TeamHandler) SwitchTeam(c *fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	var req models.SwitchTeamRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.BadRequest("Invalid request body", nil)
	}

	team, err := h.teamService.SwitchTeam(req.TeamID, userId)
	if err != nil {
		return middleware.NotFound("Team")
	}

	// Generate new token with teamId (would need JWT utils)
	return c.JSON(fiber.Map{
		"currentTeam": fiber.Map{
			"id":   team.ID,
			"role": team.Role,
		},
	})
}

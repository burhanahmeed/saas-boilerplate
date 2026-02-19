package handlers

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/saas-boilerplate/api-go/internal/models"
)

type HealthHandler struct {
	db    *sql.DB
	redis *redis.Client
}

func NewHealthHandler(db *sql.DB, redisClient *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redisClient,
	}
}

func (h *HealthHandler) GetHealth(c *fiber.Ctx) error {
	// Check database
	dbStatus := "disconnected"
	if err := h.db.Ping(); err == nil {
		dbStatus = "connected"
	}

	// Check Redis
	redisStatus := "disconnected"
	if _, err := h.redis.Ping(c.Context()).Result(); err == nil {
		redisStatus = "connected"
	}

	statusCode := 200
	if dbStatus == "disconnected" || redisStatus == "disconnected" {
		statusCode = 503
	}

	response := models.HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
		Uptime:    fmt.Sprintf("%ds", getUptime()),
		Services: models.HealthServices{
			Database: dbStatus,
			Redis:    redisStatus,
		},
	}

	if statusCode != 200 {
		response.Status = "error"
	}

	return c.Status(statusCode).JSON(response)
}

func (h *HealthHandler) GetReady(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ready",
	})
}

func (h *HealthHandler) GetLive(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "alive",
	})
}

var startTime = time.Now()

func getUptime() int {
	return int(time.Since(startTime).Seconds())
}

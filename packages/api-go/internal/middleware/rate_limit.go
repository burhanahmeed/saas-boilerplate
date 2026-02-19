package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/saas-boilerplate/api-go/internal/config"
)

type RateLimiter struct {
	redis *redis.Client
	cfg   *config.Config
}

func NewRateLimiter(redisClient *redis.Client, cfg *config.Config) *RateLimiter {
	return &RateLimiter{
		redis: redisClient,
		cfg:   cfg,
	}
}

func (r *RateLimiter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get identifier (IP or user ID)
		key := r.getIdentifier(c)

		// Check rate limit
		allowed, err := r.checkLimit(key)
		if err != nil {
			// Log error but don't block requests on Redis failure
			fmt.Printf("Rate limit check error: %v\n", err)
			return c.Next()
		}

		if !allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many requests",
				},
			})
		}

		return c.Next()
	}
}

func (r *RateLimiter) getIdentifier(c *fiber.Ctx) string {
	// Try to get user ID from auth token first
	if userId := c.Locals("userId"); userId != nil {
		return fmt.Sprintf("rate_limit:user:%s", userId)
	}

	// Fall back to IP address
	return fmt.Sprintf("rate_limit:ip:%s", c.IP())
}

func (r *RateLimiter) checkLimit(key string) (bool, error) {
	ctx := context.Background()

	// Use Redis INCR with expiration
	pipe := r.redis.Pipeline()
	incrCmd := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, r.cfg.RateLimitWindow)

	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return false, err
	}

	count := incrCmd.Val()
	return count <= int64(r.cfg.RateLimitRequests), nil
}

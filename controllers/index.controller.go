package controllers

import (
	"time"
	ttime "training/configs/time"

	"github.com/gofiber/fiber/v2"
)

func HealthEndpoint(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":    "ok",
		"service":   "D2 services",
		"message":   "Welcome to D2 services.",
		"timestamp": ttime.Ttime,
		"uptime":    time.Since(ttime.Ttime).String(),
	})
}

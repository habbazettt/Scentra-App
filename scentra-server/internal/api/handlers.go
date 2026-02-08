package api

import (
	"github.com/gofiber/fiber/v2"
)

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Env     string `json:"env"`
}

// handleHealth returns the health status of the API.
// GET /health
func (s *Server) handleHealth(c *fiber.Ctx) error {
	return c.JSON(HealthResponse{
		Status:  "ok",
		Version: s.Config.AppVersion,
		Env:     s.Config.AppEnv,
	})
}

package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/scentra/scentra-server/internal/domain"
	"github.com/scentra/scentra-server/internal/preference"
)

// StartExplorationRequest is the request body for starting exploration.
type StartExplorationRequest struct {
	MaxSteps int `json:"max_steps"` // Optional, default 6
}

// StartExplorationResponse is the response for starting exploration.
type StartExplorationResponse struct {
	SessionID   string   `json:"session_id"`
	MaxSteps    int      `json:"max_steps"`
	CurrentStep int      `json:"current_step"`
	Dimensions  []string `json:"dimensions"` // Available dimensions
}

// ExplorationStepRequest is the request body for taking a step.
type ExplorationStepRequest struct {
	SessionID string `json:"session_id"`
	Dimension string `json:"dimension"` // e.g., "warm_cool"
	Direction int    `json:"direction"` // +1 or -1
}

// ExplorationStepResponse is the response for taking a step.
type ExplorationStepResponse struct {
	SessionID       string             `json:"session_id"`
	CurrentStep     int                `json:"current_step"`
	MaxSteps        int                `json:"max_steps"`
	Progress        float64            `json:"progress"`
	IsComplete      bool               `json:"is_complete"`
	Preferences     map[string]float64 `json:"preferences"`
	ConfidenceLevel float64            `json:"confidence_level"`
	ConfidenceLabel string             `json:"confidence_label"`
}

// handleStartExploration starts a new exploration session.
// POST /api/v1/exploration/start
func (s *Server) handleStartExploration(c *fiber.Ctx) error {
	var req StartExplorationRequest
	if err := c.BodyParser(&req); err != nil {
		// Allow empty body, use defaults
		req = StartExplorationRequest{}
	}

	// Default max steps (per UX Flow: 5-7 steps)
	maxSteps := req.MaxSteps
	if maxSteps <= 0 || maxSteps > 10 {
		maxSteps = 6
	}

	// Create session
	sess := s.SessionStore.Create(maxSteps)

	return c.Status(fiber.StatusCreated).JSON(StartExplorationResponse{
		SessionID:   sess.ID,
		MaxSteps:    sess.MaxSteps,
		CurrentStep: sess.StepsTaken,
		Dimensions:  domain.AllDimensions,
	})
}

// handleExplorationStep processes an exploration step.
// POST /api/v1/exploration/step
func (s *Server) handleExplorationStep(c *fiber.Ctx) error {
	var req ExplorationStepRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	// Validate request
	if req.SessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "session_id is required",
		})
	}

	if !domain.IsValidDimension(req.Dimension) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid dimension",
		})
	}

	if req.Direction != 1 && req.Direction != -1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Direction must be 1 or -1",
		})
	}

	// Get session
	sess, ok := s.SessionStore.Get(req.SessionID)
	if !ok {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Session not found or expired",
		})
	}

	// Check if already complete
	if sess.IsComplete() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Exploration already complete",
		})
	}

	// Apply step
	step := preference.Step{
		Dimension: req.Dimension,
		Direction: req.Direction,
	}
	if err := sess.Preferences.ApplyStepDefault(step); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Failed to apply step",
		})
	}

	sess.StepsTaken++
	s.SessionStore.Update(sess)

	return c.JSON(ExplorationStepResponse{
		SessionID:       sess.ID,
		CurrentStep:     sess.StepsTaken,
		MaxSteps:        sess.MaxSteps,
		Progress:        sess.Progress(),
		IsComplete:      sess.IsComplete(),
		Preferences:     sess.Preferences.ToMap(),
		ConfidenceLevel: sess.Preferences.ConfidenceLevel(),
		ConfidenceLabel: sess.Preferences.ConfidenceLabel(),
	})
}

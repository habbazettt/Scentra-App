package preference

import "github.com/scentra/scentra-server/internal/domain"

// DefaultStepWeight is the default amount to adjust a dimension per exploration step.
const DefaultStepWeight = 0.2

// FeedbackStepWeight is the adjustment weight for iterative feedback.
const FeedbackStepWeight = 0.1

// Direction constants for exploration steps.
const (
	DirectionPositive = 1  // Lean toward: cool, dry, spicy, dense, sharp
	DirectionNegative = -1 // Lean toward: warm, sweet, fresh, light, soft
)

// Step represents a single binary choice in the guided exploration.
type Step struct {
	Dimension string
	Direction int
}

// NewStep creates and validates an exploration step.
func NewStep(dimension string, direction int) (Step, error) {
	if !domain.IsValidDimension(dimension) {
		return Step{}, domain.ErrInvalidDimension
	}
	if direction != DirectionPositive && direction != DirectionNegative {
		return Step{}, domain.ErrInvalidDirection
	}
	return Step{Dimension: dimension, Direction: direction}, nil
}

// ApplyStep updates the preference vector based on an exploration step.
func (v *Vector) ApplyStep(step Step, weight float64) error {
	currentValue, err := v.Get(step.Dimension)
	if err != nil {
		return err
	}
	newValue := currentValue + (float64(step.Direction) * weight)
	return v.Set(step.Dimension, newValue)
}

// ApplyStepDefault applies an exploration step using the default weight (0.2).
func (v *Vector) ApplyStepDefault(step Step) error {
	return v.ApplyStep(step, DefaultStepWeight)
}

// ApplyFeedback applies a feedback adjustment using smaller weight (0.1).
func (v *Vector) ApplyFeedback(step Step) error {
	return v.ApplyStep(step, FeedbackStepWeight)
}

// Session tracks the progress of a guided exploration.
type Session struct {
	Preferences Vector
	StepsTaken  int
	MaxSteps    int
}

// NewSession creates a new exploration session.
func NewSession(maxSteps int) *Session {
	if maxSteps <= 0 {
		maxSteps = 6
	}
	return &Session{
		Preferences: NewVector(),
		StepsTaken:  0,
		MaxSteps:    maxSteps,
	}
}

// TakeStep records an exploration choice and updates preferences.
func (s *Session) TakeStep(dimension string, direction int) error {
	step, err := NewStep(dimension, direction)
	if err != nil {
		return err
	}
	if err := s.Preferences.ApplyStepDefault(step); err != nil {
		return err
	}
	s.StepsTaken++
	return nil
}

// IsComplete returns true if the exploration has reached max steps.
func (s *Session) IsComplete() bool {
	return s.StepsTaken >= s.MaxSteps
}

// Progress returns the completion percentage (0.0 to 1.0).
func (s *Session) Progress() float64 {
	if s.MaxSteps == 0 {
		return 1.0
	}
	progress := float64(s.StepsTaken) / float64(s.MaxSteps)
	if progress > 1.0 {
		return 1.0
	}
	return progress
}

// GetConfidence returns the current confidence level.
func (s *Session) GetConfidence() float64 {
	return s.Preferences.ConfidenceLevel()
}

// GetConfidenceLabel returns the human-readable confidence label.
func (s *Session) GetConfidenceLabel() string {
	return s.Preferences.ConfidenceLabel()
}

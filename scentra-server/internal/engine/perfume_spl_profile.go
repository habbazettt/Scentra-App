package engine

import "errors"

// ErrInvalidSPLValue is returned when an SPL value is out of range [1-5].
var ErrInvalidSPLValue = errors.New("SPL value must be between 1 and 5")

// PerfumeSPLProfile represents the performance characteristics of a perfume.
// SPL = Sillage, Projection, Longevity
//
// IMPORTANT: Per Preference Logic v1.1, SPL does NOT affect:
// - similarity score
// - ranking
// - preference vector
//
// SPL is used ONLY for:
// - explanation context
// - usage warnings
// - optional UX-level filtering
type PerfumeSPLProfile struct {
	Sillage    int `json:"sillage"`    // 1-5: Trail/wake of the scent
	Projection int `json:"projection"` // 1-5: How far the scent projects
	Longevity  int `json:"longevity"`  // 1-5: How long the scent lasts
}

// NewPerfumeSPLProfile creates a new SPL profile with validation.
func NewPerfumeSPLProfile(sillage, projection, longevity int) (*PerfumeSPLProfile, error) {
	if sillage < MinSPLValue || sillage > MaxSPLValue {
		return nil, ErrInvalidSPLValue
	}
	if projection < MinSPLValue || projection > MaxSPLValue {
		return nil, ErrInvalidSPLValue
	}
	if longevity < MinSPLValue || longevity > MaxSPLValue {
		return nil, ErrInvalidSPLValue
	}
	return &PerfumeSPLProfile{
		Sillage:    sillage,
		Projection: projection,
		Longevity:  longevity,
	}, nil
}

// NewPerfumeSPLProfileClamped creates an SPL profile, clamping values to valid range.
func NewPerfumeSPLProfileClamped(sillage, projection, longevity int) PerfumeSPLProfile {
	return PerfumeSPLProfile{
		Sillage:    ClampSPL(sillage),
		Projection: ClampSPL(projection),
		Longevity:  ClampSPL(longevity),
	}
}

// IsValid checks if all SPL values are within the valid range [1-5].
func (s *PerfumeSPLProfile) IsValid() bool {
	return s.Sillage >= MinSPLValue && s.Sillage <= MaxSPLValue &&
		s.Projection >= MinSPLValue && s.Projection <= MaxSPLValue &&
		s.Longevity >= MinSPLValue && s.Longevity <= MaxSPLValue
}

// SillageLabel returns a human-readable sillage description.
func (s *PerfumeSPLProfile) SillageLabel() string {
	switch s.Sillage {
	case 1:
		return "intimate"
	case 2:
		return "close"
	case 3:
		return "moderate"
	case 4:
		return "strong"
	case 5:
		return "enormous"
	default:
		return "unknown"
	}
}

// ProjectionLabel returns a human-readable projection description.
func (s *PerfumeSPLProfile) ProjectionLabel() string {
	switch s.Projection {
	case 1:
		return "skin scent"
	case 2:
		return "arm's length"
	case 3:
		return "moderate"
	case 4:
		return "strong"
	case 5:
		return "beast mode"
	default:
		return "unknown"
	}
}

// LongevityLabel returns a human-readable longevity description.
func (s *PerfumeSPLProfile) LongevityLabel() string {
	switch s.Longevity {
	case 1:
		return "< 2 hours"
	case 2:
		return "2-4 hours"
	case 3:
		return "4-6 hours"
	case 4:
		return "6-8 hours"
	case 5:
		return "8+ hours"
	default:
		return "unknown"
	}
}

// Average returns the average SPL score (for general comparison).
func (s *PerfumeSPLProfile) Average() float64 {
	return float64(s.Sillage+s.Projection+s.Longevity) / 3.0
}

// ContextWarnings returns relevant usage warnings based on SPL values.
func (s *PerfumeSPLProfile) ContextWarnings() []string {
	var warnings []string

	if s.Projection >= 4 {
		warnings = append(warnings, "May be too strong for office/close spaces")
	}
	if s.Sillage >= 4 {
		warnings = append(warnings, "Leaves a strong trail - spray lightly")
	}
	if s.Longevity <= 2 {
		warnings = append(warnings, "May need reapplication throughout the day")
	}

	return warnings
}

package perfume

import "github.com/scentra/scentra-server/internal/domain"

// SPLProfile represents the performance characteristics of a perfume.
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
type SPLProfile struct {
	Sillage    int `json:"sillage"`    // 1-5: Trail/wake of the scent
	Projection int `json:"projection"` // 1-5: How far the scent projects
	Longevity  int `json:"longevity"`  // 1-5: How long the scent lasts
}

// NewSPLProfile creates a new SPL profile with validation.
func NewSPLProfile(sillage, projection, longevity int) (*SPLProfile, error) {
	if sillage < domain.MinSPLValue || sillage > domain.MaxSPLValue {
		return nil, domain.ErrInvalidSPLValue
	}
	if projection < domain.MinSPLValue || projection > domain.MaxSPLValue {
		return nil, domain.ErrInvalidSPLValue
	}
	if longevity < domain.MinSPLValue || longevity > domain.MaxSPLValue {
		return nil, domain.ErrInvalidSPLValue
	}
	return &SPLProfile{
		Sillage:    sillage,
		Projection: projection,
		Longevity:  longevity,
	}, nil
}

// NewSPLProfileClamped creates an SPL profile, clamping values to valid range.
func NewSPLProfileClamped(sillage, projection, longevity int) SPLProfile {
	return SPLProfile{
		Sillage:    domain.ClampSPL(sillage),
		Projection: domain.ClampSPL(projection),
		Longevity:  domain.ClampSPL(longevity),
	}
}

// IsValid checks if all SPL values are within the valid range [1-5].
func (s *SPLProfile) IsValid() bool {
	return s.Sillage >= domain.MinSPLValue && s.Sillage <= domain.MaxSPLValue &&
		s.Projection >= domain.MinSPLValue && s.Projection <= domain.MaxSPLValue &&
		s.Longevity >= domain.MinSPLValue && s.Longevity <= domain.MaxSPLValue
}

// SillageLabel returns a human-readable sillage description.
func (s *SPLProfile) SillageLabel() string {
	labels := map[int]string{1: "intimate", 2: "close", 3: "moderate", 4: "strong", 5: "enormous"}
	if label, ok := labels[s.Sillage]; ok {
		return label
	}
	return "unknown"
}

// ProjectionLabel returns a human-readable projection description.
func (s *SPLProfile) ProjectionLabel() string {
	labels := map[int]string{1: "skin scent", 2: "arm's length", 3: "moderate", 4: "strong", 5: "beast mode"}
	if label, ok := labels[s.Projection]; ok {
		return label
	}
	return "unknown"
}

// LongevityLabel returns a human-readable longevity description.
func (s *SPLProfile) LongevityLabel() string {
	labels := map[int]string{1: "< 2 hours", 2: "2-4 hours", 3: "4-6 hours", 4: "6-8 hours", 5: "8+ hours"}
	if label, ok := labels[s.Longevity]; ok {
		return label
	}
	return "unknown"
}

// Average returns the average SPL score.
func (s *SPLProfile) Average() float64 {
	return float64(s.Sillage+s.Projection+s.Longevity) / 3.0
}

// ContextWarnings returns relevant usage warnings based on SPL values.
func (s *SPLProfile) ContextWarnings() []string {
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

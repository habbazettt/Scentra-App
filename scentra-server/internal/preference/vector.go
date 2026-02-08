// Package preference handles user preference vectors and exploration.
package preference

import (
	"math"

	"github.com/scentra/scentra-server/internal/domain"
)

// Vector represents a user's aroma preferences across all dimensions.
// Values are in the range [-1, +1] where:
//   - Negative values lean toward the first trait (warm, sweet, fresh, light, soft)
//   - Positive values lean toward the second trait (cool, dry, spicy, dense, sharp)
//   - Zero represents neutral/unexplored preference
type Vector struct {
	WarmCool   float64 `json:"warm_cool"`
	SweetDry   float64 `json:"sweet_dry"`
	FreshSpicy float64 `json:"fresh_spicy"`
	LightDense float64 `json:"light_dense"`
	SoftSharp  float64 `json:"soft_sharp"`
}

// NewVector creates a new preference vector with all values at neutral (0.0).
func NewVector() Vector {
	return Vector{}
}

// Get retrieves the value for a specific dimension by name.
func (v *Vector) Get(dimension string) (float64, error) {
	switch dimension {
	case domain.DimWarmCool:
		return v.WarmCool, nil
	case domain.DimSweetDry:
		return v.SweetDry, nil
	case domain.DimFreshSpicy:
		return v.FreshSpicy, nil
	case domain.DimLightDense:
		return v.LightDense, nil
	case domain.DimSoftSharp:
		return v.SoftSharp, nil
	default:
		return 0, domain.ErrInvalidDimension
	}
}

// Set updates a dimension value, automatically clamping to [-1, +1].
func (v *Vector) Set(dimension string, value float64) error {
	clamped := domain.Clamp(value)
	switch dimension {
	case domain.DimWarmCool:
		v.WarmCool = clamped
	case domain.DimSweetDry:
		v.SweetDry = clamped
	case domain.DimFreshSpicy:
		v.FreshSpicy = clamped
	case domain.DimLightDense:
		v.LightDense = clamped
	case domain.DimSoftSharp:
		v.SoftSharp = clamped
	default:
		return domain.ErrInvalidDimension
	}
	return nil
}

// Clone creates an independent copy of the preference vector.
func (v Vector) Clone() Vector {
	return Vector{
		WarmCool:   v.WarmCool,
		SweetDry:   v.SweetDry,
		FreshSpicy: v.FreshSpicy,
		LightDense: v.LightDense,
		SoftSharp:  v.SoftSharp,
	}
}

// IsValid checks if all dimension values are within the valid range.
func (v *Vector) IsValid() bool {
	return v.WarmCool >= domain.MinDimensionValue && v.WarmCool <= domain.MaxDimensionValue &&
		v.SweetDry >= domain.MinDimensionValue && v.SweetDry <= domain.MaxDimensionValue &&
		v.FreshSpicy >= domain.MinDimensionValue && v.FreshSpicy <= domain.MaxDimensionValue &&
		v.LightDense >= domain.MinDimensionValue && v.LightDense <= domain.MaxDimensionValue &&
		v.SoftSharp >= domain.MinDimensionValue && v.SoftSharp <= domain.MaxDimensionValue
}

// ToMap converts the preference vector to a map for serialization.
func (v *Vector) ToMap() map[string]float64 {
	return map[string]float64{
		domain.DimWarmCool:   v.WarmCool,
		domain.DimSweetDry:   v.SweetDry,
		domain.DimFreshSpicy: v.FreshSpicy,
		domain.DimLightDense: v.LightDense,
		domain.DimSoftSharp:  v.SoftSharp,
	}
}

// FromMap populates the preference vector from a map, clamping values.
func (v *Vector) FromMap(m map[string]float64) {
	if val, ok := m[domain.DimWarmCool]; ok {
		v.WarmCool = domain.Clamp(val)
	}
	if val, ok := m[domain.DimSweetDry]; ok {
		v.SweetDry = domain.Clamp(val)
	}
	if val, ok := m[domain.DimFreshSpicy]; ok {
		v.FreshSpicy = domain.Clamp(val)
	}
	if val, ok := m[domain.DimLightDense]; ok {
		v.LightDense = domain.Clamp(val)
	}
	if val, ok := m[domain.DimSoftSharp]; ok {
		v.SoftSharp = domain.Clamp(val)
	}
}

// ConfidenceLevel calculates the stability of preferences.
// Based on: confidence = average(|dimension_value|)
func (v *Vector) ConfidenceLevel() float64 {
	sum := math.Abs(v.WarmCool) +
		math.Abs(v.SweetDry) +
		math.Abs(v.FreshSpicy) +
		math.Abs(v.LightDense) +
		math.Abs(v.SoftSharp)
	return sum / float64(len(domain.AllDimensions))
}

// ConfidenceLabel returns a human-readable confidence interpretation.
func (v *Vector) ConfidenceLabel() string {
	conf := v.ConfidenceLevel()
	switch {
	case conf < 0.3:
		return "exploratory"
	case conf < 0.6:
		return "forming"
	default:
		return "stable"
	}
}

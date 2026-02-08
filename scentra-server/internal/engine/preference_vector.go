package engine

import (
	"errors"
	"math"
)

// ErrInvalidDimension is returned when an unknown dimension is accessed.
var ErrInvalidDimension = errors.New("invalid dimension name")

// PreferenceVector represents a user's aroma preferences across all dimensions.
// Values are in the range [-1, +1] where:
//   - Negative values lean toward the first trait (warm, sweet, fresh, light, soft)
//   - Positive values lean toward the second trait (cool, dry, spicy, dense, sharp)
//   - Zero represents neutral/unexplored preference
type PreferenceVector struct {
	WarmCool   float64 // -1 (warm) to +1 (cool)
	SweetDry   float64 // -1 (sweet) to +1 (dry)
	FreshSpicy float64 // -1 (fresh) to +1 (spicy)
	LightDense float64 // -1 (light) to +1 (dense)
	SoftSharp  float64 // -1 (soft) to +1 (sharp)
}

// NewPreferenceVector creates a new preference vector with all values at neutral (0.0).
func NewPreferenceVector() PreferenceVector {
	return PreferenceVector{
		WarmCool:   0.0,
		SweetDry:   0.0,
		FreshSpicy: 0.0,
		LightDense: 0.0,
		SoftSharp:  0.0,
	}
}

// Get retrieves the value for a specific dimension by name.
func (pv *PreferenceVector) Get(dimension string) (float64, error) {
	switch dimension {
	case DimWarmCool:
		return pv.WarmCool, nil
	case DimSweetDry:
		return pv.SweetDry, nil
	case DimFreshSpicy:
		return pv.FreshSpicy, nil
	case DimLightDense:
		return pv.LightDense, nil
	case DimSoftSharp:
		return pv.SoftSharp, nil
	default:
		return 0, ErrInvalidDimension
	}
}

// Set updates a dimension value, automatically clamping to [-1, +1].
func (pv *PreferenceVector) Set(dimension string, value float64) error {
	clamped := Clamp(value)
	switch dimension {
	case DimWarmCool:
		pv.WarmCool = clamped
	case DimSweetDry:
		pv.SweetDry = clamped
	case DimFreshSpicy:
		pv.FreshSpicy = clamped
	case DimLightDense:
		pv.LightDense = clamped
	case DimSoftSharp:
		pv.SoftSharp = clamped
	default:
		return ErrInvalidDimension
	}
	return nil
}

// Clone creates an independent copy of the preference vector.
func (pv PreferenceVector) Clone() PreferenceVector {
	return PreferenceVector{
		WarmCool:   pv.WarmCool,
		SweetDry:   pv.SweetDry,
		FreshSpicy: pv.FreshSpicy,
		LightDense: pv.LightDense,
		SoftSharp:  pv.SoftSharp,
	}
}

// IsValid checks if all dimension values are within the valid range.
func (pv *PreferenceVector) IsValid() bool {
	return pv.WarmCool >= MinDimensionValue && pv.WarmCool <= MaxDimensionValue &&
		pv.SweetDry >= MinDimensionValue && pv.SweetDry <= MaxDimensionValue &&
		pv.FreshSpicy >= MinDimensionValue && pv.FreshSpicy <= MaxDimensionValue &&
		pv.LightDense >= MinDimensionValue && pv.LightDense <= MaxDimensionValue &&
		pv.SoftSharp >= MinDimensionValue && pv.SoftSharp <= MaxDimensionValue
}

// ToMap converts the preference vector to a map for serialization.
func (pv *PreferenceVector) ToMap() map[string]float64 {
	return map[string]float64{
		DimWarmCool:   pv.WarmCool,
		DimSweetDry:   pv.SweetDry,
		DimFreshSpicy: pv.FreshSpicy,
		DimLightDense: pv.LightDense,
		DimSoftSharp:  pv.SoftSharp,
	}
}

// FromMap populates the preference vector from a map, clamping values.
func (pv *PreferenceVector) FromMap(m map[string]float64) {
	if v, ok := m[DimWarmCool]; ok {
		pv.WarmCool = Clamp(v)
	}
	if v, ok := m[DimSweetDry]; ok {
		pv.SweetDry = Clamp(v)
	}
	if v, ok := m[DimFreshSpicy]; ok {
		pv.FreshSpicy = Clamp(v)
	}
	if v, ok := m[DimLightDense]; ok {
		pv.LightDense = Clamp(v)
	}
	if v, ok := m[DimSoftSharp]; ok {
		pv.SoftSharp = Clamp(v)
	}
}

// ConfidenceLevel calculates the stability of preferences.
// Based on: confidence = average(|dimension_value|)
// Returns a value from 0.0 (exploratory) to 1.0 (stable).
func (pv *PreferenceVector) ConfidenceLevel() float64 {
	sum := math.Abs(pv.WarmCool) +
		math.Abs(pv.SweetDry) +
		math.Abs(pv.FreshSpicy) +
		math.Abs(pv.LightDense) +
		math.Abs(pv.SoftSharp)
	return sum / float64(len(AllDimensions))
}

// ConfidenceLabel returns a human-readable confidence interpretation.
// - 0.0 – 0.3 → "exploratory"
// - 0.3 – 0.6 → "forming"
// - 0.6 – 1.0 → "stable"
func (pv *PreferenceVector) ConfidenceLabel() string {
	conf := pv.ConfidenceLevel()
	switch {
	case conf < 0.3:
		return "exploratory"
	case conf < 0.6:
		return "forming"
	default:
		return "stable"
	}
}

// Package domain contains core aroma dimension constants and utilities.
// This is the foundation package with no dependencies on other engine packages.
package domain

// Aroma dimension constants (locked V1).
// These represent the 5 perceptual axes used for preference modeling.
const (
	DimWarmCool   = "warm_cool"   // Hangat ↔ Sejuk
	DimSweetDry   = "sweet_dry"   // Manis ↔ Kering
	DimFreshSpicy = "fresh_spicy" // Segar ↔ Rempah
	DimLightDense = "light_dense" // Ringan ↔ Padat
	DimSoftSharp  = "soft_sharp"  // Lembut ↔ Tajam
)

// AllDimensions is an ordered list of all active aroma dimensions.
var AllDimensions = []string{
	DimWarmCool,
	DimSweetDry,
	DimFreshSpicy,
	DimLightDense,
	DimSoftSharp,
}

// Dimension value range constants.
const (
	MinDimensionValue = -1.0
	MaxDimensionValue = 1.0
)

// SPL (Sillage, Projection, Longevity) range constants.
const (
	MinSPLValue = 1
	MaxSPLValue = 5
)

// Clamp restricts a value to the valid dimension range [-1, +1].
func Clamp(value float64) float64 {
	if value < MinDimensionValue {
		return MinDimensionValue
	}
	if value > MaxDimensionValue {
		return MaxDimensionValue
	}
	return value
}

// ClampSPL restricts a value to the valid SPL range [1, 5].
func ClampSPL(value int) int {
	if value < MinSPLValue {
		return MinSPLValue
	}
	if value > MaxSPLValue {
		return MaxSPLValue
	}
	return value
}

// IsValidDimension checks if a dimension name is one of the active V1 dimensions.
func IsValidDimension(dim string) bool {
	for _, d := range AllDimensions {
		if d == dim {
			return true
		}
	}
	return false
}

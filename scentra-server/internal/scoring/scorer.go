// Package scoring contains interfaces and types for similarity and ranking.
// Implementation will be completed in Epic 0.3.
package scoring

import (
	"github.com/scentra/scentra-server/internal/perfume"
	"github.com/scentra/scentra-server/internal/preference"
)

// Config holds configuration for the scoring algorithm.
type Config struct {
	DimensionWeight float64 // Default: 1.0
	FamilyWeight    float64 // Default: 0.1 (per Preference Logic v1.1)
}

// DefaultConfig returns the default scoring configuration.
func DefaultConfig() Config {
	return Config{
		DimensionWeight: 1.0,
		FamilyWeight:    0.1,
	}
}

// Result represents a perfume with its similarity score.
type Result struct {
	Perfume         *perfume.Perfume
	SimilarityScore float64 // 0.0 to 1.0
	AdjustedScore   float64 // With family adjustment
	Explanation     Explanation
}

// Explanation provides transparency for recommendations.
type Explanation struct {
	PrimaryMatch       string             // Dimension with closest match
	DimensionDistances map[string]float64 // Distance per dimension
	FamilyOverlap      []string           // Matching aroma families
}

// Scorer interface for computing similarity.
// Implementation in Epic 0.3.
type Scorer interface {
	Score(userPref preference.Vector, p *perfume.Perfume) Result
	Rank(userPref preference.Vector, perfumes []*perfume.Perfume, topN int) []Result
}

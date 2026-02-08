package engine

// This file contains scoring utilities for Epic 0.3.
// The actual scoring logic will be implemented in Epic 0.3 - Matching & Ranking Logic.
//
// Key requirements from Preference Logic v1.1:
// 1. Use Weighted Manhattan Distance for similarity
// 2. Family affinity adjustment is secondary (weight = 0.1)
// 3. SPL NEVER affects similarity or ranking
// 4. All logic must be deterministic

// ScoringConfig holds configuration for the scoring algorithm.
type ScoringConfig struct {
	// DimensionWeight is the weight for each dimension in distance calculation.
	// Default: 1.0 for all dimensions
	DimensionWeight float64

	// FamilyWeight is the weight for aroma family adjustment.
	// Default: 0.1 (per Preference Logic v1.1)
	FamilyWeight float64
}

// DefaultScoringConfig returns the default scoring configuration.
func DefaultScoringConfig() ScoringConfig {
	return ScoringConfig{
		DimensionWeight: 1.0,
		FamilyWeight:    0.1,
	}
}

// ScoredPerfume represents a perfume with its similarity score.
// Used for ranking results.
type ScoredPerfume struct {
	Perfume         *Perfume
	SimilarityScore float64 // 0.0 to 1.0, higher = more similar
	AdjustedScore   float64 // Similarity + family adjustment

	// Explanation contains why this perfume was recommended.
	MatchExplanation MatchExplanation
}

// MatchExplanation provides transparency for recommendations.
type MatchExplanation struct {
	// PrimaryMatch is the dimension with closest match.
	PrimaryMatch string

	// DimensionDistances shows distance per dimension.
	DimensionDistances map[string]float64

	// FamilyOverlap indicates matching aroma families.
	FamilyOverlap []string
}

// Scorer interface for computing similarity between preferences and perfumes.
// Implementation will be in Epic 0.3.
type Scorer interface {
	// Score calculates the similarity between a user preference and a perfume.
	Score(userPref PreferenceVector, perfume *Perfume) ScoredPerfume

	// Rank sorts perfumes by similarity score (descending).
	Rank(userPref PreferenceVector, perfumes []*Perfume, topN int) []ScoredPerfume
}

// Note: Actual implementation will be added in Epic 0.3
// - Manhattan distance calculation
// - Family affinity adjustment
// - Ranking with tie-breaking
// - Diversification to avoid homogeneous results

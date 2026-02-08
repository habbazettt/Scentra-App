package scoring

import (
	"math"
	"sort"

	"github.com/scentra/scentra-server/internal/domain"
	"github.com/scentra/scentra-server/internal/perfume"
	"github.com/scentra/scentra-server/internal/preference"
)

// ManhattanScorer implements the Scorer interface using Weighted Manhattan Distance.
// Per Preference Logic v1.1:
// - distance = Σ |user_dim - perfume_dim| × weight
// - similarity = 1 - (distance / max_distance)
// - SPL does NOT affect scoring
type ManhattanScorer struct {
	Config Config
}

// NewManhattanScorer creates a scorer with default configuration.
func NewManhattanScorer() *ManhattanScorer {
	return &ManhattanScorer{Config: DefaultConfig()}
}

// NewManhattanScorerWithConfig creates a scorer with custom configuration.
func NewManhattanScorerWithConfig(cfg Config) *ManhattanScorer {
	return &ManhattanScorer{Config: cfg}
}

// Score calculates similarity between user preference and a perfume.
// SPL is explicitly NOT used in scoring (per Preference Logic v1.1 Section 8).
func (s *ManhattanScorer) Score(userPref preference.Vector, p *perfume.Perfume) Result {
	// Calculate Manhattan distance for each dimension
	distances := make(map[string]float64)
	totalDistance := 0.0

	for _, dim := range domain.AllDimensions {
		userVal, _ := userPref.Get(dim)
		perfumeVal := p.AromaProfile.GetDimensionScore(dim)

		dist := math.Abs(userVal-perfumeVal) * s.Config.DimensionWeight
		distances[dim] = dist
		totalDistance += dist
	}

	// Max possible distance = 2.0 per dimension × 5 dimensions × weight
	maxDistance := 2.0 * float64(len(domain.AllDimensions)) * s.Config.DimensionWeight

	// Similarity = 1 - (distance / max_distance)
	similarity := 1.0 - (totalDistance / maxDistance)
	if similarity < 0 {
		similarity = 0
	}

	// Family adjustment (secondary)
	familyOverlap := s.calculateFamilyOverlap(userPref, p)
	adjustedScore := similarity + (float64(len(familyOverlap)) * s.Config.FamilyWeight * 0.1)
	if adjustedScore > 1.0 {
		adjustedScore = 1.0
	}

	// Find primary match (dimension with smallest distance)
	primaryMatch := s.findPrimaryMatch(distances)

	return Result{
		Perfume:         p,
		SimilarityScore: similarity,
		AdjustedScore:   adjustedScore,
		Explanation: Explanation{
			PrimaryMatch:       primaryMatch,
			DimensionDistances: distances,
			FamilyOverlap:      familyOverlap,
		},
	}
}

// calculateFamilyOverlap finds matching aroma families based on user preference tendency.
func (s *ManhattanScorer) calculateFamilyOverlap(userPref preference.Vector, p *perfume.Perfume) []string {
	var overlap []string

	// Simple heuristic: if perfume has families and user has strong preferences,
	// check if they align (this is a simplified version)
	for family, weight := range p.AromaProfile.FamilyWeights {
		if weight >= 0.3 { // Only consider significant family weights
			overlap = append(overlap, family)
		}
	}

	return overlap
}

// findPrimaryMatch finds the dimension with the closest match (smallest distance).
func (s *ManhattanScorer) findPrimaryMatch(distances map[string]float64) string {
	minDist := math.MaxFloat64
	primaryMatch := ""

	for dim, dist := range distances {
		if dist < minDist {
			minDist = dist
			primaryMatch = dim
		}
	}

	return primaryMatch
}

// Rank sorts perfumes by similarity and returns top N with diversification.
func (s *ManhattanScorer) Rank(userPref preference.Vector, perfumes []*perfume.Perfume, topN int) []Result {
	if len(perfumes) == 0 {
		return []Result{}
	}

	// Score all perfumes
	results := make([]Result, len(perfumes))
	for i, p := range perfumes {
		results[i] = s.Score(userPref, p)
	}

	// Sort by adjusted score descending (deterministic)
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].AdjustedScore != results[j].AdjustedScore {
			return results[i].AdjustedScore > results[j].AdjustedScore
		}
		// Tie-breaker: use perfume ID for deterministic ordering
		return results[i].Perfume.ID < results[j].Perfume.ID
	})

	// Apply diversification if scores are close
	results = s.diversifyResults(results, topN)

	// Return top N
	if topN > len(results) {
		topN = len(results)
	}

	return results[:topN]
}

// diversifyResults ensures variety in aroma families when scores are close.
// Per Preference Logic v1.1 Section 9: "variasikan aroma family, hindari hasil terlalu homogen"
func (s *ManhattanScorer) diversifyResults(results []Result, topN int) []Result {
	if len(results) <= topN {
		return results
	}

	const closeScoreThreshold = 0.05 // Scores within 5% are considered "close"

	diversified := make([]Result, 0, topN)
	usedFamilies := make(map[string]bool)

	for _, r := range results {
		if len(diversified) >= topN {
			break
		}

		primaryFamily := r.Perfume.PrimaryFamily()

		// If this is the first result or family not yet used, add it
		if len(diversified) == 0 || !usedFamilies[primaryFamily] {
			diversified = append(diversified, r)
			if primaryFamily != "" {
				usedFamilies[primaryFamily] = true
			}
			continue
		}

		// If score is significantly higher, add anyway (quality over diversity)
		if len(diversified) > 0 {
			scoreDiff := diversified[len(diversified)-1].AdjustedScore - r.AdjustedScore
			if scoreDiff > closeScoreThreshold {
				diversified = append(diversified, r)
				if primaryFamily != "" {
					usedFamilies[primaryFamily] = true
				}
			}
		}
	}

	// If we don't have enough results, fill from remaining
	for _, r := range results {
		if len(diversified) >= topN {
			break
		}
		found := false
		for _, d := range diversified {
			if d.Perfume.ID == r.Perfume.ID {
				found = true
				break
			}
		}
		if !found {
			diversified = append(diversified, r)
		}
	}

	return diversified
}

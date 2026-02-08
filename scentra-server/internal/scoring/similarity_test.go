package scoring

import (
	"testing"

	"github.com/scentra/scentra-server/internal/domain"
	"github.com/scentra/scentra-server/internal/perfume"
	"github.com/scentra/scentra-server/internal/preference"
)

func createTestPerfume(id string, warmCool, sweetDry, freshSpicy, lightDense, softSharp float64) *perfume.Perfume {
	p := perfume.New(id, "Test "+id, "TestBrand")
	p.AromaProfile.SetAllDimensions(warmCool, sweetDry, freshSpicy, lightDense, softSharp)
	return p
}

func TestManhattanScorer_Score_PerfectMatch(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()
	userPref.Set(domain.DimWarmCool, 0.5)
	userPref.Set(domain.DimSweetDry, -0.3)

	// Perfume with same values
	p := createTestPerfume("p1", 0.5, -0.3, 0, 0, 0)

	result := scorer.Score(userPref, p)

	// Should have high similarity
	if result.SimilarityScore < 0.9 {
		t.Errorf("Perfect match should have high similarity, got %f", result.SimilarityScore)
	}
}

func TestManhattanScorer_Score_OppositeMatch(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()
	userPref.Set(domain.DimWarmCool, 1.0)

	// Perfume with opposite value
	p := createTestPerfume("p1", -1.0, 0, 0, 0, 0)

	result := scorer.Score(userPref, p)

	// Should have lower similarity due to opposite WarmCool
	if result.SimilarityScore > 0.9 {
		t.Errorf("Opposite values should reduce similarity, got %f", result.SimilarityScore)
	}
}

func TestManhattanScorer_Score_SPLNotUsed(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()

	// Two perfumes with same aroma but different SPL
	p1 := createTestPerfume("p1", 0.5, 0.5, 0, 0, 0)
	p1.SPLProfile.Sillage = 1
	p1.SPLProfile.Projection = 1
	p1.SPLProfile.Longevity = 1

	p2 := createTestPerfume("p2", 0.5, 0.5, 0, 0, 0)
	p2.SPLProfile.Sillage = 5
	p2.SPLProfile.Projection = 5
	p2.SPLProfile.Longevity = 5

	result1 := scorer.Score(userPref, p1)
	result2 := scorer.Score(userPref, p2)

	// SPL should NOT affect similarity score
	if result1.SimilarityScore != result2.SimilarityScore {
		t.Errorf("SPL should not affect scoring: p1=%f, p2=%f", result1.SimilarityScore, result2.SimilarityScore)
	}
}

func TestManhattanScorer_Rank_Ordering(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()
	userPref.Set(domain.DimWarmCool, 0.8)

	perfumes := []*perfume.Perfume{
		createTestPerfume("worst", -0.8, 0, 0, 0, 0), // Opposite
		createTestPerfume("best", 0.8, 0, 0, 0, 0),   // Perfect match
		createTestPerfume("medium", 0.3, 0, 0, 0, 0), // Partial match
	}

	results := scorer.Rank(userPref, perfumes, 3)

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	// Best should be first
	if results[0].Perfume.ID != "best" {
		t.Errorf("Best match should be first, got %s", results[0].Perfume.ID)
	}

	// Worst should be last
	if results[2].Perfume.ID != "worst" {
		t.Errorf("Worst match should be last, got %s", results[2].Perfume.ID)
	}
}

func TestManhattanScorer_Rank_Deterministic(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()
	userPref.Set(domain.DimWarmCool, 0.5)

	perfumes := []*perfume.Perfume{
		createTestPerfume("a", 0.5, 0, 0, 0, 0),
		createTestPerfume("b", 0.5, 0, 0, 0, 0),
		createTestPerfume("c", 0.5, 0, 0, 0, 0),
	}

	// Run multiple times - should always produce same order
	firstRun := scorer.Rank(userPref, perfumes, 3)
	secondRun := scorer.Rank(userPref, perfumes, 3)

	for i := range firstRun {
		if firstRun[i].Perfume.ID != secondRun[i].Perfume.ID {
			t.Errorf("Ranking should be deterministic: run1[%d]=%s, run2[%d]=%s",
				i, firstRun[i].Perfume.ID, i, secondRun[i].Perfume.ID)
		}
	}
}

func TestManhattanScorer_Rank_TopN(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()

	perfumes := []*perfume.Perfume{
		createTestPerfume("p1", 0.1, 0, 0, 0, 0),
		createTestPerfume("p2", 0.2, 0, 0, 0, 0),
		createTestPerfume("p3", 0.3, 0, 0, 0, 0),
		createTestPerfume("p4", 0.4, 0, 0, 0, 0),
		createTestPerfume("p5", 0.5, 0, 0, 0, 0),
	}

	results := scorer.Rank(userPref, perfumes, 3)

	if len(results) != 3 {
		t.Errorf("Expected 3 results (topN), got %d", len(results))
	}
}

func TestManhattanScorer_Explanation(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()
	userPref.Set(domain.DimWarmCool, 0.5)

	p := createTestPerfume("p1", 0.5, -0.5, 0, 0, 0)

	result := scorer.Score(userPref, p)

	// Should have explanation
	if result.Explanation.PrimaryMatch == "" {
		t.Error("Should have a primary match dimension")
	}

	if len(result.Explanation.DimensionDistances) != 5 {
		t.Errorf("Should have 5 dimension distances, got %d", len(result.Explanation.DimensionDistances))
	}

	// WarmCool should have smallest distance (perfect match)
	if result.Explanation.DimensionDistances[domain.DimWarmCool] > result.Explanation.DimensionDistances[domain.DimSweetDry] {
		t.Error("WarmCool should have smaller distance than SweetDry")
	}
}

func TestManhattanScorer_FamilyAdjustment(t *testing.T) {
	scorer := NewManhattanScorer()

	userPref := preference.NewVector()

	// Two perfumes with same aroma scores
	p1 := createTestPerfume("p1", 0.5, 0.5, 0, 0, 0)
	// No family weights

	p2 := createTestPerfume("p2", 0.5, 0.5, 0, 0, 0)
	p2.AromaProfile.SetFamilyWeight("woody", 0.6)
	p2.AromaProfile.SetFamilyWeight("spicy", 0.4)

	result1 := scorer.Score(userPref, p1)
	result2 := scorer.Score(userPref, p2)

	// p2 should have slightly higher adjusted score due to family overlap
	if result2.AdjustedScore < result1.AdjustedScore {
		t.Log("Family adjustment may increase score when families match preferences")
	}

	// Similarity score should be the same (families only affect adjustment)
	if result1.SimilarityScore != result2.SimilarityScore {
		t.Errorf("Base similarity should be same: p1=%f, p2=%f", result1.SimilarityScore, result2.SimilarityScore)
	}
}

func TestManhattanScorer_EmptyPerfumes(t *testing.T) {
	scorer := NewManhattanScorer()
	userPref := preference.NewVector()

	results := scorer.Rank(userPref, []*perfume.Perfume{}, 3)

	if len(results) != 0 {
		t.Errorf("Empty input should return empty results, got %d", len(results))
	}
}

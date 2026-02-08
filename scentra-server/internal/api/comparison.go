package api

import (
	"math"

	"github.com/gofiber/fiber/v2"
	"github.com/scentra/scentra-server/internal/domain"
	"github.com/scentra/scentra-server/internal/perfume"
)

// PerfumeSummary is a brief summary of a perfume for comparison.
type PerfumeSummary struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Brand       string   `json:"brand"`
	ReleaseYear *int     `json:"release_year,omitempty"`
	Families    []string `json:"families"`
}

// DimensionComparison shows the difference for a single aroma dimension.
type DimensionComparison struct {
	Dimension      string  `json:"dimension"`
	DimensionLabel string  `json:"dimension_label"`
	ValueA         float64 `json:"value_a"`
	ValueB         float64 `json:"value_b"`
	Difference     float64 `json:"difference"`
	Interpretation string  `json:"interpretation"`
}

// AromaComparison contains the full aroma comparison payload.
type AromaComparison struct {
	Dimensions        []DimensionComparison `json:"dimensions"`
	OverallSimilarity float64               `json:"overall_similarity"`
	SimilarityLabel   string                `json:"similarity_label"`
	CommonFamilies    []string              `json:"common_families"`
	UniqueFamiliesA   []string              `json:"unique_families_a"`
	UniqueFamiliesB   []string              `json:"unique_families_b"`
}

// SPLDimensionComparison shows the difference for a single SPL dimension.
type SPLDimensionComparison struct {
	Dimension  string `json:"dimension"`
	ValueA     int    `json:"value_a"`
	ValueB     int    `json:"value_b"`
	LabelA     string `json:"label_a"`
	LabelB     string `json:"label_b"`
	Difference int    `json:"difference"`
}

// SPLComparison contains the full SPL comparison payload.
type SPLComparison struct {
	Dimensions []SPLDimensionComparison `json:"dimensions"`
	WarningsA  []string                 `json:"warnings_a"`
	WarningsB  []string                 `json:"warnings_b"`
	Verdict    string                   `json:"verdict"`
}

// ComparisonResponse is the full comparison result.
type ComparisonResponse struct {
	PerfumeA        PerfumeSummary  `json:"perfume_a"`
	PerfumeB        PerfumeSummary  `json:"perfume_b"`
	AromaComparison AromaComparison `json:"aroma_comparison"`
	SPLComparison   SPLComparison   `json:"spl_comparison"`
}

// handleCompare compares two perfumes.
// GET /api/v1/compare?perfume_a=id1&perfume_b=id2
func (s *Server) handleCompare(c *fiber.Ctx) error {
	perfumeAID := c.Query("perfume_a")
	perfumeBID := c.Query("perfume_b")

	if perfumeAID == "" || perfumeBID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Both perfume_a and perfume_b are required",
		})
	}

	if perfumeAID == perfumeBID {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Cannot compare a perfume with itself",
		})
	}

	// Get perfumes
	perfumeA, okA := s.PerfumeRepo.GetByID(perfumeAID)
	if !okA {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Perfume A not found: " + perfumeAID,
		})
	}

	perfumeB, okB := s.PerfumeRepo.GetByID(perfumeBID)
	if !okB {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Perfume B not found: " + perfumeBID,
		})
	}

	// Build perfume summaries
	summaryA := PerfumeSummary{
		ID:          perfumeA.ID,
		Name:        perfumeA.Name,
		Brand:       perfumeA.Brand,
		ReleaseYear: perfumeA.ReleaseYear,
		Families:    perfumeA.GetAromaFamilies(),
	}
	summaryB := PerfumeSummary{
		ID:          perfumeB.ID,
		Name:        perfumeB.Name,
		Brand:       perfumeB.Brand,
		ReleaseYear: perfumeB.ReleaseYear,
		Families:    perfumeB.GetAromaFamilies(),
	}

	// Build aroma comparison
	aromaComp := buildAromaComparisonPayload(perfumeA, perfumeB)

	// Build SPL comparison
	splComp := buildSPLComparisonPayload(perfumeA, perfumeB)

	return c.JSON(ComparisonResponse{
		PerfumeA:        summaryA,
		PerfumeB:        summaryB,
		AromaComparison: aromaComp,
		SPLComparison:   splComp,
	})
}

// buildAromaComparisonPayload creates the aroma comparison payload.
func buildAromaComparisonPayload(a, b *perfume.Perfume) AromaComparison {
	dimLabels := map[string]string{
		domain.DimWarmCool:   "Warmth/Coolness",
		domain.DimSweetDry:   "Sweet/Dry",
		domain.DimFreshSpicy: "Fresh/Spicy",
		domain.DimLightDense: "Light/Dense",
		domain.DimSoftSharp:  "Soft/Sharp",
	}

	dimensions := make([]DimensionComparison, 0, len(domain.AllDimensions))
	totalDistance := 0.0

	for _, dim := range domain.AllDimensions {
		valA := a.AromaProfile.GetDimensionScore(dim)
		valB := b.AromaProfile.GetDimensionScore(dim)
		diff := valA - valB
		absDiff := math.Abs(diff)
		totalDistance += absDiff

		interpretation := getDimensionInterpretation(dim, valA, valB)

		dimensions = append(dimensions, DimensionComparison{
			Dimension:      dim,
			DimensionLabel: dimLabels[dim],
			ValueA:         valA,
			ValueB:         valB,
			Difference:     diff,
			Interpretation: interpretation,
		})
	}

	// Calculate overall similarity (1 - normalized distance)
	maxDistance := 2.0 * float64(len(domain.AllDimensions))
	similarity := 1.0 - (totalDistance / maxDistance)
	if similarity < 0 {
		similarity = 0
	}

	// Find common and unique families
	familiesA := a.GetAromaFamilies()
	familiesB := b.GetAromaFamilies()
	commonFamilies, uniqueA, uniqueB := compareFamilies(familiesA, familiesB)

	return AromaComparison{
		Dimensions:        dimensions,
		OverallSimilarity: similarity,
		SimilarityLabel:   getSimilarityLabel(similarity),
		CommonFamilies:    commonFamilies,
		UniqueFamiliesA:   uniqueA,
		UniqueFamiliesB:   uniqueB,
	}
}

// buildSPLComparisonPayload creates the SPL comparison payload.
func buildSPLComparisonPayload(a, b *perfume.Perfume) SPLComparison {
	dimensions := []SPLDimensionComparison{
		{
			Dimension:  "sillage",
			ValueA:     a.SPLProfile.Sillage,
			ValueB:     b.SPLProfile.Sillage,
			LabelA:     a.SPLProfile.SillageLabel(),
			LabelB:     b.SPLProfile.SillageLabel(),
			Difference: a.SPLProfile.Sillage - b.SPLProfile.Sillage,
		},
		{
			Dimension:  "projection",
			ValueA:     a.SPLProfile.Projection,
			ValueB:     b.SPLProfile.Projection,
			LabelA:     a.SPLProfile.ProjectionLabel(),
			LabelB:     b.SPLProfile.ProjectionLabel(),
			Difference: a.SPLProfile.Projection - b.SPLProfile.Projection,
		},
		{
			Dimension:  "longevity",
			ValueA:     a.SPLProfile.Longevity,
			ValueB:     b.SPLProfile.Longevity,
			LabelA:     a.SPLProfile.LongevityLabel(),
			LabelB:     b.SPLProfile.LongevityLabel(),
			Difference: a.SPLProfile.Longevity - b.SPLProfile.Longevity,
		},
	}

	warningsA := a.SPLProfile.ContextWarnings()
	warningsB := b.SPLProfile.ContextWarnings()
	if warningsA == nil {
		warningsA = []string{}
	}
	if warningsB == nil {
		warningsB = []string{}
	}

	verdict := getSPLVerdict(a.SPLProfile, b.SPLProfile)

	return SPLComparison{
		Dimensions: dimensions,
		WarningsA:  warningsA,
		WarningsB:  warningsB,
		Verdict:    verdict,
	}
}

// getDimensionInterpretation provides a human-readable interpretation.
func getDimensionInterpretation(dim string, valA, valB float64) string {
	diff := valA - valB
	absDiff := math.Abs(diff)

	if absDiff < 0.2 {
		return "Very similar"
	}

	dimDescriptions := map[string][2]string{
		domain.DimWarmCool:   {"warmer", "cooler"},
		domain.DimSweetDry:   {"sweeter", "drier"},
		domain.DimFreshSpicy: {"fresher", "spicier"},
		domain.DimLightDense: {"lighter", "denser"},
		domain.DimSoftSharp:  {"softer", "sharper"},
	}

	desc, ok := dimDescriptions[dim]
	if !ok {
		return "Different"
	}

	intensity := "slightly"
	if absDiff >= 0.5 {
		intensity = "much"
	} else if absDiff >= 0.3 {
		intensity = "noticeably"
	}

	if diff > 0 {
		return "A is " + intensity + " " + desc[0] + " than B"
	}
	return "A is " + intensity + " " + desc[1] + " than B"
}

// getSimilarityLabel returns a human-readable similarity label.
func getSimilarityLabel(similarity float64) string {
	if similarity >= 0.9 {
		return "Nearly identical"
	}
	if similarity >= 0.75 {
		return "Very similar"
	}
	if similarity >= 0.5 {
		return "Somewhat similar"
	}
	if similarity >= 0.25 {
		return "Quite different"
	}
	return "Very different"
}

// compareFamilies finds common and unique families between two perfumes.
func compareFamilies(familiesA, familiesB []string) (common, uniqueA, uniqueB []string) {
	setA := make(map[string]bool)
	setB := make(map[string]bool)

	for _, f := range familiesA {
		setA[f] = true
	}
	for _, f := range familiesB {
		setB[f] = true
	}

	for f := range setA {
		if setB[f] {
			common = append(common, f)
		} else {
			uniqueA = append(uniqueA, f)
		}
	}
	for f := range setB {
		if !setA[f] {
			uniqueB = append(uniqueB, f)
		}
	}

	if common == nil {
		common = []string{}
	}
	if uniqueA == nil {
		uniqueA = []string{}
	}
	if uniqueB == nil {
		uniqueB = []string{}
	}

	return common, uniqueA, uniqueB
}

// getSPLVerdict provides an overall verdict comparing SPL profiles.
func getSPLVerdict(a, b perfume.SPLProfile) string {
	avgA := a.Average()
	avgB := b.Average()
	diff := avgA - avgB

	if math.Abs(diff) < 0.5 {
		return "Both perfumes have similar overall performance"
	}

	if diff > 0 {
		return "Perfume A has stronger overall performance (sillage, projection, longevity)"
	}
	return "Perfume B has stronger overall performance (sillage, projection, longevity)"
}

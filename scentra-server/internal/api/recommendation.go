package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/scentra/scentra-server/internal/domain"
	"github.com/scentra/scentra-server/internal/scoring"
)

// RecommendationRequest contains query parameters for recommendations.
type RecommendationRequest struct {
	SessionID string `query:"session_id"`
	TopN      int    `query:"top_n"`
}

// PerfumeRecommendation represents a single recommendation with explanation.
type PerfumeRecommendation struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Brand            string           `json:"brand"`
	ReleaseYear      *int             `json:"release_year,omitempty"`
	SimilarityScore  float64          `json:"similarity_score"`
	AdjustedScore    float64          `json:"adjusted_score"`
	AromaExplanation AromaExplanation `json:"aroma_explanation"`
	SPLContext       SPLContext       `json:"spl_context"`
}

// AromaExplanation provides transparency for the recommendation.
type AromaExplanation struct {
	PrimaryMatch       string             `json:"primary_match"`
	MatchDescription   string             `json:"match_description"`
	DimensionDistances map[string]float64 `json:"dimension_distances"`
	FamilyOverlap      []string           `json:"family_overlap"`
}

// SPLContext provides performance context (NOT used for scoring).
type SPLContext struct {
	Sillage         int      `json:"sillage"`
	Projection      int      `json:"projection"`
	Longevity       int      `json:"longevity"`
	SillageLabel    string   `json:"sillage_label"`
	ProjectionLabel string   `json:"projection_label"`
	LongevityLabel  string   `json:"longevity_label"`
	Warnings        []string `json:"warnings"`
}

// RecommendationResponse contains the list of recommendations.
type RecommendationResponse struct {
	SessionID       string                  `json:"session_id"`
	UserPreferences map[string]float64      `json:"user_preferences"`
	ConfidenceLevel float64                 `json:"confidence_level"`
	ConfidenceLabel string                  `json:"confidence_label"`
	Recommendations []PerfumeRecommendation `json:"recommendations"`
	TotalPerfumes   int                     `json:"total_perfumes"`
}

// handleGetRecommendations returns personalized recommendations.
// GET /api/v1/recommendations?session_id=xxx&top_n=3
func (s *Server) handleGetRecommendations(c *fiber.Ctx) error {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "session_id is required",
		})
	}

	// Get session
	sess, ok := s.SessionStore.Get(sessionID)
	if !ok {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Session not found or expired",
		})
	}

	// Get top N (default 3)
	topN := c.QueryInt("top_n", 3)
	if topN < 1 || topN > 10 {
		topN = 3
	}

	// Get all perfumes
	perfumes := s.PerfumeRepo.GetAll()

	// Score and rank perfumes
	scorer := scoring.NewManhattanScorer()
	results := scorer.Rank(sess.Preferences, perfumes, topN)

	// Build response with explanations
	recommendations := make([]PerfumeRecommendation, len(results))
	for i, result := range results {
		p := result.Perfume

		// Build aroma explanation
		aromaExp := buildAromaExplanation(result)

		// Build SPL context (NOT used for scoring - per Preference Logic v1.1)
		splCtx := SPLContext{
			Sillage:         p.SPLProfile.Sillage,
			Projection:      p.SPLProfile.Projection,
			Longevity:       p.SPLProfile.Longevity,
			SillageLabel:    p.SPLProfile.SillageLabel(),
			ProjectionLabel: p.SPLProfile.ProjectionLabel(),
			LongevityLabel:  p.SPLProfile.LongevityLabel(),
			Warnings:        p.SPLProfile.ContextWarnings(),
		}

		recommendations[i] = PerfumeRecommendation{
			ID:               p.ID,
			Name:             p.Name,
			Brand:            p.Brand,
			ReleaseYear:      p.ReleaseYear,
			SimilarityScore:  result.SimilarityScore,
			AdjustedScore:    result.AdjustedScore,
			AromaExplanation: aromaExp,
			SPLContext:       splCtx,
		}
	}

	return c.JSON(RecommendationResponse{
		SessionID:       sess.ID,
		UserPreferences: sess.Preferences.ToMap(),
		ConfidenceLevel: sess.Preferences.ConfidenceLevel(),
		ConfidenceLabel: sess.Preferences.ConfidenceLabel(),
		Recommendations: recommendations,
		TotalPerfumes:   len(perfumes),
	})
}

// buildAromaExplanation creates a human-readable explanation.
func buildAromaExplanation(result scoring.Result) AromaExplanation {
	primaryMatch := result.Explanation.PrimaryMatch
	description := generateMatchDescription(primaryMatch, result.Explanation.DimensionDistances)

	return AromaExplanation{
		PrimaryMatch:       primaryMatch,
		MatchDescription:   description,
		DimensionDistances: result.Explanation.DimensionDistances,
		FamilyOverlap:      result.Explanation.FamilyOverlap,
	}
}

// generateMatchDescription creates a user-friendly description.
func generateMatchDescription(primaryMatch string, distances map[string]float64) string {
	dimLabels := map[string][2]string{
		domain.DimWarmCool:   {"warmth/coolness", "temperature"},
		domain.DimSweetDry:   {"sweetness/dryness", "sweetness"},
		domain.DimFreshSpicy: {"freshness/spiciness", "spice level"},
		domain.DimLightDense: {"lightness/density", "weight"},
		domain.DimSoftSharp:  {"softness/sharpness", "sharpness"},
	}

	if labels, ok := dimLabels[primaryMatch]; ok {
		return "Best match on " + labels[0] + " - aligns well with your " + labels[1] + " preference"
	}
	return "Good overall match with your aroma preferences"
}

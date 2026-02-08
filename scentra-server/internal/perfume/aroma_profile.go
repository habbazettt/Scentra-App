// Package perfume contains perfume-related entities and profiles.
package perfume

import "github.com/scentra/scentra-server/internal/domain"

// NoteLevel represents the position of a note in the fragrance pyramid.
type NoteLevel string

const (
	NoteTop    NoteLevel = "top"
	NoteMiddle NoteLevel = "middle"
	NoteBase   NoteLevel = "base"
)

// Note represents a specific aroma ingredient or impression.
// Notes are used for education and explanation, NOT for similarity scoring.
type Note struct {
	Name        string    `json:"name"`
	Level       NoteLevel `json:"level"`
	Description string    `json:"description,omitempty"`
}

// AromaProfile represents the aroma characteristics of a perfume.
// This is used for similarity matching against user preferences.
type AromaProfile struct {
	// DimensionScores contains the 5 aroma dimension values.
	// Keys should be one of domain.DimWarmCool, domain.DimSweetDry, etc.
	// Values are in the range [-1, +1].
	DimensionScores map[string]float64 `json:"dimension_scores"`

	// FamilyWeights maps aroma family names to their weight (0.0 - 1.0).
	// e.g., {"woody": 0.6, "spicy": 0.3}
	// Used for secondary ranking adjustments, NOT primary scoring.
	FamilyWeights map[string]float64 `json:"family_weights"`

	// DominantNotes contains the fragrance notes organized by pyramid level.
	DominantNotes map[NoteLevel][]Note `json:"dominant_notes"`
}

// NewAromaProfile creates an empty aroma profile with initialized maps.
func NewAromaProfile() AromaProfile {
	return AromaProfile{
		DimensionScores: make(map[string]float64),
		FamilyWeights:   make(map[string]float64),
		DominantNotes:   make(map[NoteLevel][]Note),
	}
}

// GetDimensionScore retrieves a dimension score, returning 0.0 if not set.
func (p *AromaProfile) GetDimensionScore(dimension string) float64 {
	if v, ok := p.DimensionScores[dimension]; ok {
		return v
	}
	return 0.0
}

// SetDimensionScore sets a dimension score, clamping to valid range.
func (p *AromaProfile) SetDimensionScore(dimension string, value float64) error {
	if !domain.IsValidDimension(dimension) {
		return domain.ErrInvalidDimension
	}
	p.DimensionScores[dimension] = domain.Clamp(value)
	return nil
}

// SetAllDimensions sets all 5 dimension scores at once.
func (p *AromaProfile) SetAllDimensions(warmCool, sweetDry, freshSpicy, lightDense, softSharp float64) {
	p.DimensionScores[domain.DimWarmCool] = domain.Clamp(warmCool)
	p.DimensionScores[domain.DimSweetDry] = domain.Clamp(sweetDry)
	p.DimensionScores[domain.DimFreshSpicy] = domain.Clamp(freshSpicy)
	p.DimensionScores[domain.DimLightDense] = domain.Clamp(lightDense)
	p.DimensionScores[domain.DimSoftSharp] = domain.Clamp(softSharp)
}

// GetFamilyWeight retrieves an aroma family weight, returning 0.0 if not set.
func (p *AromaProfile) GetFamilyWeight(family string) float64 {
	if w, ok := p.FamilyWeights[family]; ok {
		return w
	}
	return 0.0
}

// SetFamilyWeight sets the weight for an aroma family.
func (p *AromaProfile) SetFamilyWeight(family string, weight float64) {
	if weight < 0 {
		weight = 0
	}
	if weight > 1 {
		weight = 1
	}
	p.FamilyWeights[family] = weight
}

// AddNote adds a note to the appropriate pyramid level.
func (p *AromaProfile) AddNote(note Note) {
	if p.DominantNotes == nil {
		p.DominantNotes = make(map[NoteLevel][]Note)
	}
	p.DominantNotes[note.Level] = append(p.DominantNotes[note.Level], note)
}

// GetNotes retrieves all notes for a specific pyramid level.
func (p *AromaProfile) GetNotes(level NoteLevel) []Note {
	if notes, ok := p.DominantNotes[level]; ok {
		return notes
	}
	return []Note{}
}

// IsComplete checks if all 5 aroma dimensions are set.
func (p *AromaProfile) IsComplete() bool {
	for _, dim := range domain.AllDimensions {
		if _, ok := p.DimensionScores[dim]; !ok {
			return false
		}
	}
	return true
}

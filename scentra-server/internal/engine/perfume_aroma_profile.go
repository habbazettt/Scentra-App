package engine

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

// PerfumeAromaProfile represents the aroma characteristics of a perfume.
// This is used for similarity matching against user preferences.
type PerfumeAromaProfile struct {
	// DimensionScores contains the 5 aroma dimension values.
	// Keys should be one of DimWarmCool, DimSweetDry, etc.
	// Values are in the range [-1, +1].
	DimensionScores map[string]float64 `json:"dimension_scores"`

	// FamilyWeights maps aroma family names to their weight (0.0 - 1.0).
	// e.g., {"woody": 0.6, "spicy": 0.3}
	// Used for secondary ranking adjustments, NOT primary scoring.
	FamilyWeights map[string]float64 `json:"family_weights"`

	// DominantNotes contains the fragrance notes organized by pyramid level.
	DominantNotes map[NoteLevel][]Note `json:"dominant_notes"`
}

// NewPerfumeAromaProfile creates an empty aroma profile with initialized maps.
func NewPerfumeAromaProfile() PerfumeAromaProfile {
	return PerfumeAromaProfile{
		DimensionScores: make(map[string]float64),
		FamilyWeights:   make(map[string]float64),
		DominantNotes:   make(map[NoteLevel][]Note),
	}
}

// GetDimensionScore retrieves a dimension score, returning 0.0 if not set.
func (p *PerfumeAromaProfile) GetDimensionScore(dimension string) float64 {
	if v, ok := p.DimensionScores[dimension]; ok {
		return v
	}
	return 0.0
}

// SetDimensionScore sets a dimension score, clamping to valid range.
func (p *PerfumeAromaProfile) SetDimensionScore(dimension string, value float64) error {
	if !IsValidDimension(dimension) {
		return ErrInvalidDimension
	}
	p.DimensionScores[dimension] = Clamp(value)
	return nil
}

// SetAllDimensions sets all 5 dimension scores at once.
func (p *PerfumeAromaProfile) SetAllDimensions(warmCool, sweetDry, freshSpicy, lightDense, softSharp float64) {
	p.DimensionScores[DimWarmCool] = Clamp(warmCool)
	p.DimensionScores[DimSweetDry] = Clamp(sweetDry)
	p.DimensionScores[DimFreshSpicy] = Clamp(freshSpicy)
	p.DimensionScores[DimLightDense] = Clamp(lightDense)
	p.DimensionScores[DimSoftSharp] = Clamp(softSharp)
}

// GetFamilyWeight retrieves an aroma family weight, returning 0.0 if not set.
func (p *PerfumeAromaProfile) GetFamilyWeight(family string) float64 {
	if w, ok := p.FamilyWeights[family]; ok {
		return w
	}
	return 0.0
}

// SetFamilyWeight sets the weight for an aroma family.
func (p *PerfumeAromaProfile) SetFamilyWeight(family string, weight float64) {
	// Clamp family weight to [0, 1]
	if weight < 0 {
		weight = 0
	}
	if weight > 1 {
		weight = 1
	}
	p.FamilyWeights[family] = weight
}

// AddNote adds a note to the appropriate pyramid level.
func (p *PerfumeAromaProfile) AddNote(note Note) {
	if p.DominantNotes == nil {
		p.DominantNotes = make(map[NoteLevel][]Note)
	}
	p.DominantNotes[note.Level] = append(p.DominantNotes[note.Level], note)
}

// GetNotes retrieves all notes for a specific pyramid level.
func (p *PerfumeAromaProfile) GetNotes(level NoteLevel) []Note {
	if notes, ok := p.DominantNotes[level]; ok {
		return notes
	}
	return []Note{}
}

// IsComplete checks if all 5 aroma dimensions are set.
func (p *PerfumeAromaProfile) IsComplete() bool {
	for _, dim := range AllDimensions {
		if _, ok := p.DimensionScores[dim]; !ok {
			return false
		}
	}
	return true
}

// ToPreferenceVector converts this profile to a PreferenceVector for comparison.
func (p *PerfumeAromaProfile) ToPreferenceVector() PreferenceVector {
	return PreferenceVector{
		WarmCool:   p.GetDimensionScore(DimWarmCool),
		SweetDry:   p.GetDimensionScore(DimSweetDry),
		FreshSpicy: p.GetDimensionScore(DimFreshSpicy),
		LightDense: p.GetDimensionScore(DimLightDense),
		SoftSharp:  p.GetDimensionScore(DimSoftSharp),
	}
}

package engine

// Perfume represents a complete perfume entity with aroma and performance profiles.
type Perfume struct {
	// Core identification
	ID          string `json:"id"`
	Name        string `json:"name"`
	Brand       string `json:"brand"`
	ReleaseYear *int   `json:"release_year,omitempty"` // optional

	// Aroma characteristics (used for similarity matching)
	AromaProfile PerfumeAromaProfile `json:"aroma_profile"`

	// Performance characteristics (NOT used for scoring, per Preference Logic v1.1)
	SPLProfile PerfumeSPLProfile `json:"spl_profile"`
}

// NewPerfume creates a new perfume with initialized profiles.
func NewPerfume(id, name, brand string) *Perfume {
	return &Perfume{
		ID:           id,
		Name:         name,
		Brand:        brand,
		AromaProfile: NewPerfumeAromaProfile(),
		SPLProfile:   PerfumeSPLProfile{Sillage: 3, Projection: 3, Longevity: 3}, // default moderate
	}
}

// SetReleaseYear sets the optional release year.
func (p *Perfume) SetReleaseYear(year int) {
	p.ReleaseYear = &year
}

// IsComplete checks if the perfume has all required data.
func (p *Perfume) IsComplete() bool {
	if p.ID == "" || p.Name == "" || p.Brand == "" {
		return false
	}
	if !p.AromaProfile.IsComplete() {
		return false
	}
	if !p.SPLProfile.IsValid() {
		return false
	}
	return true
}

// GetAromaFamilies returns a list of aroma families sorted by weight (descending).
func (p *Perfume) GetAromaFamilies() []string {
	families := make([]string, 0, len(p.AromaProfile.FamilyWeights))
	for family := range p.AromaProfile.FamilyWeights {
		families = append(families, family)
	}
	// Simple bubble sort by weight (for small maps, this is fine)
	for i := 0; i < len(families)-1; i++ {
		for j := i + 1; j < len(families); j++ {
			if p.AromaProfile.FamilyWeights[families[i]] < p.AromaProfile.FamilyWeights[families[j]] {
				families[i], families[j] = families[j], families[i]
			}
		}
	}
	return families
}

// PrimaryFamily returns the dominant aroma family, if any.
func (p *Perfume) PrimaryFamily() string {
	families := p.GetAromaFamilies()
	if len(families) > 0 {
		return families[0]
	}
	return ""
}

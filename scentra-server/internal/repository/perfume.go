// Package repository provides data access for perfumes.
package repository

import (
	"github.com/scentra/scentra-server/internal/domain"
	"github.com/scentra/scentra-server/internal/perfume"
)

// PerfumeRepository provides access to perfume data.
type PerfumeRepository struct {
	perfumes []*perfume.Perfume
}

// NewPerfumeRepository creates a repository with sample data.
func NewPerfumeRepository() *PerfumeRepository {
	return &PerfumeRepository{
		perfumes: createSamplePerfumes(),
	}
}

// GetAll returns all perfumes.
func (r *PerfumeRepository) GetAll() []*perfume.Perfume {
	return r.perfumes
}

// GetByID returns a perfume by ID.
func (r *PerfumeRepository) GetByID(id string) (*perfume.Perfume, bool) {
	for _, p := range r.perfumes {
		if p.ID == id {
			return p, true
		}
	}
	return nil, false
}

// createSamplePerfumes creates perfume catalog with Indonesian local brands.
func createSamplePerfumes() []*perfume.Perfume {
	perfumes := make([]*perfume.Perfume, 0)

	// ============================================
	// HMNS (Indonesia) - Actual Products
	// ============================================

	// HMNS Alpha - Fresh citrus, unisex
	hmns1 := perfume.New("hmns-alpha", "Alpha", "HMNS")
	hmns1.AromaProfile.SetAllDimensions(0.5, 0.2, -0.4, -0.3, 0.0)
	hmns1.AromaProfile.SetFamilyWeight("citrus", 0.5)
	hmns1.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	hmns1.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year := 2020
	hmns1.ReleaseYear = &year
	perfumes = append(perfumes, hmns1)

	// HMNS Farhampton - Warm, elegant, romantic
	hmns2 := perfume.New("hmns-farhampton", "Farhampton", "HMNS")
	hmns2.AromaProfile.SetAllDimensions(-0.5, -0.3, 0.3, 0.3, 0.0)
	hmns2.AromaProfile.SetFamilyWeight("woody", 0.5)
	hmns2.AromaProfile.SetFamilyWeight("oriental", 0.3)
	hmns2.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2020
	hmns2.ReleaseYear = &year
	perfumes = append(perfumes, hmns2)

	// HMNS The Perfection - Woody, masculine
	hmns3 := perfume.New("hmns-the-perfection", "The Perfection", "HMNS")
	hmns3.AromaProfile.SetAllDimensions(-0.2, 0.3, 0.4, 0.4, 0.2)
	hmns3.AromaProfile.SetFamilyWeight("woody", 0.6)
	hmns3.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	hmns3.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2021
	hmns3.ReleaseYear = &year
	perfumes = append(perfumes, hmns3)

	// HMNS EOS (Essence of The Sun) - Tropical, sweet, long-lasting
	hmns4 := perfume.New("hmns-eos", "Essence of The Sun", "HMNS")
	hmns4.AromaProfile.SetAllDimensions(0.3, -0.5, -0.3, -0.1, -0.2)
	hmns4.AromaProfile.SetFamilyWeight("fruity", 0.5)
	hmns4.AromaProfile.SetFamilyWeight("floral", 0.3)
	hmns4.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2021
	hmns4.ReleaseYear = &year
	perfumes = append(perfumes, hmns4)

	// HMNS Philea - Feminine, floral, powdery
	hmns5 := perfume.New("hmns-philea", "Philea", "HMNS")
	hmns5.AromaProfile.SetAllDimensions(0.2, -0.3, -0.4, -0.3, -0.4)
	hmns5.AromaProfile.SetFamilyWeight("floral", 0.6)
	hmns5.AromaProfile.SetFamilyWeight("powdery", 0.3)
	hmns5.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2021
	hmns5.ReleaseYear = &year
	perfumes = append(perfumes, hmns5)

	// HMNS ORGSM
	hmns6 := perfume.New("hmns-orgsm", "ORGSM", "HMNS")
	hmns6.AromaProfile.SetAllDimensions(-0.4, -0.5, 0.2, 0.4, -0.1)
	hmns6.AromaProfile.SetFamilyWeight("oriental", 0.5)
	hmns6.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	hmns6.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	hmns6.ReleaseYear = &year
	perfumes = append(perfumes, hmns6)

	// HMNS Darker Shade of ORGSM
	hmns7 := perfume.New("hmns-darker-orgsm", "Darker Shade of ORGSM", "HMNS")
	hmns7.AromaProfile.SetAllDimensions(-0.5, -0.6, 0.3, 0.5, 0.0)
	hmns7.AromaProfile.SetFamilyWeight("oriental", 0.6)
	hmns7.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	hmns7.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2022
	hmns7.ReleaseYear = &year
	perfumes = append(perfumes, hmns7)

	// HMNS Addict
	hmns8 := perfume.New("hmns-addict", "Addict", "HMNS")
	hmns8.AromaProfile.SetAllDimensions(-0.3, -0.5, 0.2, 0.3, -0.1)
	hmns8.AromaProfile.SetFamilyWeight("oriental", 0.5)
	hmns8.AromaProfile.SetFamilyWeight("gourmand", 0.4)
	hmns8.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	hmns8.ReleaseYear = &year
	perfumes = append(perfumes, hmns8)

	// HMNS Essence of the Night (EoN)
	hmns9 := perfume.New("hmns-eon", "Essence of the Night", "HMNS")
	hmns9.AromaProfile.SetAllDimensions(-0.2, -0.4, 0.1, 0.2, -0.3)
	hmns9.AromaProfile.SetFamilyWeight("floral", 0.6)
	hmns9.AromaProfile.SetFamilyWeight("oriental", 0.3)
	hmns9.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2023
	hmns9.ReleaseYear = &year
	perfumes = append(perfumes, hmns9)

	// HMNS SORE Eterna
	hmns10 := perfume.New("hmns-sore-eterna", "SORE Eterna", "HMNS")
	hmns10.AromaProfile.SetAllDimensions(0.1, -0.3, 0.0, 0.1, -0.2)
	hmns10.AromaProfile.SetFamilyWeight("floral", 0.5)
	hmns10.AromaProfile.SetFamilyWeight("woody", 0.3)
	hmns10.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	hmns10.ReleaseYear = &year
	perfumes = append(perfumes, hmns10)

	// HMNS Unrosed
	hmns11 := perfume.New("hmns-unrosed", "Unrosed", "HMNS")
	hmns11.AromaProfile.SetAllDimensions(0.0, -0.4, -0.2, 0.0, -0.3)
	hmns11.AromaProfile.SetFamilyWeight("floral", 0.7)
	hmns11.AromaProfile.SetFamilyWeight("powdery", 0.2)
	hmns11.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	hmns11.ReleaseYear = &year
	perfumes = append(perfumes, hmns11)

	// HMNS Unpatched
	hmns12 := perfume.New("hmns-unpatched", "Unpatched", "HMNS")
	hmns12.AromaProfile.SetAllDimensions(-0.3, 0.1, 0.3, 0.3, 0.1)
	hmns12.AromaProfile.SetFamilyWeight("woody", 0.5)
	hmns12.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	hmns12.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	hmns12.ReleaseYear = &year
	perfumes = append(perfumes, hmns12)

	// HMNS The Prestige
	hmns13 := perfume.New("hmns-the-prestige", "The Prestige", "HMNS")
	hmns13.AromaProfile.SetAllDimensions(-0.4, 0.2, 0.5, 0.5, 0.2)
	hmns13.AromaProfile.SetFamilyWeight("woody", 0.5)
	hmns13.AromaProfile.SetFamilyWeight("oriental", 0.4)
	hmns13.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2023
	hmns13.ReleaseYear = &year
	perfumes = append(perfumes, hmns13)

	// HMNS Untitled Humans Aroma 01
	hmns14 := perfume.New("hmns-untitled-01", "Untitled Humans Aroma 01", "HMNS")
	hmns14.AromaProfile.SetAllDimensions(0.2, -0.2, 0.0, 0.1, -0.1)
	hmns14.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	hmns14.AromaProfile.SetFamilyWeight("woody", 0.3)
	hmns14.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	hmns14.ReleaseYear = &year
	perfumes = append(perfumes, hmns14)

	// HMNS Untitled Humans Aroma 02
	hmns15 := perfume.New("hmns-untitled-02", "Untitled Humans Aroma 02", "HMNS")
	hmns15.AromaProfile.SetAllDimensions(-0.1, -0.3, 0.1, 0.2, -0.2)
	hmns15.AromaProfile.SetFamilyWeight("floral", 0.4)
	hmns15.AromaProfile.SetFamilyWeight("oriental", 0.4)
	hmns15.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2024
	hmns15.ReleaseYear = &year
	perfumes = append(perfumes, hmns15)

	// ============================================
	// Mykonos (Indonesia) - Actual Products
	// ============================================

	// Mykonos Baby Love - Sweet, fruity
	myk1 := perfume.New("mykonos-baby-love", "Baby Love", "Mykonos")
	myk1.AromaProfile.SetAllDimensions(0.1, -0.6, -0.3, -0.2, -0.3)
	myk1.AromaProfile.SetFamilyWeight("fruity", 0.5)
	myk1.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	myk1.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2021
	myk1.ReleaseYear = &year
	perfumes = append(perfumes, myk1)

	// Mykonos Enchanted
	myk2 := perfume.New("mykonos-enchanted", "Enchanted", "Mykonos")
	myk2.AromaProfile.SetAllDimensions(-0.3, -0.4, 0.1, 0.3, -0.2)
	myk2.AromaProfile.SetFamilyWeight("oriental", 0.5)
	myk2.AromaProfile.SetFamilyWeight("floral", 0.3)
	myk2.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2021
	myk2.ReleaseYear = &year
	perfumes = append(perfumes, myk2)

	// Mykonos Pink Beach - Aquatic, fresh
	myk3 := perfume.New("mykonos-pink-beach", "Pink Beach", "Mykonos")
	myk3.AromaProfile.SetAllDimensions(0.5, 0.2, -0.5, -0.4, -0.1)
	myk3.AromaProfile.SetFamilyWeight("aquatic", 0.5)
	myk3.AromaProfile.SetFamilyWeight("floral", 0.3)
	myk3.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2022
	myk3.ReleaseYear = &year
	perfumes = append(perfumes, myk3)

	// Mykonos Matcha Latte - Gourmand
	myk4 := perfume.New("mykonos-matcha-latte", "Matcha Latte", "Mykonos")
	myk4.AromaProfile.SetAllDimensions(-0.2, -0.6, -0.2, 0.2, -0.3)
	myk4.AromaProfile.SetFamilyWeight("gourmand", 0.6)
	myk4.AromaProfile.SetFamilyWeight("green", 0.3)
	myk4.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	myk4.ReleaseYear = &year
	perfumes = append(perfumes, myk4)

	// Mykonos Moroccan Vanilla
	myk5 := perfume.New("mykonos-moroccan-vanilla", "Moroccan Vanilla", "Mykonos")
	myk5.AromaProfile.SetAllDimensions(-0.5, -0.7, 0.2, 0.4, -0.2)
	myk5.AromaProfile.SetFamilyWeight("oriental", 0.6)
	myk5.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	myk5.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	myk5.ReleaseYear = &year
	perfumes = append(perfumes, myk5)

	// Mykonos Dark Secret
	myk6 := perfume.New("mykonos-dark-secret", "Dark Secret", "Mykonos")
	myk6.AromaProfile.SetAllDimensions(-0.6, 0.2, 0.5, 0.6, 0.3)
	myk6.AromaProfile.SetFamilyWeight("woody", 0.5)
	myk6.AromaProfile.SetFamilyWeight("spicy", 0.4)
	myk6.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	myk6.ReleaseYear = &year
	perfumes = append(perfumes, myk6)

	// Mykonos Coconut Dreams
	myk7 := perfume.New("mykonos-coconut-dreams", "Coconut Dreams", "Mykonos")
	myk7.AromaProfile.SetAllDimensions(0.3, -0.5, -0.4, -0.2, -0.3)
	myk7.AromaProfile.SetFamilyWeight("gourmand", 0.5)
	myk7.AromaProfile.SetFamilyWeight("tropical", 0.4)
	myk7.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	myk7.ReleaseYear = &year
	perfumes = append(perfumes, myk7)

	// Mykonos Stilettos - Musky, fruity, bold
	myk8 := perfume.New("mykonos-stilettos", "Stilettos", "Mykonos")
	myk8.AromaProfile.SetAllDimensions(-0.2, -0.3, 0.2, 0.3, 0.0)
	myk8.AromaProfile.SetFamilyWeight("fruity", 0.5)
	myk8.AromaProfile.SetFamilyWeight("musky", 0.4)
	myk8.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	myk8.ReleaseYear = &year
	perfumes = append(perfumes, myk8)

	// Mykonos Aphrodite - Romantic, feminine
	myk9 := perfume.New("mykonos-aphrodite", "Aphrodite", "Mykonos")
	myk9.AromaProfile.SetAllDimensions(0.1, -0.4, -0.3, -0.1, -0.3)
	myk9.AromaProfile.SetFamilyWeight("floral", 0.6)
	myk9.AromaProfile.SetFamilyWeight("oriental", 0.3)
	myk9.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	myk9.ReleaseYear = &year
	perfumes = append(perfumes, myk9)

	// Mykonos Paradise - Tropical coconut, pineapple
	myk10 := perfume.New("mykonos-paradise", "Paradise", "Mykonos")
	myk10.AromaProfile.SetAllDimensions(0.4, -0.4, -0.4, -0.3, -0.2)
	myk10.AromaProfile.SetFamilyWeight("tropical", 0.6)
	myk10.AromaProfile.SetFamilyWeight("fruity", 0.3)
	myk10.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	myk10.ReleaseYear = &year
	perfumes = append(perfumes, myk10)

	// Mykonos When in Paris - French elegance
	myk11 := perfume.New("mykonos-when-in-paris", "When in Paris", "Mykonos")
	myk11.AromaProfile.SetAllDimensions(0.0, -0.3, 0.0, 0.1, -0.2)
	myk11.AromaProfile.SetFamilyWeight("floral", 0.5)
	myk11.AromaProfile.SetFamilyWeight("powdery", 0.3)
	myk11.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	myk11.ReleaseYear = &year
	perfumes = append(perfumes, myk11)

	// Mykonos Black Opera - Vanilla, coffee, patchouli
	myk12 := perfume.New("mykonos-black-opera", "Black Opera", "Mykonos")
	myk12.AromaProfile.SetAllDimensions(-0.5, -0.5, 0.3, 0.4, 0.0)
	myk12.AromaProfile.SetFamilyWeight("gourmand", 0.5)
	myk12.AromaProfile.SetFamilyWeight("oriental", 0.4)
	myk12.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	myk12.ReleaseYear = &year
	perfumes = append(perfumes, myk12)

	// Mykonos Vanilla Clouds - Dreamy vanilla
	myk13 := perfume.New("mykonos-vanilla-clouds", "Vanilla Clouds", "Mykonos")
	myk13.AromaProfile.SetAllDimensions(-0.3, -0.6, -0.2, 0.1, -0.3)
	myk13.AromaProfile.SetFamilyWeight("gourmand", 0.7)
	myk13.AromaProfile.SetFamilyWeight("powdery", 0.2)
	myk13.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	myk13.ReleaseYear = &year
	perfumes = append(perfumes, myk13)

	// Mykonos Verve - Blackcurrant, pear
	myk14 := perfume.New("mykonos-verve", "Verve", "Mykonos")
	myk14.AromaProfile.SetAllDimensions(0.2, -0.4, -0.2, 0.0, -0.2)
	myk14.AromaProfile.SetFamilyWeight("fruity", 0.6)
	myk14.AromaProfile.SetFamilyWeight("floral", 0.3)
	myk14.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	myk14.ReleaseYear = &year
	perfumes = append(perfumes, myk14)

	// Mykonos Sorrento - Italian inspiration
	myk15 := perfume.New("mykonos-sorrento", "Sorrento", "Mykonos")
	myk15.AromaProfile.SetAllDimensions(0.4, 0.0, -0.2, -0.1, 0.0)
	myk15.AromaProfile.SetFamilyWeight("citrus", 0.5)
	myk15.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	myk15.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2023
	myk15.ReleaseYear = &year
	perfumes = append(perfumes, myk15)

	// Mykonos Senja - Indonesian sunset
	myk16 := perfume.New("mykonos-senja", "Senja", "Mykonos")
	myk16.AromaProfile.SetAllDimensions(-0.1, -0.3, 0.1, 0.2, -0.1)
	myk16.AromaProfile.SetFamilyWeight("oriental", 0.5)
	myk16.AromaProfile.SetFamilyWeight("floral", 0.3)
	myk16.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2023
	myk16.ReleaseYear = &year
	perfumes = append(perfumes, myk16)

	// Mykonos Monaco Royale - Royal elegance
	myk17 := perfume.New("mykonos-monaco-royale", "Monaco Royale", "Mykonos")
	myk17.AromaProfile.SetAllDimensions(-0.2, 0.1, 0.3, 0.3, 0.1)
	myk17.AromaProfile.SetFamilyWeight("woody", 0.5)
	myk17.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	myk17.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	myk17.ReleaseYear = &year
	perfumes = append(perfumes, myk17)

	// Mykonos Penthouse - Sophisticated
	myk18 := perfume.New("mykonos-penthouse", "Penthouse", "Mykonos")
	myk18.AromaProfile.SetAllDimensions(-0.3, 0.2, 0.4, 0.4, 0.2)
	myk18.AromaProfile.SetFamilyWeight("woody", 0.5)
	myk18.AromaProfile.SetFamilyWeight("oriental", 0.4)
	myk18.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2024
	myk18.ReleaseYear = &year
	perfumes = append(perfumes, myk18)

	// Mykonos Utopia - Extrait de Parfum
	myk19 := perfume.New("mykonos-utopia", "Utopia", "Mykonos")
	myk19.AromaProfile.SetAllDimensions(-0.1, -0.4, 0.0, 0.2, -0.2)
	myk19.AromaProfile.SetFamilyWeight("floral", 0.5)
	myk19.AromaProfile.SetFamilyWeight("oriental", 0.4)
	myk19.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2024
	myk19.ReleaseYear = &year
	perfumes = append(perfumes, myk19)

	// Mykonos Conquer - Bold, confident
	myk20 := perfume.New("mykonos-conquer", "Conquer", "Mykonos")
	myk20.AromaProfile.SetAllDimensions(-0.3, 0.3, 0.5, 0.4, 0.2)
	myk20.AromaProfile.SetFamilyWeight("woody", 0.5)
	myk20.AromaProfile.SetFamilyWeight("spicy", 0.4)
	myk20.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2024
	myk20.ReleaseYear = &year
	perfumes = append(perfumes, myk20)

	// Mykonos Tea Poetry - Tea-inspired
	myk21 := perfume.New("mykonos-tea-poetry", "Tea Poetry", "Mykonos")
	myk21.AromaProfile.SetAllDimensions(0.2, -0.2, -0.2, 0.0, -0.2)
	myk21.AromaProfile.SetFamilyWeight("green", 0.5)
	myk21.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	myk21.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2023
	myk21.ReleaseYear = &year
	perfumes = append(perfumes, myk21)

	// Mykonos Royal Ispahan - Lychee, raspberry
	myk22 := perfume.New("mykonos-royal-ispahan", "Royal Ispahan", "Mykonos")
	myk22.AromaProfile.SetAllDimensions(0.3, -0.5, -0.3, -0.1, -0.3)
	myk22.AromaProfile.SetFamilyWeight("fruity", 0.6)
	myk22.AromaProfile.SetFamilyWeight("floral", 0.3)
	myk22.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2023
	myk22.ReleaseYear = &year
	perfumes = append(perfumes, myk22)

	// Mykonos Sparkling Rose - Rose, mandarin
	myk23 := perfume.New("mykonos-sparkling-rose", "Sparkling Rose", "Mykonos")
	myk23.AromaProfile.SetAllDimensions(0.2, -0.3, -0.2, -0.1, -0.3)
	myk23.AromaProfile.SetFamilyWeight("floral", 0.6)
	myk23.AromaProfile.SetFamilyWeight("fruity", 0.3)
	myk23.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	myk23.ReleaseYear = &year
	perfumes = append(perfumes, myk23)

	// Mykonos Musk Aura - Bergamot, yuzu, musk
	myk24 := perfume.New("mykonos-musk-aura", "Musk Aura", "Mykonos")
	myk24.AromaProfile.SetAllDimensions(0.3, -0.2, -0.1, 0.0, -0.1)
	myk24.AromaProfile.SetFamilyWeight("musky", 0.5)
	myk24.AromaProfile.SetFamilyWeight("citrus", 0.4)
	myk24.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	myk24.ReleaseYear = &year
	perfumes = append(perfumes, myk24)

	// Mykonos Satin Blanc - Jasmine tea, vanilla
	myk25 := perfume.New("mykonos-satin-blanc", "Satin Blanc", "Mykonos")
	myk25.AromaProfile.SetAllDimensions(0.0, -0.4, -0.2, 0.1, -0.2)
	myk25.AromaProfile.SetFamilyWeight("floral", 0.5)
	myk25.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	myk25.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	myk25.ReleaseYear = &year
	perfumes = append(perfumes, myk25)

	// Mykonos Dreamscape - Dreamy, ethereal
	myk26 := perfume.New("mykonos-dreamscape", "Dreamscape", "Mykonos")
	myk26.AromaProfile.SetAllDimensions(0.1, -0.3, -0.2, 0.0, -0.3)
	myk26.AromaProfile.SetFamilyWeight("floral", 0.5)
	myk26.AromaProfile.SetFamilyWeight("powdery", 0.3)
	myk26.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	myk26.ReleaseYear = &year
	perfumes = append(perfumes, myk26)

	// Mykonos Cafe Drops - Coffee gourmand
	myk27 := perfume.New("mykonos-cafe-drops", "Cafe Drops", "Mykonos")
	myk27.AromaProfile.SetAllDimensions(-0.4, -0.5, 0.1, 0.3, 0.0)
	myk27.AromaProfile.SetFamilyWeight("gourmand", 0.7)
	myk27.AromaProfile.SetFamilyWeight("oriental", 0.2)
	myk27.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2024
	myk27.ReleaseYear = &year
	perfumes = append(perfumes, myk27)

	// ============================================
	// Jayrosse (Indonesia - Bandung) - Actual Products
	// ============================================

	// Jayrosse Grey - Sweet, romantic, plum/grapefruit
	jay1 := perfume.New("jayrosse-grey", "Grey", "Jayrosse")
	jay1.AromaProfile.SetAllDimensions(-0.3, -0.4, 0.2, 0.2, 0.0)
	jay1.AromaProfile.SetFamilyWeight("woody", 0.4)
	jay1.AromaProfile.SetFamilyWeight("aromatic", 0.4)
	jay1.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2021
	jay1.ReleaseYear = &year
	perfumes = append(perfumes, jay1)

	// Jayrosse Noah - Fresh aromatic, energetic
	jay2 := perfume.New("jayrosse-noah", "Noah", "Jayrosse")
	jay2.AromaProfile.SetAllDimensions(0.4, 0.2, -0.3, -0.3, 0.0)
	jay2.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	jay2.AromaProfile.SetFamilyWeight("citrus", 0.3)
	jay2.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2021
	jay2.ReleaseYear = &year
	perfumes = append(perfumes, jay2)

	// Jayrosse Luke
	jay3 := perfume.New("jayrosse-luke", "Luke", "Jayrosse")
	jay3.AromaProfile.SetAllDimensions(-0.4, -0.5, 0.3, 0.3, -0.1)
	jay3.AromaProfile.SetFamilyWeight("oriental", 0.5)
	jay3.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	jay3.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	jay3.ReleaseYear = &year
	perfumes = append(perfumes, jay3)

	// Jayrosse Rouge - Manly, bergamot/pepper
	jay4 := perfume.New("jayrosse-rouge", "Rouge", "Jayrosse")
	jay4.AromaProfile.SetAllDimensions(-0.2, 0.3, 0.6, 0.4, 0.3)
	jay4.AromaProfile.SetFamilyWeight("spicy", 0.5)
	jay4.AromaProfile.SetFamilyWeight("woody", 0.3)
	jay4.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	jay4.ReleaseYear = &year
	perfumes = append(perfumes, jay4)

	// Jayrosse Bruce - Fresh sweet, mint/lavender/vanilla
	jay5 := perfume.New("jayrosse-bruce", "Bruce", "Jayrosse")
	jay5.AromaProfile.SetAllDimensions(0.3, -0.3, -0.2, -0.1, -0.1)
	jay5.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	jay5.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	jay5.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	jay5.ReleaseYear = &year
	perfumes = append(perfumes, jay5)

	// Jayrosse Gale - Fresh, energetic, sporty
	jay6 := perfume.New("jayrosse-gale", "Gale", "Jayrosse")
	jay6.AromaProfile.SetAllDimensions(0.5, 0.2, -0.2, -0.2, 0.0)
	jay6.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	jay6.AromaProfile.SetFamilyWeight("citrus", 0.4)
	jay6.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2022
	jay6.ReleaseYear = &year
	perfumes = append(perfumes, jay6)

	// Jayrosse Starboy - Modern, trendy
	jay7 := perfume.New("jayrosse-starboy", "Starboy", "Jayrosse")
	jay7.AromaProfile.SetAllDimensions(-0.1, -0.3, 0.2, 0.2, 0.0)
	jay7.AromaProfile.SetFamilyWeight("oriental", 0.5)
	jay7.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	jay7.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2023
	jay7.ReleaseYear = &year
	perfumes = append(perfumes, jay7)

	// Jayrosse Habibi - Arabic-inspired, warm
	jay8 := perfume.New("jayrosse-habibi", "Habibi", "Jayrosse")
	jay8.AromaProfile.SetAllDimensions(-0.5, -0.4, 0.4, 0.5, 0.1)
	jay8.AromaProfile.SetFamilyWeight("oriental", 0.6)
	jay8.AromaProfile.SetFamilyWeight("spicy", 0.3)
	jay8.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2023
	jay8.ReleaseYear = &year
	perfumes = append(perfumes, jay8)

	// Jayrosse Hedonist - Extrait de Parfum, luxurious
	jay9 := perfume.New("jayrosse-hedonist", "Hedonist", "Jayrosse")
	jay9.AromaProfile.SetAllDimensions(-0.4, -0.5, 0.3, 0.4, 0.0)
	jay9.AromaProfile.SetFamilyWeight("oriental", 0.5)
	jay9.AromaProfile.SetFamilyWeight("gourmand", 0.4)
	jay9.SPLProfile = perfume.NewSPLProfileClamped(5, 5, 5)
	year = 2024
	jay9.ReleaseYear = &year
	perfumes = append(perfumes, jay9)

	// Jayrosse Noir Ice - Cool, dark
	jay10 := perfume.New("jayrosse-noir-ice", "Noir Ice", "Jayrosse")
	jay10.AromaProfile.SetAllDimensions(0.2, 0.1, 0.3, 0.2, 0.1)
	jay10.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	jay10.AromaProfile.SetFamilyWeight("woody", 0.4)
	jay10.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2024
	jay10.ReleaseYear = &year
	perfumes = append(perfumes, jay10)

	// Jayrosse Contra - Extrait de Parfum, bold contrast
	jay11 := perfume.New("jayrosse-contra", "Contra", "Jayrosse")
	jay11.AromaProfile.SetAllDimensions(-0.3, 0.2, 0.5, 0.4, 0.2)
	jay11.AromaProfile.SetFamilyWeight("woody", 0.5)
	jay11.AromaProfile.SetFamilyWeight("spicy", 0.4)
	jay11.SPLProfile = perfume.NewSPLProfileClamped(5, 5, 5)
	year = 2024
	jay11.ReleaseYear = &year
	perfumes = append(perfumes, jay11)

	// ============================================
	// Saff & Co (Indonesia - Jakarta) - Actual Products
	// ============================================

	// Saff & Co - CHNO (fruity, citrus, coffee)
	saff1 := perfume.New("saffco-chno", "CHNO", "Saff & Co")
	saff1.AromaProfile.SetAllDimensions(-0.3, -0.3, 0.2, 0.3, 0.0)
	saff1.AromaProfile.SetFamilyWeight("fruity", 0.4)
	saff1.AromaProfile.SetFamilyWeight("gourmand", 0.4)
	saff1.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2021
	saff1.ReleaseYear = &year
	perfumes = append(perfumes, saff1)

	// Saff & Co - Loui (fresh, floral, tropical)
	saff2 := perfume.New("saffco-loui", "Loui", "Saff & Co")
	saff2.AromaProfile.SetAllDimensions(0.3, -0.2, -0.4, -0.3, -0.2)
	saff2.AromaProfile.SetFamilyWeight("floral", 0.5)
	saff2.AromaProfile.SetFamilyWeight("green", 0.3)
	saff2.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2021
	saff2.ReleaseYear = &year
	perfumes = append(perfumes, saff2)

	// Saff & Co - Solaris (sweet, warm, spicy)
	saff3 := perfume.New("saffco-solaris", "Solaris", "Saff & Co")
	saff3.AromaProfile.SetAllDimensions(-0.5, -0.4, 0.5, 0.5, 0.1)
	saff3.AromaProfile.SetFamilyWeight("oriental", 0.5)
	saff3.AromaProfile.SetFamilyWeight("spicy", 0.4)
	saff3.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2022
	saff3.ReleaseYear = &year
	perfumes = append(perfumes, saff3)

	// Saff & Co - Xocolatl (tropical, coconut, musk)
	saff4 := perfume.New("saffco-xocolatl", "Xocolatl", "Saff & Co")
	saff4.AromaProfile.SetAllDimensions(0.1, -0.6, -0.2, 0.1, -0.2)
	saff4.AromaProfile.SetFamilyWeight("gourmand", 0.6)
	saff4.AromaProfile.SetFamilyWeight("tropical", 0.3)
	saff4.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	saff4.ReleaseYear = &year
	perfumes = append(perfumes, saff4)

	// Saff & Co - Ostara (sweet, fruity, chypre)
	saff5 := perfume.New("saffco-ostara", "Ostara", "Saff & Co")
	saff5.AromaProfile.SetAllDimensions(0.0, -0.5, -0.2, 0.2, -0.1)
	saff5.AromaProfile.SetFamilyWeight("fruity", 0.5)
	saff5.AromaProfile.SetFamilyWeight("chypre", 0.3)
	saff5.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	saff5.ReleaseYear = &year
	perfumes = append(perfumes, saff5)

	// Saff & Co - Omnia (floral, powdery, vanilla)
	saff6 := perfume.New("saffco-omnia", "Omnia", "Saff & Co")
	saff6.AromaProfile.SetAllDimensions(0.0, -0.4, -0.3, 0.0, -0.3)
	saff6.AromaProfile.SetFamilyWeight("floral", 0.5)
	saff6.AromaProfile.SetFamilyWeight("powdery", 0.4)
	saff6.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	saff6.ReleaseYear = &year
	perfumes = append(perfumes, saff6)

	// Saff & Co - Saff (masculine, leather, musk)
	saff7 := perfume.New("saffco-saff", "Saff", "Saff & Co")
	saff7.AromaProfile.SetAllDimensions(-0.4, 0.3, 0.5, 0.5, 0.3)
	saff7.AromaProfile.SetFamilyWeight("leather", 0.5)
	saff7.AromaProfile.SetFamilyWeight("musky", 0.4)
	saff7.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	saff7.ReleaseYear = &year
	perfumes = append(perfumes, saff7)

	// Saff & Co - Irai Leima (exotic, unique)
	saff8 := perfume.New("saffco-irai-leima", "Irai Leima", "Saff & Co")
	saff8.AromaProfile.SetAllDimensions(-0.2, -0.3, 0.2, 0.3, -0.1)
	saff8.AromaProfile.SetFamilyWeight("oriental", 0.5)
	saff8.AromaProfile.SetFamilyWeight("floral", 0.3)
	saff8.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	saff8.ReleaseYear = &year
	perfumes = append(perfumes, saff8)

	// Saff & Co - Cascavel (woody, warm spicy)
	saff9 := perfume.New("saffco-cascavel", "Cascavel", "Saff & Co")
	saff9.AromaProfile.SetAllDimensions(-0.3, 0.2, 0.5, 0.4, 0.2)
	saff9.AromaProfile.SetFamilyWeight("woody", 0.5)
	saff9.AromaProfile.SetFamilyWeight("spicy", 0.4)
	saff9.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	saff9.ReleaseYear = &year
	perfumes = append(perfumes, saff9)

	// Saff & Co - Troupe (sweet, rose, fruity)
	saff10 := perfume.New("saffco-troupe", "Troupe", "Saff & Co")
	saff10.AromaProfile.SetAllDimensions(0.2, -0.4, -0.2, 0.0, -0.2)
	saff10.AromaProfile.SetFamilyWeight("floral", 0.5)
	saff10.AromaProfile.SetFamilyWeight("fruity", 0.4)
	saff10.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	saff10.ReleaseYear = &year
	perfumes = append(perfumes, saff10)

	// Saff & Co - Coco (citrus, woody, balsamic)
	saff11 := perfume.New("saffco-coco", "Coco", "Saff & Co")
	saff11.AromaProfile.SetAllDimensions(0.3, 0.0, 0.2, 0.1, 0.0)
	saff11.AromaProfile.SetFamilyWeight("citrus", 0.4)
	saff11.AromaProfile.SetFamilyWeight("woody", 0.4)
	saff11.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2023
	saff11.ReleaseYear = &year
	perfumes = append(perfumes, saff11)

	// Saff & Co - S.O.T.B (signature scent)
	saff12 := perfume.New("saffco-sotb", "S.O.T.B", "Saff & Co")
	saff12.AromaProfile.SetAllDimensions(0.1, -0.2, 0.1, 0.2, -0.1)
	saff12.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	saff12.AromaProfile.SetFamilyWeight("woody", 0.3)
	saff12.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2021
	saff12.ReleaseYear = &year
	perfumes = append(perfumes, saff12)

	// Saff & Co - Kirithra
	saff13 := perfume.New("saffco-kirithra", "Kirithra", "Saff & Co")
	saff13.AromaProfile.SetAllDimensions(-0.1, -0.3, 0.0, 0.2, -0.2)
	saff13.AromaProfile.SetFamilyWeight("oriental", 0.5)
	saff13.AromaProfile.SetFamilyWeight("floral", 0.3)
	saff13.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2024
	saff13.ReleaseYear = &year
	perfumes = append(perfumes, saff13)

	// Saff & Co - Iliad
	saff14 := perfume.New("saffco-iliad", "Iliad", "Saff & Co")
	saff14.AromaProfile.SetAllDimensions(-0.2, 0.1, 0.3, 0.3, 0.1)
	saff14.AromaProfile.SetFamilyWeight("woody", 0.5)
	saff14.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	saff14.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2024
	saff14.ReleaseYear = &year
	perfumes = append(perfumes, saff14)

	// Saff & Co - Las Pozas
	saff15 := perfume.New("saffco-las-pozas", "Las Pozas", "Saff & Co")
	saff15.AromaProfile.SetAllDimensions(0.2, -0.2, -0.1, 0.0, -0.2)
	saff15.AromaProfile.SetFamilyWeight("green", 0.5)
	saff15.AromaProfile.SetFamilyWeight("floral", 0.3)
	saff15.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	saff15.ReleaseYear = &year
	perfumes = append(perfumes, saff15)

	// ============================================
	// Velixir (Indonesia) - Actual Products
	// ============================================

	// Velixir Apollo
	vlx1 := perfume.New("velixir-apollo", "Apollo", "Velixir")
	vlx1.AromaProfile.SetAllDimensions(0.4, 0.2, 0.2, 0.2, 0.1)
	vlx1.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	vlx1.AromaProfile.SetFamilyWeight("woody", 0.3)
	vlx1.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	vlx1.ReleaseYear = &year
	perfumes = append(perfumes, vlx1)

	// Velixir Athena
	vlx2 := perfume.New("velixir-athena", "Athena", "Velixir")
	vlx2.AromaProfile.SetAllDimensions(0.2, -0.3, -0.3, -0.2, -0.2)
	vlx2.AromaProfile.SetFamilyWeight("floral", 0.5)
	vlx2.AromaProfile.SetFamilyWeight("fruity", 0.3)
	vlx2.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2022
	vlx2.ReleaseYear = &year
	perfumes = append(perfumes, vlx2)

	// Velixir Icarus
	vlx3 := perfume.New("velixir-icarus", "Icarus", "Velixir")
	vlx3.AromaProfile.SetAllDimensions(-0.3, -0.4, 0.3, 0.4, 0.1)
	vlx3.AromaProfile.SetFamilyWeight("oriental", 0.5)
	vlx3.AromaProfile.SetFamilyWeight("woody", 0.3)
	vlx3.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	vlx3.ReleaseYear = &year
	perfumes = append(perfumes, vlx3)

	// Velixir Helios
	vlx4 := perfume.New("velixir-helios", "Helios", "Velixir")
	vlx4.AromaProfile.SetAllDimensions(0.5, 0.1, -0.3, -0.2, 0.0)
	vlx4.AromaProfile.SetFamilyWeight("citrus", 0.5)
	vlx4.AromaProfile.SetFamilyWeight("aromatic", 0.3)
	vlx4.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2023
	vlx4.ReleaseYear = &year
	perfumes = append(perfumes, vlx4)

	// Velixir Narcisus - Unisex EDP
	vlx5 := perfume.New("velixir-narcisus", "Narcisus", "Velixir")
	vlx5.AromaProfile.SetAllDimensions(0.1, -0.3, 0.0, 0.1, -0.2)
	vlx5.AromaProfile.SetFamilyWeight("floral", 0.5)
	vlx5.AromaProfile.SetFamilyWeight("green", 0.3)
	vlx5.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	vlx5.ReleaseYear = &year
	perfumes = append(perfumes, vlx5)

	// Velixir Orion - Vanilla, warm, gourmand
	vlx6 := perfume.New("velixir-orion", "Orion", "Velixir")
	vlx6.AromaProfile.SetAllDimensions(-0.4, -0.5, 0.2, 0.3, -0.1)
	vlx6.AromaProfile.SetFamilyWeight("gourmand", 0.6)
	vlx6.AromaProfile.SetFamilyWeight("oriental", 0.3)
	vlx6.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	vlx6.ReleaseYear = &year
	perfumes = append(perfumes, vlx6)

	// Velixir Ares - Bold, masculine
	vlx7 := perfume.New("velixir-ares", "Ares", "Velixir")
	vlx7.AromaProfile.SetAllDimensions(-0.3, 0.3, 0.5, 0.4, 0.2)
	vlx7.AromaProfile.SetFamilyWeight("woody", 0.5)
	vlx7.AromaProfile.SetFamilyWeight("spicy", 0.4)
	vlx7.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	vlx7.ReleaseYear = &year
	perfumes = append(perfumes, vlx7)

	// Velixir Hera - Feminine elegance
	vlx8 := perfume.New("velixir-hera", "Hera", "Velixir")
	vlx8.AromaProfile.SetAllDimensions(0.0, -0.4, -0.3, -0.1, -0.3)
	vlx8.AromaProfile.SetFamilyWeight("floral", 0.6)
	vlx8.AromaProfile.SetFamilyWeight("powdery", 0.3)
	vlx8.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	vlx8.ReleaseYear = &year
	perfumes = append(perfumes, vlx8)

	// Velixir Paladin - Knight-inspired
	vlx9 := perfume.New("velixir-paladin", "Paladin", "Velixir")
	vlx9.AromaProfile.SetAllDimensions(-0.2, 0.2, 0.4, 0.3, 0.1)
	vlx9.AromaProfile.SetFamilyWeight("woody", 0.5)
	vlx9.AromaProfile.SetFamilyWeight("aromatic", 0.4)
	vlx9.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2024
	vlx9.ReleaseYear = &year
	perfumes = append(perfumes, vlx9)

	// Velixir Galatea - Sweet, biscuit, praline
	vlx10 := perfume.New("velixir-galatea", "Galatea", "Velixir")
	vlx10.AromaProfile.SetAllDimensions(-0.3, -0.6, -0.1, 0.2, -0.2)
	vlx10.AromaProfile.SetFamilyWeight("gourmand", 0.7)
	vlx10.AromaProfile.SetFamilyWeight("oriental", 0.2)
	vlx10.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2024
	vlx10.ReleaseYear = &year
	perfumes = append(perfumes, vlx10)

	// Velixir Adonis - Lavender, vanilla
	vlx11 := perfume.New("velixir-adonis", "Adonis", "Velixir")
	vlx11.AromaProfile.SetAllDimensions(0.2, -0.3, 0.0, 0.1, -0.1)
	vlx11.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	vlx11.AromaProfile.SetFamilyWeight("gourmand", 0.3)
	vlx11.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	vlx11.ReleaseYear = &year
	perfumes = append(perfumes, vlx11)

	// Velixir Demeter - Fresh, minty, basil
	vlx12 := perfume.New("velixir-demeter", "Demeter", "Velixir")
	vlx12.AromaProfile.SetAllDimensions(0.4, 0.1, -0.2, -0.1, 0.0)
	vlx12.AromaProfile.SetFamilyWeight("aromatic", 0.6)
	vlx12.AromaProfile.SetFamilyWeight("green", 0.3)
	vlx12.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2024
	vlx12.ReleaseYear = &year
	perfumes = append(perfumes, vlx12)

	// ============================================
	// Project 1945 (Indonesia) - NEW BRAND
	// ============================================

	// Project 1945 - The Great Batavia
	p1945_1 := perfume.New("project1945-great-batavia", "The Great Batavia", "Project 1945")
	p1945_1.AromaProfile.SetAllDimensions(-0.3, 0.2, 0.4, 0.4, 0.2)
	p1945_1.AromaProfile.SetFamilyWeight("woody", 0.5)
	p1945_1.AromaProfile.SetFamilyWeight("spicy", 0.4)
	p1945_1.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2021
	p1945_1.ReleaseYear = &year
	perfumes = append(perfumes, p1945_1)

	// Project 1945 - Sunset in Sumba
	p1945_2 := perfume.New("project1945-sunset-sumba", "Sunset in Sumba", "Project 1945")
	p1945_2.AromaProfile.SetAllDimensions(0.2, -0.3, 0.1, 0.2, -0.1)
	p1945_2.AromaProfile.SetFamilyWeight("oriental", 0.5)
	p1945_2.AromaProfile.SetFamilyWeight("woody", 0.3)
	p1945_2.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2021
	p1945_2.ReleaseYear = &year
	perfumes = append(perfumes, p1945_2)

	// Project 1945 - Bamboe Roencing
	p1945_3 := perfume.New("project1945-bamboe-roencing", "Bamboe Roencing", "Project 1945")
	p1945_3.AromaProfile.SetAllDimensions(0.3, 0.0, 0.2, 0.2, 0.0)
	p1945_3.AromaProfile.SetFamilyWeight("green", 0.5)
	p1945_3.AromaProfile.SetFamilyWeight("spicy", 0.3)
	p1945_3.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2021
	p1945_3.ReleaseYear = &year
	perfumes = append(perfumes, p1945_3)

	// Project 1945 - Fields of Ubud
	p1945_4 := perfume.New("project1945-fields-ubud", "Fields of Ubud", "Project 1945")
	p1945_4.AromaProfile.SetAllDimensions(0.4, -0.2, -0.2, -0.1, -0.1)
	p1945_4.AromaProfile.SetFamilyWeight("green", 0.6)
	p1945_4.AromaProfile.SetFamilyWeight("floral", 0.3)
	p1945_4.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2022
	p1945_4.ReleaseYear = &year
	perfumes = append(perfumes, p1945_4)

	// Project 1945 - Princess of Java
	p1945_5 := perfume.New("project1945-princess-java", "Princess of Java", "Project 1945")
	p1945_5.AromaProfile.SetAllDimensions(0.0, -0.4, -0.2, 0.0, -0.3)
	p1945_5.AromaProfile.SetFamilyWeight("floral", 0.6)
	p1945_5.AromaProfile.SetFamilyWeight("oriental", 0.3)
	p1945_5.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	p1945_5.ReleaseYear = &year
	perfumes = append(perfumes, p1945_5)

	// Project 1945 - Waters of Maluku
	p1945_6 := perfume.New("project1945-waters-maluku", "Waters of Maluku", "Project 1945")
	p1945_6.AromaProfile.SetAllDimensions(0.5, 0.1, -0.3, -0.2, 0.0)
	p1945_6.AromaProfile.SetFamilyWeight("aquatic", 0.5)
	p1945_6.AromaProfile.SetFamilyWeight("spicy", 0.3)
	p1945_6.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2022
	p1945_6.ReleaseYear = &year
	perfumes = append(perfumes, p1945_6)

	// Project 1945 - Apresiasi
	p1945_7 := perfume.New("project1945-apresiasi", "Apresiasi", "Project 1945")
	p1945_7.AromaProfile.SetAllDimensions(-0.2, -0.3, 0.2, 0.3, 0.0)
	p1945_7.AromaProfile.SetFamilyWeight("oriental", 0.5)
	p1945_7.AromaProfile.SetFamilyWeight("floral", 0.3)
	p1945_7.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	p1945_7.ReleaseYear = &year
	perfumes = append(perfumes, p1945_7)

	// Project 1945 - Symphony of Borobudur
	p1945_8 := perfume.New("project1945-symphony-borobudur", "Symphony of Borobudur", "Project 1945")
	p1945_8.AromaProfile.SetAllDimensions(-0.4, -0.2, 0.4, 0.5, 0.1)
	p1945_8.AromaProfile.SetFamilyWeight("oriental", 0.6)
	p1945_8.AromaProfile.SetFamilyWeight("woody", 0.3)
	p1945_8.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2024
	p1945_8.ReleaseYear = &year
	perfumes = append(perfumes, p1945_8)

	// Project 1945 - Heiress of Minahasa
	p1945_9 := perfume.New("project1945-heiress-minahasa", "Heiress of Minahasa", "Project 1945")
	p1945_9.AromaProfile.SetAllDimensions(0.1, -0.3, -0.1, 0.1, -0.2)
	p1945_9.AromaProfile.SetFamilyWeight("floral", 0.5)
	p1945_9.AromaProfile.SetFamilyWeight("spicy", 0.3)
	p1945_9.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2024
	p1945_9.ReleaseYear = &year
	perfumes = append(perfumes, p1945_9)

	// Project 1945 - Samosir
	p1945_10 := perfume.New("project1945-samosir", "Samosir", "Project 1945")
	p1945_10.AromaProfile.SetAllDimensions(0.3, 0.0, 0.1, 0.1, 0.0)
	p1945_10.AromaProfile.SetFamilyWeight("aquatic", 0.4)
	p1945_10.AromaProfile.SetFamilyWeight("woody", 0.4)
	p1945_10.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2024
	p1945_10.ReleaseYear = &year
	perfumes = append(perfumes, p1945_10)

	// ============================================
	// Brodo (Indonesia) - NEW BRAND
	// ============================================

	// Brodo - Selatan (Southern Indonesia)
	brodo1 := perfume.New("brodo-selatan", "Selatan", "Brodo")
	brodo1.AromaProfile.SetAllDimensions(-0.3, 0.2, 0.4, 0.4, 0.2)
	brodo1.AromaProfile.SetFamilyWeight("woody", 0.5)
	brodo1.AromaProfile.SetFamilyWeight("oriental", 0.4)
	brodo1.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2023
	brodo1.ReleaseYear = &year
	perfumes = append(perfumes, brodo1)

	// Brodo - Utara (Northern Indonesia)
	brodo2 := perfume.New("brodo-utara", "Utara", "Brodo")
	brodo2.AromaProfile.SetAllDimensions(0.4, 0.1, -0.2, -0.1, 0.0)
	brodo2.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	brodo2.AromaProfile.SetFamilyWeight("citrus", 0.4)
	brodo2.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2023
	brodo2.ReleaseYear = &year
	perfumes = append(perfumes, brodo2)

	// Brodo - Barat (Western Indonesia)
	brodo3 := perfume.New("brodo-barat", "Barat", "Brodo")
	brodo3.AromaProfile.SetAllDimensions(-0.2, -0.3, 0.3, 0.3, 0.0)
	brodo3.AromaProfile.SetFamilyWeight("oriental", 0.5)
	brodo3.AromaProfile.SetFamilyWeight("spicy", 0.4)
	brodo3.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2023
	brodo3.ReleaseYear = &year
	perfumes = append(perfumes, brodo3)

	// Brodo - Timur (Eastern Indonesia)
	brodo4 := perfume.New("brodo-timur", "Timur", "Brodo")
	brodo4.AromaProfile.SetAllDimensions(0.3, -0.1, 0.1, 0.1, 0.0)
	brodo4.AromaProfile.SetFamilyWeight("spicy", 0.5)
	brodo4.AromaProfile.SetFamilyWeight("woody", 0.4)
	brodo4.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2023
	brodo4.ReleaseYear = &year
	perfumes = append(perfumes, brodo4)

	// Brodo - Flores
	brodo5 := perfume.New("brodo-flores", "Flores", "Brodo")
	brodo5.AromaProfile.SetAllDimensions(0.2, -0.2, 0.0, 0.1, -0.1)
	brodo5.AromaProfile.SetFamilyWeight("floral", 0.5)
	brodo5.AromaProfile.SetFamilyWeight("woody", 0.3)
	brodo5.SPLProfile = perfume.NewSPLProfileClamped(4, 3, 4)
	year = 2023
	brodo5.ReleaseYear = &year
	perfumes = append(perfumes, brodo5)

	// Brodo - Banda
	brodo6 := perfume.New("brodo-banda", "Banda", "Brodo")
	brodo6.AromaProfile.SetAllDimensions(-0.1, 0.1, 0.3, 0.3, 0.1)
	brodo6.AromaProfile.SetFamilyWeight("spicy", 0.6)
	brodo6.AromaProfile.SetFamilyWeight("woody", 0.3)
	brodo6.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2024
	brodo6.ReleaseYear = &year
	perfumes = append(perfumes, brodo6)

	// Brodo - Karimata
	brodo7 := perfume.New("brodo-karimata", "Karimata", "Brodo")
	brodo7.AromaProfile.SetAllDimensions(0.5, 0.2, -0.3, -0.2, 0.0)
	brodo7.AromaProfile.SetFamilyWeight("aquatic", 0.5)
	brodo7.AromaProfile.SetFamilyWeight("citrus", 0.3)
	brodo7.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2024
	brodo7.ReleaseYear = &year
	perfumes = append(perfumes, brodo7)

	// Brodo - Biak
	brodo8 := perfume.New("brodo-biak", "Biak", "Brodo")
	brodo8.AromaProfile.SetAllDimensions(0.4, -0.1, -0.2, -0.1, 0.0)
	brodo8.AromaProfile.SetFamilyWeight("green", 0.5)
	brodo8.AromaProfile.SetFamilyWeight("aquatic", 0.4)
	brodo8.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 3)
	year = 2024
	brodo8.ReleaseYear = &year
	perfumes = append(perfumes, brodo8)

	// ============================================
	// Fogg (Indonesia) - NEW BRAND
	// ============================================

	// Fogg - Dynamic
	fogg1 := perfume.New("fogg-dynamic", "Dynamic", "Fogg")
	fogg1.AromaProfile.SetAllDimensions(0.5, 0.2, -0.2, -0.2, 0.0)
	fogg1.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	fogg1.AromaProfile.SetFamilyWeight("citrus", 0.4)
	fogg1.SPLProfile = perfume.NewSPLProfileClamped(2, 2, 3)
	year = 2020
	fogg1.ReleaseYear = &year
	perfumes = append(perfumes, fogg1)

	// Fogg - Napoleon
	fogg2 := perfume.New("fogg-napoleon", "Napoleon", "Fogg")
	fogg2.AromaProfile.SetAllDimensions(-0.2, 0.2, 0.3, 0.3, 0.1)
	fogg2.AromaProfile.SetFamilyWeight("woody", 0.5)
	fogg2.AromaProfile.SetFamilyWeight("aromatic", 0.4)
	fogg2.SPLProfile = perfume.NewSPLProfileClamped(2, 2, 3)
	year = 2020
	fogg2.ReleaseYear = &year
	perfumes = append(perfumes, fogg2)

	// Fogg - Marco
	fogg3 := perfume.New("fogg-marco", "Marco", "Fogg")
	fogg3.AromaProfile.SetAllDimensions(0.3, 0.1, 0.1, 0.1, 0.0)
	fogg3.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	fogg3.AromaProfile.SetFamilyWeight("woody", 0.3)
	fogg3.SPLProfile = perfume.NewSPLProfileClamped(2, 2, 3)
	year = 2021
	fogg3.ReleaseYear = &year
	perfumes = append(perfumes, fogg3)

	// Fogg - Agar
	fogg4 := perfume.New("fogg-agar", "Agar", "Fogg")
	fogg4.AromaProfile.SetAllDimensions(-0.5, 0.3, 0.5, 0.5, 0.3)
	fogg4.AromaProfile.SetFamilyWeight("woody", 0.6)
	fogg4.AromaProfile.SetFamilyWeight("oriental", 0.3)
	fogg4.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2021
	fogg4.ReleaseYear = &year
	perfumes = append(perfumes, fogg4)

	// Fogg - Intense Oud
	fogg5 := perfume.New("fogg-intense-oud", "Intense Oud", "Fogg")
	fogg5.AromaProfile.SetAllDimensions(-0.6, 0.4, 0.6, 0.6, 0.4)
	fogg5.AromaProfile.SetFamilyWeight("woody", 0.6)
	fogg5.AromaProfile.SetFamilyWeight("oriental", 0.4)
	fogg5.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	fogg5.ReleaseYear = &year
	perfumes = append(perfumes, fogg5)

	// Fogg - Intense Aromatic
	fogg6 := perfume.New("fogg-intense-aromatic", "Intense Aromatic", "Fogg")
	fogg6.AromaProfile.SetAllDimensions(0.4, 0.2, 0.1, 0.1, 0.0)
	fogg6.AromaProfile.SetFamilyWeight("aromatic", 0.6)
	fogg6.AromaProfile.SetFamilyWeight("woody", 0.3)
	fogg6.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2022
	fogg6.ReleaseYear = &year
	perfumes = append(perfumes, fogg6)

	// Fogg - Intense Oriental
	fogg7 := perfume.New("fogg-intense-oriental", "Intense Oriental", "Fogg")
	fogg7.AromaProfile.SetAllDimensions(-0.4, -0.4, 0.4, 0.5, 0.1)
	fogg7.AromaProfile.SetFamilyWeight("oriental", 0.6)
	fogg7.AromaProfile.SetFamilyWeight("spicy", 0.3)
	fogg7.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2022
	fogg7.ReleaseYear = &year
	perfumes = append(perfumes, fogg7)

	// Fogg - Impressio
	fogg8 := perfume.New("fogg-impressio", "Impressio", "Fogg")
	fogg8.AromaProfile.SetAllDimensions(0.2, -0.2, 0.1, 0.2, 0.0)
	fogg8.AromaProfile.SetFamilyWeight("aromatic", 0.5)
	fogg8.AromaProfile.SetFamilyWeight("oriental", 0.3)
	fogg8.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	fogg8.ReleaseYear = &year
	perfumes = append(perfumes, fogg8)

	// Fogg - Xtremo
	fogg9 := perfume.New("fogg-xtremo", "Xtremo", "Fogg")
	fogg9.AromaProfile.SetAllDimensions(-0.2, 0.3, 0.4, 0.3, 0.2)
	fogg9.AromaProfile.SetFamilyWeight("woody", 0.5)
	fogg9.AromaProfile.SetFamilyWeight("spicy", 0.4)
	fogg9.SPLProfile = perfume.NewSPLProfileClamped(3, 3, 4)
	year = 2023
	fogg9.ReleaseYear = &year
	perfumes = append(perfumes, fogg9)

	// Fogg - Paradise (Women)
	fogg10 := perfume.New("fogg-paradise", "Paradise", "Fogg")
	fogg10.AromaProfile.SetAllDimensions(0.3, -0.4, -0.3, -0.2, -0.2)
	fogg10.AromaProfile.SetFamilyWeight("fruity", 0.5)
	fogg10.AromaProfile.SetFamilyWeight("floral", 0.4)
	fogg10.SPLProfile = perfume.NewSPLProfileClamped(2, 2, 3)
	year = 2023
	fogg10.ReleaseYear = &year
	perfumes = append(perfumes, fogg10)

	// ============================================
	// Zataru Signature (Indonesia) - NEW BRAND
	// ============================================

	// Zataru Signature - Topaz
	zt1 := perfume.New("zataru-topaz", "Topaz", "Zataru Signature")
	zt1.AromaProfile.SetAllDimensions(0.3, -0.3, -0.2, -0.1, -0.2)
	zt1.AromaProfile.SetFamilyWeight("floral", 0.5)
	zt1.AromaProfile.SetFamilyWeight("fruity", 0.4)
	zt1.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 5)
	year = 2024
	zt1.ReleaseYear = &year
	perfumes = append(perfumes, zt1)

	// Zataru Signature - Amethyst
	zt2 := perfume.New("zataru-amethyst", "Amethyst", "Zataru Signature")
	zt2.AromaProfile.SetAllDimensions(-0.2, -0.3, 0.1, 0.2, -0.1)
	zt2.AromaProfile.SetFamilyWeight("oriental", 0.5)
	zt2.AromaProfile.SetFamilyWeight("floral", 0.4)
	zt2.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2024
	zt2.ReleaseYear = &year
	perfumes = append(perfumes, zt2)

	// Zataru Signature - Aquamarine
	zt3 := perfume.New("zataru-aquamarine", "Aquamarine", "Zataru Signature")
	zt3.AromaProfile.SetAllDimensions(0.5, 0.1, -0.4, -0.3, 0.0)
	zt3.AromaProfile.SetFamilyWeight("aquatic", 0.6)
	zt3.AromaProfile.SetFamilyWeight("citrus", 0.3)
	zt3.SPLProfile = perfume.NewSPLProfileClamped(4, 4, 4)
	year = 2024
	zt3.ReleaseYear = &year
	perfumes = append(perfumes, zt3)

	// Zataru Signature - Black Onyx
	zt4 := perfume.New("zataru-black-onyx", "Black Onyx", "Zataru Signature")
	zt4.AromaProfile.SetAllDimensions(-0.3, 0.3, 0.5, 0.4, 0.2)
	zt4.AromaProfile.SetFamilyWeight("woody", 0.5)
	zt4.AromaProfile.SetFamilyWeight("aromatic", 0.4)
	zt4.SPLProfile = perfume.NewSPLProfileClamped(5, 4, 5)
	year = 2024
	zt4.ReleaseYear = &year
	perfumes = append(perfumes, zt4)

	// Validate all dimension scores are set
	for _, p := range perfumes {
		for _, dim := range domain.AllDimensions {
			if _, exists := p.AromaProfile.DimensionScores[dim]; !exists {
				p.AromaProfile.DimensionScores[dim] = 0.0
			}
		}
	}

	return perfumes
}

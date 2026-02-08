package perfume

import (
	"testing"

	"github.com/scentra/scentra-server/internal/domain"
)

func TestNewSPLProfile_Valid(t *testing.T) {
	profile, err := NewSPLProfile(3, 4, 5)
	if err != nil {
		t.Errorf("NewSPLProfile(3,4,5) error = %v; want nil", err)
	}
	if profile.Sillage != 3 || profile.Projection != 4 || profile.Longevity != 5 {
		t.Errorf("Profile values incorrect")
	}
}

func TestNewSPLProfile_Invalid(t *testing.T) {
	testCases := []struct {
		name       string
		sillage    int
		projection int
		longevity  int
	}{
		{"sillage too low", 0, 3, 3},
		{"sillage too high", 6, 3, 3},
		{"projection too low", 3, 0, 3},
		{"longevity too high", 3, 3, 6},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewSPLProfile(tc.sillage, tc.projection, tc.longevity)
			if err != domain.ErrInvalidSPLValue {
				t.Errorf("Expected ErrInvalidSPLValue, got %v", err)
			}
		})
	}
}

func TestSPLProfile_Labels(t *testing.T) {
	profile := SPLProfile{Sillage: 3, Projection: 3, Longevity: 3}
	if profile.SillageLabel() != "moderate" {
		t.Errorf("SillageLabel() = %s; want moderate", profile.SillageLabel())
	}
}

func TestSPLProfile_ContextWarnings(t *testing.T) {
	highProjection := SPLProfile{Sillage: 3, Projection: 4, Longevity: 3}
	warnings := highProjection.ContextWarnings()
	if len(warnings) == 0 {
		t.Error("Expected warnings for high projection")
	}
}

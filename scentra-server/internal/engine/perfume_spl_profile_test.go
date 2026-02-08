package engine

import (
	"testing"
)

func TestNewPerfumeSPLProfile_Valid(t *testing.T) {
	profile, err := NewPerfumeSPLProfile(3, 4, 5)
	if err != nil {
		t.Errorf("NewPerfumeSPLProfile(3,4,5) error = %v; want nil", err)
	}
	if profile.Sillage != 3 || profile.Projection != 4 || profile.Longevity != 5 {
		t.Errorf("Profile values incorrect: got (%d,%d,%d); want (3,4,5)",
			profile.Sillage, profile.Projection, profile.Longevity)
	}
}

func TestNewPerfumeSPLProfile_Invalid(t *testing.T) {
	testCases := []struct {
		name       string
		sillage    int
		projection int
		longevity  int
	}{
		{"sillage too low", 0, 3, 3},
		{"sillage too high", 6, 3, 3},
		{"projection too low", 3, 0, 3},
		{"projection too high", 3, 6, 3},
		{"longevity too low", 3, 3, 0},
		{"longevity too high", 3, 3, 6},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPerfumeSPLProfile(tc.sillage, tc.projection, tc.longevity)
			if err != ErrInvalidSPLValue {
				t.Errorf("Expected ErrInvalidSPLValue, got %v", err)
			}
		})
	}
}

func TestPerfumeSPLProfile_IsValid(t *testing.T) {
	validProfile := PerfumeSPLProfile{Sillage: 3, Projection: 3, Longevity: 3}
	if !validProfile.IsValid() {
		t.Error("Valid profile should return true")
	}

	invalidProfile := PerfumeSPLProfile{Sillage: 0, Projection: 3, Longevity: 3}
	if invalidProfile.IsValid() {
		t.Error("Invalid profile should return false")
	}
}

func TestPerfumeSPLProfile_Labels(t *testing.T) {
	profile := PerfumeSPLProfile{Sillage: 3, Projection: 3, Longevity: 3}

	if profile.SillageLabel() != "moderate" {
		t.Errorf("SillageLabel() = %s; want moderate", profile.SillageLabel())
	}
	if profile.ProjectionLabel() != "moderate" {
		t.Errorf("ProjectionLabel() = %s; want moderate", profile.ProjectionLabel())
	}
	if profile.LongevityLabel() != "4-6 hours" {
		t.Errorf("LongevityLabel() = %s; want 4-6 hours", profile.LongevityLabel())
	}
}

func TestPerfumeSPLProfile_Average(t *testing.T) {
	profile := PerfumeSPLProfile{Sillage: 3, Projection: 3, Longevity: 3}
	if profile.Average() != 3.0 {
		t.Errorf("Average() = %f; want 3.0", profile.Average())
	}

	profile2 := PerfumeSPLProfile{Sillage: 2, Projection: 3, Longevity: 4}
	if profile2.Average() != 3.0 {
		t.Errorf("Average() = %f; want 3.0", profile2.Average())
	}
}

func TestPerfumeSPLProfile_ContextWarnings(t *testing.T) {
	// High projection should warn about office use
	highProjection := PerfumeSPLProfile{Sillage: 3, Projection: 4, Longevity: 3}
	warnings := highProjection.ContextWarnings()
	if len(warnings) == 0 {
		t.Error("Expected warnings for high projection")
	}

	// Low longevity should warn about reapplication
	lowLongevity := PerfumeSPLProfile{Sillage: 3, Projection: 3, Longevity: 2}
	warnings = lowLongevity.ContextWarnings()
	if len(warnings) == 0 {
		t.Error("Expected warnings for low longevity")
	}

	// Moderate values should have no warnings
	moderate := PerfumeSPLProfile{Sillage: 3, Projection: 3, Longevity: 3}
	warnings = moderate.ContextWarnings()
	if len(warnings) != 0 {
		t.Errorf("Expected no warnings for moderate values, got %v", warnings)
	}
}

func TestNewPerfumeSPLProfileClamped(t *testing.T) {
	// Should clamp values to valid range
	profile := NewPerfumeSPLProfileClamped(0, 7, 3)

	if profile.Sillage != 1 {
		t.Errorf("Sillage should be clamped to 1, got %d", profile.Sillage)
	}
	if profile.Projection != 5 {
		t.Errorf("Projection should be clamped to 5, got %d", profile.Projection)
	}
	if profile.Longevity != 3 {
		t.Errorf("Longevity should remain 3, got %d", profile.Longevity)
	}
}

package engine

import (
	"testing"
)

func TestClamp(t *testing.T) {
	testCases := []struct {
		input    float64
		expected float64
	}{
		{0.5, 0.5},
		{-0.5, -0.5},
		{1.5, 1.0},
		{-1.5, -1.0},
		{1.0, 1.0},
		{-1.0, -1.0},
	}

	for _, tc := range testCases {
		result := Clamp(tc.input)
		if result != tc.expected {
			t.Errorf("Clamp(%f) = %f; want %f", tc.input, result, tc.expected)
		}
	}
}

func TestClampSPL(t *testing.T) {
	testCases := []struct {
		input    int
		expected int
	}{
		{3, 3},
		{0, 1},
		{6, 5},
		{1, 1},
		{5, 5},
	}

	for _, tc := range testCases {
		result := ClampSPL(tc.input)
		if result != tc.expected {
			t.Errorf("ClampSPL(%d) = %d; want %d", tc.input, result, tc.expected)
		}
	}
}

func TestIsValidDimension(t *testing.T) {
	if !IsValidDimension(DimWarmCool) {
		t.Error("DimWarmCool should be valid")
	}
	if !IsValidDimension(DimSweetDry) {
		t.Error("DimSweetDry should be valid")
	}
	if IsValidDimension("invalid_dim") {
		t.Error("invalid_dim should not be valid")
	}
}

func TestAllDimensions(t *testing.T) {
	if len(AllDimensions) != 5 {
		t.Errorf("AllDimensions length = %d; want 5", len(AllDimensions))
	}

	expected := []string{DimWarmCool, DimSweetDry, DimFreshSpicy, DimLightDense, DimSoftSharp}
	for i, dim := range AllDimensions {
		if dim != expected[i] {
			t.Errorf("AllDimensions[%d] = %s; want %s", i, dim, expected[i])
		}
	}
}

package engine

import (
	"testing"
)

func TestNewPreferenceVector(t *testing.T) {
	pv := NewPreferenceVector()

	// All values should be initialized to 0.0
	if pv.WarmCool != 0.0 {
		t.Errorf("WarmCool = %f; want 0.0", pv.WarmCool)
	}
	if pv.SweetDry != 0.0 {
		t.Errorf("SweetDry = %f; want 0.0", pv.SweetDry)
	}
	if pv.FreshSpicy != 0.0 {
		t.Errorf("FreshSpicy = %f; want 0.0", pv.FreshSpicy)
	}
	if pv.LightDense != 0.0 {
		t.Errorf("LightDense = %f; want 0.0", pv.LightDense)
	}
	if pv.SoftSharp != 0.0 {
		t.Errorf("SoftSharp = %f; want 0.0", pv.SoftSharp)
	}
}

func TestPreferenceVector_GetSet(t *testing.T) {
	pv := NewPreferenceVector()

	// Test setting and getting each dimension
	err := pv.Set(DimWarmCool, 0.5)
	if err != nil {
		t.Errorf("Set(DimWarmCool) error = %v; want nil", err)
	}

	val, err := pv.Get(DimWarmCool)
	if err != nil {
		t.Errorf("Get(DimWarmCool) error = %v; want nil", err)
	}
	if val != 0.5 {
		t.Errorf("Get(DimWarmCool) = %f; want 0.5", val)
	}

	// Test invalid dimension
	err = pv.Set("invalid_dimension", 0.5)
	if err != ErrInvalidDimension {
		t.Errorf("Set(invalid) error = %v; want ErrInvalidDimension", err)
	}

	_, err = pv.Get("invalid_dimension")
	if err != ErrInvalidDimension {
		t.Errorf("Get(invalid) error = %v; want ErrInvalidDimension", err)
	}
}

func TestPreferenceVector_Saturation(t *testing.T) {
	pv := NewPreferenceVector()

	// Test clamping above +1
	pv.Set(DimWarmCool, 1.5)
	val, _ := pv.Get(DimWarmCool)
	if val != 1.0 {
		t.Errorf("Set(1.5) resulted in %f; want 1.0 (clamped)", val)
	}

	// Test clamping below -1
	pv.Set(DimSweetDry, -1.5)
	val, _ = pv.Get(DimSweetDry)
	if val != -1.0 {
		t.Errorf("Set(-1.5) resulted in %f; want -1.0 (clamped)", val)
	}

	// Test values within range
	pv.Set(DimFreshSpicy, 0.7)
	val, _ = pv.Get(DimFreshSpicy)
	if val != 0.7 {
		t.Errorf("Set(0.7) resulted in %f; want 0.7", val)
	}
}

func TestPreferenceVector_Clone(t *testing.T) {
	pv := NewPreferenceVector()
	pv.Set(DimWarmCool, 0.5)
	pv.Set(DimSweetDry, -0.3)

	// Clone the vector
	cloned := pv.Clone()

	// Verify clone has same values
	if cloned.WarmCool != 0.5 || cloned.SweetDry != -0.3 {
		t.Error("Clone does not have same values as original")
	}

	// Modify original, clone should remain unchanged
	pv.Set(DimWarmCool, 0.9)
	if cloned.WarmCool != 0.5 {
		t.Error("Clone was affected by changes to original")
	}
}

func TestPreferenceVector_ToMap(t *testing.T) {
	pv := NewPreferenceVector()
	pv.Set(DimWarmCool, 0.5)
	pv.Set(DimSweetDry, -0.3)

	m := pv.ToMap()

	if m[DimWarmCool] != 0.5 {
		t.Errorf("ToMap()[DimWarmCool] = %f; want 0.5", m[DimWarmCool])
	}
	if m[DimSweetDry] != -0.3 {
		t.Errorf("ToMap()[DimSweetDry] = %f; want -0.3", m[DimSweetDry])
	}
	if len(m) != 5 {
		t.Errorf("ToMap() length = %d; want 5", len(m))
	}
}

func TestPreferenceVector_IsValid(t *testing.T) {
	pv := NewPreferenceVector()
	if !pv.IsValid() {
		t.Error("New preference vector should be valid")
	}

	// Set valid values
	pv.WarmCool = 0.5
	pv.SweetDry = -0.3
	if !pv.IsValid() {
		t.Error("Preference vector with valid values should be valid")
	}
}

func TestPreferenceVector_ConfidenceLevel(t *testing.T) {
	pv := NewPreferenceVector()

	// New vector should have 0 confidence
	if pv.ConfidenceLevel() != 0.0 {
		t.Errorf("ConfidenceLevel() = %f; want 0.0", pv.ConfidenceLevel())
	}

	// Set all dimensions to 1.0, confidence should be 1.0
	pv.WarmCool = 1.0
	pv.SweetDry = 1.0
	pv.FreshSpicy = 1.0
	pv.LightDense = 1.0
	pv.SoftSharp = 1.0
	if pv.ConfidenceLevel() != 1.0 {
		t.Errorf("ConfidenceLevel() = %f; want 1.0", pv.ConfidenceLevel())
	}

	// Test intermediate value
	pv2 := NewPreferenceVector()
	pv2.WarmCool = 0.5 // |0.5| = 0.5
	// Other dimensions are 0, so average = 0.5/5 = 0.1
	expected := 0.1
	if pv2.ConfidenceLevel() != expected {
		t.Errorf("ConfidenceLevel() = %f; want %f", pv2.ConfidenceLevel(), expected)
	}
}

func TestPreferenceVector_ConfidenceLabel(t *testing.T) {
	testCases := []struct {
		confidence float64
		expected   string
	}{
		{0.0, "exploratory"},
		{0.2, "exploratory"},
		{0.3, "forming"},
		{0.5, "forming"},
		{0.6, "stable"},
		{1.0, "stable"},
	}

	for _, tc := range testCases {
		pv := NewPreferenceVector()
		// Set all dimensions to achieve target confidence
		val := tc.confidence
		pv.WarmCool = val
		pv.SweetDry = val
		pv.FreshSpicy = val
		pv.LightDense = val
		pv.SoftSharp = val

		label := pv.ConfidenceLabel()
		if label != tc.expected {
			t.Errorf("ConfidenceLabel() at %f = %s; want %s", tc.confidence, label, tc.expected)
		}
	}
}

func TestPreferenceVector_FromMap(t *testing.T) {
	pv := NewPreferenceVector()
	m := map[string]float64{
		DimWarmCool:   0.5,
		DimSweetDry:   -0.3,
		DimFreshSpicy: 0.7,
	}

	pv.FromMap(m)

	if pv.WarmCool != 0.5 {
		t.Errorf("FromMap WarmCool = %f; want 0.5", pv.WarmCool)
	}
	if pv.SweetDry != -0.3 {
		t.Errorf("FromMap SweetDry = %f; want -0.3", pv.SweetDry)
	}
	if pv.FreshSpicy != 0.7 {
		t.Errorf("FromMap FreshSpicy = %f; want 0.7", pv.FreshSpicy)
	}
	// Unset dimensions should remain 0
	if pv.LightDense != 0 {
		t.Errorf("FromMap LightDense = %f; want 0", pv.LightDense)
	}
}

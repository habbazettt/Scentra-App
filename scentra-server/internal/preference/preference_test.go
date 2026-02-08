package preference

import (
	"testing"

	"github.com/scentra/scentra-server/internal/domain"
)

func TestNewVector(t *testing.T) {
	v := NewVector()
	if v.WarmCool != 0.0 || v.SweetDry != 0.0 {
		t.Error("New vector should have all zeros")
	}
}

func TestVector_GetSet(t *testing.T) {
	v := NewVector()
	err := v.Set(domain.DimWarmCool, 0.5)
	if err != nil {
		t.Errorf("Set error = %v", err)
	}
	val, _ := v.Get(domain.DimWarmCool)
	if val != 0.5 {
		t.Errorf("Get = %f; want 0.5", val)
	}
}

func TestVector_Saturation(t *testing.T) {
	v := NewVector()
	v.Set(domain.DimWarmCool, 1.5)
	val, _ := v.Get(domain.DimWarmCool)
	if val != 1.0 {
		t.Errorf("Should clamp to 1.0, got %f", val)
	}
}

func TestVector_Clone(t *testing.T) {
	v := NewVector()
	v.Set(domain.DimWarmCool, 0.5)
	cloned := v.Clone()
	v.Set(domain.DimWarmCool, 0.9)
	if cloned.WarmCool != 0.5 {
		t.Error("Clone should be independent")
	}
}

func TestVector_Confidence(t *testing.T) {
	v := NewVector()
	if v.ConfidenceLabel() != "exploratory" {
		t.Error("Initial should be exploratory")
	}
}

func TestApplyStep_SingleStep(t *testing.T) {
	v := NewVector()
	step := Step{Dimension: domain.DimWarmCool, Direction: DirectionPositive}
	v.ApplyStepDefault(step)
	val, _ := v.Get(domain.DimWarmCool)
	if val != 0.2 {
		t.Errorf("After step = %f; want 0.2", val)
	}
}

func TestApplyStep_Saturation(t *testing.T) {
	v := NewVector()
	step := Step{Dimension: domain.DimWarmCool, Direction: DirectionPositive}
	for i := 0; i < 10; i++ {
		v.ApplyStepDefault(step)
	}
	val, _ := v.Get(domain.DimWarmCool)
	if val != 1.0 {
		t.Errorf("Should saturate at 1.0, got %f", val)
	}
}

func TestSession_TakeStep(t *testing.T) {
	s := NewSession(6)
	err := s.TakeStep(domain.DimWarmCool, DirectionPositive)
	if err != nil {
		t.Errorf("TakeStep error = %v", err)
	}
	if s.StepsTaken != 1 {
		t.Errorf("StepsTaken = %d; want 1", s.StepsTaken)
	}
}

func TestSession_Progress(t *testing.T) {
	s := NewSession(4)
	if s.Progress() != 0.0 {
		t.Error("Initial progress should be 0")
	}
	s.TakeStep(domain.DimWarmCool, DirectionPositive)
	if s.Progress() != 0.25 {
		t.Errorf("Progress = %f; want 0.25", s.Progress())
	}
}

func TestSession_IsComplete(t *testing.T) {
	s := NewSession(2)
	s.TakeStep(domain.DimWarmCool, DirectionPositive)
	s.TakeStep(domain.DimSweetDry, DirectionNegative)
	if !s.IsComplete() {
		t.Error("Session should be complete")
	}
}

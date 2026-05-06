package api

import (
	"testing"
)

func TestPhysicsCvRatio(t *testing.T) {
	// pos = 0 => CvRatio = 0
	if v := CvRatio(0); v != 0 {
		t.Errorf("CvRatio(0) should be 0, got %f", v)
	}
	// pos = 1 => CvRatio = 1
	if v := CvRatio(1); v != 1 {
		t.Errorf("CvRatio(1) should be 1, got %f", v)
	}
}

func TestPhysicsClamp(t *testing.T) {
	if v := Clamp(5, 0, 10); v != 5 {
		t.Errorf("Clamp(5, 0, 10) should be 5, got %f", v)
	}
	if v := Clamp(-1, 0, 10); v != 0 {
		t.Errorf("Clamp(-1, 0, 10) should be 0, got %f", v)
	}
	if v := Clamp(11, 0, 10); v != 10 {
		t.Errorf("Clamp(11, 0, 10) should be 10, got %f", v)
	}
}

func TestPhysicsR2(t *testing.T) {
	if v := R2(1.23456); v != 1.23 {
		t.Errorf("R2(1.23456) should be 1.23, got %f", v)
	}
	if v := R2(1.239); v != 1.24 {
		t.Errorf("R2(1.239) should be 1.24, got %f", v)
	}
}

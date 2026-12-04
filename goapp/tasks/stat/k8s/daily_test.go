package k8s

import (
	"testing"
)

func TestMedianFloat64(t *testing.T) {
	odd := []float64{10.0, 1.0, 5.0}
	if got := medianFloat64(odd); got != 5.0 {
		t.Errorf("medianFloat64(odd) = %f, expected 5.0", got)
	}

	even := []float64{10.0, 1.0, 5.0, 20.0}
	if got := medianFloat64(even); got != 7.5 {
		t.Errorf("medianFloat64(even) = %f, expected 7.5", got)
	}

	empty := []float64{}
	if got := medianFloat64(empty); got != 0 {
		t.Errorf("medianFloat64(empty) = %f, expected 0", got)
	}
}

func TestMedianInt(t *testing.T) {
	odd := []int{10, 1, 5}
	if got := medianInt(odd); got != 5 {
		t.Errorf("medianInt(odd) = %d, expected 5", got)
	}

	even := []int{10, 1, 5, 20}
	if got := medianInt(even); got != 8 {
		t.Errorf("medianInt(even) = %d, expected 8", got)
	}
}

func TestIntervalDate(t *testing.T) {
	for ts, want := range map[string]string{
		"2026-12-02 00:00:00": "2026-12-01",
		"2026-12-02 01:00:00": "2026-12-02",
		"2026-12-02 23:00:00": "2026-12-02",
		"bad":                 "",
	} {
		if got := intervalDate(ts); got != want {
			t.Errorf("intervalDate(%q) = %q, want %q", ts, got, want)
		}
	}
}

func TestMeasuredCombine(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	if got := maxMeasured(maxMeasured(nil, nil), nil); got != nil {
		t.Fatalf("max of nothing = %v, want nil", *got)
	}
	if got := maxMeasured(maxMeasured(maxMeasured(nil, f(3)), nil), f(5)); got == nil || *got != 5 {
		t.Fatalf("max = %v, want 5", got)
	}
	if got := maxMeasured(f(0), nil); got == nil || *got != 0 {
		t.Fatalf("a measured 0 must stay 0, got %v", got)
	}
	if got := addMeasured(addMeasured(addMeasured(nil, f(2)), nil), f(3)); got == nil || *got != 5 {
		t.Fatalf("sum = %v, want 5", got)
	}
}

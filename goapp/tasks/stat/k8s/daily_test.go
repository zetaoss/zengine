package k8s

import (
	"testing"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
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

func TestAggregateDailyRedis(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	assertFloatPtr := func(t *testing.T, name string, got, want *float64) {
		t.Helper()
		if want == nil {
			if got != nil {
				t.Errorf("%s = %v, want nil", name, *got)
			}
			return
		}
		if got == nil {
			t.Errorf("%s = nil, want %v", name, *want)
			return
		}
		if *got != *want {
			t.Errorf("%s = %v, want %v", name, *got, *want)
		}
	}

	if rows := aggregateDaily(nil); len(rows) != 0 {
		t.Fatalf("empty input returned %d rows, want 0", len(rows))
	}

	rows := aggregateDaily([]statmodels.K8sHourly{
		{
			Timeslot: "2026-11-29 12:00:00",
		},
		{
			Timeslot: "2026-11-30 12:00:00",
		},
		{
			Timeslot:                 "2026-12-01 00:00:00",
			RedisPersistMemoryUsed:   f(10),
			RedisPersistMemoryMax:    f(256),
			RedisVolatileMemoryUsed:  f(100),
			RedisVolatileMemoryMax:   f(800),
			RedisVolatileEvictedKeys: f(7),
			RedisVolatileHits:        f(70),
			RedisVolatileMisses:      f(7),
		},
		{
			Timeslot:                 "2026-12-01 01:00:00",
			RedisPersistMemoryUsed:   f(30),
			RedisPersistMemoryMax:    f(256),
			RedisVolatileMemoryUsed:  f(220),
			RedisVolatileMemoryMax:   f(400),
			RedisVolatileEvictedKeys: f(0),
			RedisVolatileHits:        f(100),
			RedisVolatileMisses:      f(10),
		},
		{
			Timeslot:                 "2026-12-01 12:00:00",
			RedisPersistMemoryUsed:   f(20),
			RedisPersistMemoryMax:    nil,
			RedisVolatileMemoryUsed:  f(180),
			RedisVolatileMemoryMax:   f(800),
			RedisVolatileEvictedKeys: nil,
			RedisVolatileHits:        f(250),
			RedisVolatileMisses:      nil,
		},
		{
			Timeslot:                 "2026-12-02 00:00:00",
			RedisPersistMemoryUsed:   f(999),
			RedisPersistMemoryMax:    f(512),
			RedisVolatileMemoryUsed:  f(999),
			RedisVolatileMemoryMax:   f(1600),
			RedisVolatileEvictedKeys: f(0),
			RedisVolatileHits:        f(50),
			RedisVolatileMisses:      f(5),
		},
	})

	if len(rows) != 4 {
		t.Fatalf("len(rows) = %d, want 4", len(rows))
	}
	wantDates := []string{"2026-11-29", "2026-11-30", "2026-12-01", "2026-12-02"}
	for i, want := range wantDates {
		if rows[i].Timeslot != want {
			t.Fatalf("rows[%d].Timeslot = %q, want %q", i, rows[i].Timeslot, want)
		}
	}

	assertFloatPtr(t, "11-29 persist used", rows[0].RedisPersistMemoryUsed, nil)
	assertFloatPtr(t, "11-29 persist max", rows[0].RedisPersistMemoryMax, nil)
	assertFloatPtr(t, "11-29 volatile used", rows[0].RedisVolatileMemoryUsed, nil)
	assertFloatPtr(t, "11-29 volatile max", rows[0].RedisVolatileMemoryMax, nil)
	assertFloatPtr(t, "11-29 evicted", rows[0].RedisVolatileEvictedKeys, nil)
	assertFloatPtr(t, "11-29 hits", rows[0].RedisVolatileHits, nil)
	assertFloatPtr(t, "11-29 misses", rows[0].RedisVolatileMisses, nil)

	assertFloatPtr(t, "11-30 persist used", rows[1].RedisPersistMemoryUsed, nil)
	assertFloatPtr(t, "11-30 persist max", rows[1].RedisPersistMemoryMax, nil)
	assertFloatPtr(t, "11-30 volatile used", rows[1].RedisVolatileMemoryUsed, nil)
	assertFloatPtr(t, "11-30 volatile max", rows[1].RedisVolatileMemoryMax, nil)
	assertFloatPtr(t, "11-30 evicted", rows[1].RedisVolatileEvictedKeys, f(7))
	assertFloatPtr(t, "11-30 hits", rows[1].RedisVolatileHits, f(70))
	assertFloatPtr(t, "11-30 misses", rows[1].RedisVolatileMisses, f(7))

	assertFloatPtr(t, "12-01 persist used", rows[2].RedisPersistMemoryUsed, f(30))
	assertFloatPtr(t, "12-01 persist max", rows[2].RedisPersistMemoryMax, f(256))
	assertFloatPtr(t, "12-01 volatile used", rows[2].RedisVolatileMemoryUsed, f(220))
	assertFloatPtr(t, "12-01 volatile max", rows[2].RedisVolatileMemoryMax, f(800))
	assertFloatPtr(t, "12-01 evicted", rows[2].RedisVolatileEvictedKeys, f(0))
	assertFloatPtr(t, "12-01 hits", rows[2].RedisVolatileHits, f(400))
	assertFloatPtr(t, "12-01 misses", rows[2].RedisVolatileMisses, f(15))

	assertFloatPtr(t, "12-02 persist used", rows[3].RedisPersistMemoryUsed, f(999))
	assertFloatPtr(t, "12-02 persist max", rows[3].RedisPersistMemoryMax, f(512))
	assertFloatPtr(t, "12-02 volatile used", rows[3].RedisVolatileMemoryUsed, f(999))
	assertFloatPtr(t, "12-02 volatile max", rows[3].RedisVolatileMemoryMax, f(1600))
	assertFloatPtr(t, "12-02 evicted", rows[3].RedisVolatileEvictedKeys, nil)
	assertFloatPtr(t, "12-02 hits", rows[3].RedisVolatileHits, nil)
	assertFloatPtr(t, "12-02 misses", rows[3].RedisVolatileMisses, nil)
}

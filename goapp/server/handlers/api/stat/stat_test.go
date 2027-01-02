package stat

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zetaoss/zengine/goapp/models/stat"
)

func TestHourlyEndUTC(t *testing.T) {
	t.Parallel()

	a := hourlyEndUTC(time.Date(2026, 3, 16, 16, 7, 0, 0, time.UTC), 10)
	if got := a.Format(time.RFC3339); got != "2026-03-16T15:00:00Z" {
		t.Fatalf("hourlyEndUTC before cutoff = %s", got)
	}

	b := hourlyEndUTC(time.Date(2026, 3, 16, 16, 10, 0, 0, time.UTC), 10)
	if got := b.Format(time.RFC3339); got != "2026-03-16T16:00:00Z" {
		t.Fatalf("hourlyEndUTC at cutoff = %s", got)
	}
}

func TestBuildHourlyPayload(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	to := from.Add(47 * time.Hour)
	rows := []statmodels.StatCF{
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_requests", Value: "123"},
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_browserMap", Value: "{\"Chrome\":10}"},
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_ipClassMap", Value: `[{"key":"searchEngine","requests":10},{"key":"noRecord","requests":90}]`},
	}

	payload := buildCFHourlyPayload(from, to, rows)
	timeslots, ok := payload["timeslots"].([]string)
	if !ok {
		t.Fatalf("timeslots type mismatch: %T", payload["timeslots"])
	}
	if len(timeslots) != 48 {
		t.Fatalf("timeslots len=%d", len(timeslots))
	}

	requests, ok := payload["sum_requests"].([]any)
	if !ok {
		t.Fatalf("sum_requests type mismatch: %T", payload["sum_requests"])
	}
	if requests[2] != float64(123) {
		t.Fatalf("sum_requests[2]=%v", requests[2])
	}

	classes, ok := payload["sum_ipClassMap"].([]any)
	if !ok {
		t.Fatalf("sum_ipClassMap type mismatch: %T", payload["sum_ipClassMap"])
	}
	entries, ok := classes[2].([]any)
	if !ok || len(entries) != 2 {
		t.Fatalf("sum_ipClassMap[2]=%v", classes[2])
	}
	if classes[0] != nil {
		t.Fatalf("sum_ipClassMap[0]=%v, expected nil", classes[0])
	}
}

func TestStatErrorIsNotCacheable(t *testing.T) {
	w := httptest.NewRecorder()
	statError(w)
	if w.Code != http.StatusInternalServerError || w.Result().Header.Get("Cache-Control") != "no-store" || w.Body.String() != "internal server error\n" {
		t.Fatalf("status = %d, headers = %v, body = %q", w.Code, w.Header(), w.Body.String())
	}
}

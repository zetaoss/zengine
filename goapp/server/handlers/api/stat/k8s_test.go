package stat

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/k8s"
)

func TestFetchStoredSeries(t *testing.T) {
	status, body := http.StatusOK, `{"status":"ok","result":{"pod_count":{"2026-03-16T00:00:00Z":0,"2026-03-16T01:00:00Z":4},"new_metric":{}}}`
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.String()
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	slots := timeSlots(from, from.Add(2*time.Hour), time.Hour)
	stored, err := fetchStoredSeries(context.Background(), srv.URL, "1h", slots, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/stats/series?since=2026-03-16T00%3A00%3A00Z&step=1h&until=2026-03-16T02%3A00%3A00Z"; query != want {
		t.Errorf("query = %s, want %s", query, want)
	}
	payload := buildStoredPayload(slots, stored)
	if pods := payload["pod_count"].([]any); len(pods) != 3 || pods[0] != 0.0 || pods[1] != 4.0 || pods[2] != nil {
		t.Errorf("pod_count = %v, want a measured 0, 4 and nil", pods)
	}
	for _, name := range append([]string{"new_metric"}, statmodels.StatK8sMetricNames...) {
		if values, ok := payload[name].([]any); !ok || len(values) != len(slots) {
			t.Errorf("%s = %v", name, payload[name])
		}
	}

	status, body = http.StatusNotFound, `{"error":"unknown route"}`
	if _, err := fetchStoredSeries(context.Background(), srv.URL, "1h", slots, false); err == nil {
		t.Error("a missing /stats must be an error outside development")
	}
	if stored, err := fetchStoredSeries(context.Background(), srv.URL, "1h", slots, true); err != nil || len(stored) != 0 {
		t.Errorf("without /stats in development: %v, %v", stored, err)
	}
	status, body = http.StatusServiceUnavailable, `{"status":"error","error":"stats database unavailable"}`
	for _, devMode := range []bool{false, true} {
		if _, err := fetchStoredSeries(context.Background(), srv.URL, "1h", slots, devMode); err == nil {
			t.Error("a database failure must be an error, not an empty chart")
		}
	}
}

func TestTenMinuteSlots(t *testing.T) {
	to := time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)
	slots := timeSlots(to.Add(-(k8s.TenMinSlots-1)*k8s.TenMinStep), to, k8s.TenMinStep)
	if len(slots) != k8s.TenMinSlots || slots[0] != "2026-11-28T01:10:00Z" || slots[len(slots)-1] != "2026-11-30T01:00:00Z" {
		t.Errorf("%d slots, %s to %s", len(slots), slots[0], slots[len(slots)-1])
	}
}

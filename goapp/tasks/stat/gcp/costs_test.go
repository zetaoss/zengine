package gcp

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

func TestFetchCosts(t *testing.T) {
	t.Parallel()

	status, body := http.StatusOK, `{"status":"ok","result":[{"month":"2026-11","currency":"KRW","cost":123456.5}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gcp/costs" {
			t.Errorf("path=%s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	rows, enabled, err := fetchCosts(context.Background(), srv.URL)
	want := []statmodels.GCPCost{{Month: "2026-11", Currency: "KRW", Cost: 123456.5}}
	if err != nil || !enabled || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows=%v enabled=%v err=%v", rows, enabled, err)
	}

	status, body = http.StatusNotFound, "404 page not found"
	if rows, enabled, err := fetchCosts(context.Background(), srv.URL); err != nil || enabled || rows != nil {
		t.Errorf("not configured: rows=%v enabled=%v err=%v", rows, enabled, err)
	}

	status, body = http.StatusBadGateway, `{"status":"error","error":"bigquery api: 403"}`
	if _, _, err := fetchCosts(context.Background(), srv.URL); err == nil {
		t.Error("bob error: want an error")
	}
}

package adsense

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

func TestFetchPayments(t *testing.T) {
	t.Parallel()

	status, body := http.StatusOK, `{"status":"ok","result":[{"date":"2026-10-21","amount":120,"currency":"USD"},{"date":"2026-11-21","amount":100.5,"currency":"USD"},{"date":"2026-11-21","amount":1.25,"currency":"USD"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/adsense/payments" {
			t.Errorf("path=%s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	rows, enabled, err := fetchPayments(context.Background(), srv.URL)
	want := []statmodels.AdSensePayment{{PaidOn: "2026-10-21", Currency: "USD", Amount: 120}, {PaidOn: "2026-11-21", Currency: "USD", Amount: 101.75}}
	if err != nil || !enabled || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows=%v enabled=%v err=%v", rows, enabled, err)
	}

	status, body = http.StatusNotFound, "404 page not found"
	if rows, enabled, err := fetchPayments(context.Background(), srv.URL); err != nil || enabled || rows != nil {
		t.Errorf("not configured: rows=%v enabled=%v err=%v", rows, enabled, err)
	}

	status, body = http.StatusBadGateway, `{"status":"error","error":"token request: 400"}`
	if _, _, err := fetchPayments(context.Background(), srv.URL); err == nil {
		t.Error("bob error: want an error")
	}
}

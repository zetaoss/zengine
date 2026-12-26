package fx

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

func TestRates(t *testing.T) {
	t.Parallel()

	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2026-07-01..2026-08-31" || r.URL.RawQuery != "base=USD&symbols=KRW" {
			t.Errorf("url=%s", r.URL)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"rates":{"2026-06-30":{"KRW":1},"2026-07-23":{"KRW":1400.5},"2026-07-24":{"KRW":2},"2026-08-20":{"KRW":3},"2026-08-21":{"KRW":1384.23},"2026-08-24":{"KRW":4},"2026-09-24":{"KRW":5}}}`)
	}))
	defer srv.Close()

	daily, err := fetchDaily(context.Background(), srv.URL+"/", "2026-07-01", "2026-08-31")
	if err != nil {
		t.Fatal(err)
	}
	want := []statmodels.ExchangeRate{{Month: "2026-07", USDKRW: 1400.5}, {Month: "2026-08", USDKRW: 1384.23}}
	if got := monthlyRates(daily, "2026-07"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	status = http.StatusBadGateway
	if _, err := fetchDaily(context.Background(), srv.URL+"/", "2026-07-01", "2026-08-31"); err == nil {
		t.Error("want an error")
	}
}

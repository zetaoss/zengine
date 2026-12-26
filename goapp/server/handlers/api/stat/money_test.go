package stat

import (
	"math"
	"reflect"
	"testing"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

func TestDepositKRW(t *testing.T) {
	t.Parallel()

	if got := math.Round(depositKRW(205, 1000)); got != 198000 {
		t.Errorf("got %v, want 198000", got)
	}
}

func TestBuildMoneyPayload(t *testing.T) {
	t.Parallel()

	months := []string{"2026-05", "2026-06", "2026-07", "2026-08", "2026-09"}
	got := buildMoneyPayload(months,
		[]statmodels.AdSensePayment{{PaidOn: "2026-06-21", Currency: "USD", Amount: 100}, {PaidOn: "2026-08-21", Currency: "USD", Amount: 100}},
		[]statmodels.GCPCost{{Month: "2026-06", Currency: "KRW", Cost: 160335.14}, {Month: "2026-07", Currency: "KRW", Cost: 100}, {Month: "2026-08", Currency: "KRW", Cost: 100}, {Month: "2026-09", Currency: "KRW", Cost: 100}},
		[]statmodels.ExchangeRate{{Month: "2026-06", USDKRW: 1500}})
	if want := []any{nil, 141075.0, 0.0, nil, nil}; !reflect.DeepEqual(got["income"], want) {
		t.Errorf("income=%v, want %v", got["income"], want)
	}
	if want := []any{nil, 176369.0, 110.0, 110.0, 110.0}; !reflect.DeepEqual(got["expense"], want) {
		t.Errorf("expense=%v, want %v", got["expense"], want)
	}
	if want := []any{nil, 100.0, 0.0, 100.0, nil}; !reflect.DeepEqual(got["payments"], want) {
		t.Errorf("payments=%v, want %v", got["payments"], want)
	}
	if want := []any{nil, 160335.0, 100.0, 100.0, 100.0}; !reflect.DeepEqual(got["cost"], want) {
		t.Errorf("cost=%v, want %v", got["cost"], want)
	}
	if want := []any{nil, -35294.0, -110.0, nil, -110.0}; !reflect.DeepEqual(got["net"], want) {
		t.Errorf("net=%v, want %v", got["net"], want)
	}
	if got := buildMoneyPayload(months[:1], nil, nil, nil); !reflect.DeepEqual(got["income"], []any{nil}) {
		t.Errorf("empty: %v", got)
	}
}

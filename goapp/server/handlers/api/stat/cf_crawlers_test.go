package stat

import "testing"

func TestBuildCrawlerPayload(t *testing.T) {
	t.Parallel()

	slots := []string{"2026-12-06T07:00:00Z", "2026-12-06T08:00:00Z"}
	payload := buildCrawlerPayload(slots, []crawlerSlotRow{
		{Slot: slots[1], Bot: "bing", Status: 200, Requests: 146},
		{Slot: slots[1], Bot: "bing", Status: 403, Requests: 30},
		{Slot: slots[1], Bot: "bing", Status: 429, Requests: 10},
		{Slot: slots[1], Bot: "bing", Status: 404, Requests: 8},
		{Slot: slots[1], Bot: "bing", Status: 503, Requests: 2},
		{Slot: slots[1], Bot: "bing", Status: 502, Requests: 4},
		{Slot: slots[0], Bot: "google", Status: 200, Requests: 99},
		{Slot: slots[0], Bot: "google", Status: 301, Requests: 1},
		{Slot: slots[0], Bot: "unknown", Status: 200, Requests: 5},
		{Slot: "2026-12-06T09:00:00Z", Bot: "google", Status: 200, Requests: 5},
	})

	want := map[string][]any{
		"bing_requests":          {nil, int64(200)},
		"bing_forbidden_ratio":   {nil, 15.0},
		"bing_limited_ratio":     {nil, 5.0},
		"bing_not_found_ratio":   {nil, 4.0},
		"bing_unavailable_ratio": {nil, 1.0},
		"bing_error_ratio":       {nil, 2.0},
		"google_requests":        {int64(100), nil},
		"google_limited_ratio":   {0.0, nil},
		"naver_requests":         {nil, nil},
	}
	for name, values := range want {
		got := payload[name].([]any)
		for i := range values {
			if got[i] != values[i] {
				t.Errorf("%s=%v, want %v", name, got, values)
				break
			}
		}
	}
	if bots := payload["bots"].([]string); len(bots) != 6 || bots[0] != "google" {
		t.Errorf("bots=%v", bots)
	}
}

package cf

import (
	"context"
	"net/url"

	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"
)

// Group is one timeslot of Cloudflare zone analytics from bob: an RFC3339 datetime for hourly
// data, a date (YYYY-MM-DD) for daily data, or a month (YYYY-MM) for monthly data.
// Metric values are the text stored in stat_cf_*.
type Group struct {
	Timeslot    string            `json:"timeslot"`
	ThroughDate string            `json:"through_date,omitempty"`
	Metrics     map[string]string `json:"metrics"`
}

// FetchAnalytics asks bob for zone analytics. interval is "hour" (since/until RFC3339), "day"
// (since/until YYYY-MM-DD, until exclusive), or "month" (since/until YYYY-MM, both inclusive).
func FetchAnalytics(ctx context.Context, bobEndpoint, interval, since, until string) ([]Group, error) {
	var groups []Group
	err := bobapi.Get(ctx, bobEndpoint, "/cloudflare/analytics", url.Values{"interval": {interval}, "since": {since}, "until": {until}}, &groups)
	return groups, err
}

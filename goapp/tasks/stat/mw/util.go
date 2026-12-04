package mw

import (
	"log/slog"

	"context"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
)

type mwStatsPayload struct {
	Query struct {
		Statistics app.H `json:"statistics"`
	} `json:"query"`
}

func FetchMWStats(ctx context.Context, taskCtx taskctx.Context) (app.H, error) {
	apiServer := taskCtx.Config().App.APIServer
	if apiServer == "" {
		return nil, fmt.Errorf("apiServer is required")
	}

	u, err := url.Parse(apiServer)
	if err != nil {
		return nil, err
	}
	u.Path = "/w/api.php"

	q := u.Query()
	q.Set("action", "query")
	q.Set("meta", "siteinfo")
	q.Set("siprop", "statistics")
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("mediawiki api failed: %d %s", resp.StatusCode, string(b))
	}

	var payload mwStatsPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	if len(payload.Query.Statistics) == 0 {
		return nil, fmt.Errorf("mediawiki response missing query.statistics")
	}

	return payload.Query.Statistics, nil
}

// MainLengths counts non-redirect main namespace pages, and those shorter than 300 and 600 bytes.
type MainLengths struct {
	Pages *int64
	Lt300 *int64
	Lt600 *int64
}

// CountMainLengths reads MediaWiki's page table. On error it logs and returns nil counts, so
// the other statistics are still stored.
func CountMainLengths(db *gorm.DB) MainLengths {
	var r struct {
		Pages int64
		Lt300 int64
		Lt600 int64
	}
	err := db.Raw("SELECT COUNT(*) AS pages, COALESCE(SUM(page_len < 300), 0) AS lt300, COALESCE(SUM(page_len < 600), 0) AS lt600 FROM zetawiki.page WHERE page_namespace = 0 AND page_is_redirect = 0").Scan(&r).Error
	if err != nil {
		slog.Warn("count main namespace page lengths", "err", err)
		return MainLengths{}
	}
	return MainLengths{Pages: &r.Pages, Lt300: &r.Lt300, Lt600: &r.Lt600}
}

func ToInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case float32:
		return int(x)
	case int:
		return x
	case int64:
		return int(x)
	case string:
		var n int
		_, _ = fmt.Sscanf(x, "%d", &n)
		return n
	default:
		return 0
	}
}

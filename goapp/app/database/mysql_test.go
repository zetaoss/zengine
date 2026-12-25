package database

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestLoggerSkipsOnlyRecordNotFound(t *testing.T) {
	for _, tc := range []struct {
		name string
		age  time.Duration
		err  error
		want string
	}{
		{"missing row", 0, gorm.ErrRecordNotFound, ""},
		{"database error", 0, errors.New("connection refused"), "connection refused"},
		{"slow query", time.Second, nil, "SLOW SQL"},
		{"slow query without a row", time.Second, gorm.ErrRecordNotFound, "SLOW SQL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			newLogger(&buf).Trace(context.Background(), time.Now().Add(-tc.age), func() (string, int64) { return "SELECT 1", 0 }, tc.err)
			got := buf.String()
			if tc.want == "" && got != "" {
				t.Errorf("logged %q, want nothing", got)
			}
			if !strings.Contains(got, tc.want) {
				t.Errorf("logged %q, want %q", got, tc.want)
			}
		})
	}
}

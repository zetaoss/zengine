package registry

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"
)

type failingTask struct{ err error }

func (t failingTask) Execute(context.Context, taskctx.Context, struct{}) (app.H, error) {
	return nil, t.err
}

func TestOptionalSource(t *testing.T) {
	status := func(code int) error {
		return fmt.Errorf("fetch: %w", &bobapi.StatusError{Path: "/ga/report", Status: code})
	}
	for name, tc := range map[string]struct {
		err      error
		opts     []option
		disabled bool
	}{
		"route not served":               {status(http.StatusNotFound), []option{optionalSource()}, true},
		"upstream failure":               {status(http.StatusBadGateway), []option{optionalSource()}, false},
		"route not served, not optional": {status(http.StatusNotFound), nil, false},
	} {
		r := &Registry{specs: map[string]Spec{}}
		register(r, "x", time.Second, failingTask{tc.err}, tc.opts...)
		out, err := r.specs["x"].process(context.Background(), nil, nil)
		if (err == nil) != tc.disabled || (tc.disabled && out["disabled"] != true) {
			t.Errorf("%s: out=%v err=%v", name, out, err)
		}
	}
}

func TestExternalStatTasksAreOptional(t *testing.T) {
	for _, spec := range New().AllSpecs() {
		external := strings.HasPrefix(spec.Type, "stat-cf-") || strings.HasPrefix(spec.Type, "stat-ga-") || strings.HasPrefix(spec.Type, "stat-gsc-")
		if spec.optionalSource != external {
			t.Errorf("%s: optionalSource=%v", spec.Type, spec.optionalSource)
		}
	}
}

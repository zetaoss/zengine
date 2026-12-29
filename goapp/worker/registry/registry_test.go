package registry

import (
	"errors"
	"testing"
	"time"

	"github.com/hibiken/asynq"
)

func TestCronSpecsHavePeriodBasedUniqueTTLAndRevokePolicy(t *testing.T) {
	reg := New()
	wantUnique := map[string]time.Duration{
		"runbox-pruner":         3 * time.Minute,
		"stat-gsc-inspect":      15 * time.Minute,
		"stat-k8s-10m":          30 * time.Minute,
		"request-pruner":        48 * time.Hour,
		"common-report-nanny":   2 * time.Hour,
		"request-matcher":       2 * time.Hour,
		"stat-gsc-sitemap":      2 * time.Hour,
		"stat-adsense-payments": 12 * time.Hour,
		"stat-exchange-rates":   12 * time.Hour,
		"stat-gcp-costs":        12 * time.Hour,
		"stat-cf-daily":         2 * time.Hour,
		"stat-cf-hourly":        2 * time.Hour,
		"stat-cf-monthly":       12 * time.Hour,
		"stat-cf-crawler":       2 * time.Hour,
		"stat-ga-daily":         2 * time.Hour,
		"stat-ga-hourly":        2 * time.Hour,
		"stat-ga-monthly":       12 * time.Hour,
		"stat-gsc-daily":        2 * time.Hour,
		"stat-gsc-hourly":       2 * time.Hour,
		"stat-k8s-daily":        2 * time.Hour,
		"stat-k8s-hourly":       2 * time.Hour,
		"stat-mw-daily":         2 * time.Hour,
		"stat-mw-hourly":        2 * time.Hour,
	}

	for _, spec := range reg.AllSpecs() {
		if spec.Cron != "" {
			want, ok := wantUnique[spec.Type]
			if !ok {
				t.Fatalf("missing expected UniqueTTL entry for cron task %q (%s)", spec.Type, spec.Cron)
			}
			if spec.UniqueTTL != want {
				t.Fatalf("task %q UniqueTTL = %v, want %v", spec.Type, spec.UniqueTTL, want)
			}
			if !spec.RevokeOnFinalFail {
				t.Fatalf("cron task %q must have RevokeOnFinalFail=true", spec.Type)
			}

			_, opts, err := NewTask(spec, nil)
			if err != nil {
				t.Fatalf("NewTask(%q) error = %v", spec.Type, err)
			}
			hasUnique := false
			for _, opt := range opts {
				if opt.Type() == asynq.UniqueOpt {
					hasUnique = true
					if opt.Value() != want {
						t.Fatalf("NewTask(%q) Unique opt value = %v, want %v", spec.Type, opt.Value(), want)
					}
				}
				if opt.Type() == asynq.TaskIDOpt {
					t.Fatalf("NewTask(%q) must not set fixed TaskID option", spec.Type)
				}
			}
			if !hasUnique {
				t.Fatalf("NewTask(%q) missing asynq.Unique option", spec.Type)
			}
			continue
		}

		if spec.RevokeOnFinalFail {
			t.Fatalf("non-cron task %q should preserve archived state (RevokeOnFinalFail=false)", spec.Type)
		}
	}

	for _, preserved := range []string{"runbox", "common-report"} {
		spec, ok := reg.FindSpec(preserved)
		if !ok {
			t.Fatalf("missing spec %q", preserved)
		}
		if spec.RevokeOnFinalFail {
			t.Fatalf("%q must preserve archived tasks (RevokeOnFinalFail=false)", preserved)
		}
	}
}

func TestApplyFailurePolicy(t *testing.T) {
	baseErr := errors.New("upstream timeout")
	revocable := Spec{Type: "stat-mw-daily", MaxRetries: 3, RevokeOnFinalFail: true}
	zeroRetryRevocable := Spec{Type: "stat-gsc-inspect", MaxRetries: 0, RevokeOnFinalFail: true}
	preserved := Spec{Type: "runbox", MaxRetries: 0, RevokeOnFinalFail: false}

	// Non-final attempt on revocable task keeps regular retry behavior.
	got := applyFailurePolicy(revocable, 1, 3, true, baseErr)
	if errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected non-final retry error not to be RevokeTask, got %v", got)
	}

	// Final attempt on revocable task wraps RevokeTask.
	got = applyFailurePolicy(revocable, 3, 3, true, baseErr)
	if !errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected final attempt error to wrap RevokeTask, got %v", got)
	}

	// Zero-retry revocable task wraps RevokeTask on first failure.
	got = applyFailurePolicy(zeroRetryRevocable, 0, 0, true, baseErr)
	if !errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected maxRetry=0 revocable error to wrap RevokeTask, got %v", got)
	}

	// Explicit SkipRetry on revocable task wraps RevokeTask even before maxRetry.
	got = applyFailurePolicy(revocable, 0, 3, true, errors.Join(asynq.SkipRetry, baseErr))
	if !errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected SkipRetry revocable error to wrap RevokeTask, got %v", got)
	}

	// Invalid payload on revocable task wraps RevokeTask.
	got = applyFailurePolicy(revocable, 0, 3, true, errInvalidPayload)
	if !errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected invalid payload revocable error to wrap RevokeTask, got %v", got)
	}

	// Preserved task never wraps RevokeTask on final failure.
	got = applyFailurePolicy(preserved, 0, 0, true, baseErr)
	if errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected preserved task not to wrap RevokeTask, got %v", got)
	}

	// Preserved task invalid payload wraps SkipRetry (not RevokeTask).
	got = applyFailurePolicy(preserved, 0, 0, true, errInvalidPayload)
	if !errors.Is(got, asynq.SkipRetry) || errors.Is(got, asynq.RevokeTask) {
		t.Fatalf("expected preserved invalid payload to wrap SkipRetry only, got %v", got)
	}
}

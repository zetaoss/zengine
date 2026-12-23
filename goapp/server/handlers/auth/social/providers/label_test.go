package providers

import (
	"strings"
	"testing"

	"github.com/zetaoss/zengine/goapp/server/handlers/auth/social/providers/label"
)

func TestExtractLabel(t *testing.T) {
	for _, tc := range []struct{ provider, body, want string }{
		{"google", `{"sub":"1","email":"abcdef@example.com","name":"Ab"}`, "ab***@example.com"},
		{"google", `{"sub":"1","name":"Ab"}`, "Ab"},
		{"google", `{"sub":"1"}`, ""},
		{"github", `{"id":1,"login":"octocat","name":"Octo"}`, "@octocat"},
		{"github", `{"id":1,"login":"octocat","name":null}`, "@octocat"},
		{"github", `{"id":1,"name":"Octo"}`, "Octo"},
		{"facebook", `{"id":"1","name":"Kim","email":"abcdef@example.com"}`, "Kim"},
		{"facebook", `{"id":"1","email":"abcdef@example.com"}`, "ab***@example.com"},
		{"facebook", `{"id":"1"}`, ""},
		{"google", `not json`, ""},
	} {
		p, _ := Get(tc.provider)
		if got := p.ExtractLabel([]byte(tc.body)); got != tc.want {
			t.Errorf("%s %s: label = %q, want %q", tc.provider, tc.body, got, tc.want)
		}
	}
}

func TestMaskEmailNeverShowsTheWholeLocalPart(t *testing.T) {
	for in, want := range map[string]string{
		"a@example.com":   "***@example.com",
		"ab@example.com":  "a***@example.com",
		"abc@example.com": "ab***@example.com",
		"가나다@example.com": "가나***@example.com",
		"@example.com":    "",
		"abc@":            "",
		"abc":             "",
	} {
		if got := label.MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLabelFirstCleansText(t *testing.T) {
	if got := label.First(" \n", "a\u202eb\x00c"); got != "abc" {
		t.Errorf("First = %q", got)
	}
	if got := label.First(strings.Repeat("가", 200)); len([]rune(got)) != 80 {
		t.Errorf("length = %d, want 80", len([]rune(got)))
	}
}

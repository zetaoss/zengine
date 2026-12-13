package social

import (
	"strings"
	"testing"
)

func TestSanitizeReturnto(t *testing.T) {
	for _, keep := range []string{
		"대문",
		"특수:기여/Foo",
		":/tool/common-report",
		":/wiki/특수:기록",
		":/w/index.php?title=MySQL&action=history",
		":/w/index.php?title=리눅스&diff=prev&oldid=100",
		":/w/index.php?title=%ED%8A%B9%EC%88%98:%EA%B2%80%EC%83%89&search=a+b&offset=500",
	} {
		if got := sanitizeReturnto(keep); got != keep {
			t.Errorf("sanitizeReturnto(%q) = %q, want it unchanged", keep, got)
		}
	}
	for _, drop := range []string{
		"",
		"https://example.com/",
		"://example.com/",
		":/\\example.com",
		":/../w/index.php?title=A",
		":/login?next=https://example.com",
		":/wiki/A\r\nSet-Cookie: a=b",
		":/wiki/A?b=<script>",
		"A?action=history",
		":/w/index.php?title=" + strings.Repeat("a", 200),
	} {
		if got := sanitizeReturnto(drop); got != "" {
			t.Errorf("sanitizeReturnto(%q) = %q, want empty", drop, got)
		}
	}
}

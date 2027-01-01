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
		"Foo...Bar",
		":/wiki/Foo...Bar",
		":/w/index.php?title=Foo...Bar&action=history",
		":/w/index.php?title=A/../B&action=history",
		":/w/index.php?title=특수:검색&search=https://example.com&offset=500",
		":/w/index.php?title=%ED%8A%B9%EC%88%98:%EA%B2%80%EC%83%89&search=a+b&offset=500",
		":/w/index.php?title=" + strings.Repeat("%EA%B0%80", 85) + "&action=edit",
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
		":/wiki/../../w/index.php",
		":/..",
		":/https://example.com",
		"://example.com/?title=A",
		"//example.com/?title=A",
		":/\\example.com?title=A",
		":/w/index.php?title=A\\B",
		":/wiki/A\r\nSet-Cookie: a=b",
		":/wiki/A?b=<script>",
		"A?action=history",
		":/w/index.php?title=" + strings.Repeat("a", 1024),
	} {
		if got := sanitizeReturnto(drop); got != "" {
			t.Errorf("sanitizeReturnto(%q) = %q, want empty", drop, got)
		}
	}
}

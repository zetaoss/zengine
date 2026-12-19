package prod

import (
	"net/url"
	"strings"
)

// appRoutes are the pages in svelte/src/routes. Paths outside this list get the app with status 404.
// TestAppRoutesMatchSvelte fails when the two differ.
var appRoutes = []string{
	"/",
	"/disclaimer",
	"/forum",
	"/forum/[id]",
	"/forum/[id]/edit",
	"/forum/new",
	"/login",
	"/logout",
	"/onelines",
	"/privacy",
	"/social-join/[token]",
	"/terms",
	"/tool",
	"/tool/article-tpl",
	"/tool/binder",
	"/tool/common-report",
	"/tool/common-report/[id]",
	"/tool/disambig",
	"/tool/frontplay",
	"/tool/metric",
	"/tool/metric/[range]",
	"/tool/stat",
	"/tool/stat/[range]",
	"/tool/write-request",
	"/tool/write-request/[mode]",
	"/user/[user_name]",
	"/user/[user_name]/edit",
}

// isAppRoute takes an escaped path, so that an encoded slash (%2F) stays inside its segment as in SvelteKit.
func isAppRoute(escapedPath string) bool {
	for _, route := range appRoutes {
		if matchRoute(route, escapedPath) {
			return true
		}
	}
	return false
}

func matchRoute(route, escapedPath string) bool {
	want := strings.Split(route, "/")
	got := strings.Split(escapedPath, "/")
	if len(want) != len(got) {
		return false
	}
	for i := range want {
		segment, err := url.PathUnescape(got[i])
		if err != nil {
			return false
		}
		if strings.HasPrefix(want[i], "[") {
			if segment == "" {
				return false
			}
		} else if want[i] != segment {
			return false
		}
	}
	return true
}

package prod

import "strings"

// appRoutes are the pages in svelte/src/routes. Paths outside this list get the app with status 404.
// TestAppRoutesMatchSvelte fails when the two differ.
var appRoutes = []string{
	"/",
	"/forum",
	"/forum/[id]",
	"/forum/[id]/edit",
	"/forum/new",
	"/login",
	"/logout",
	"/onelines",
	"/social-join/[token]",
	"/tool",
	"/tool/article-tpl",
	"/tool/binder",
	"/tool/common-report",
	"/tool/common-report/[id]",
	"/tool/disambig",
	"/tool/frontplay",
	"/tool/stat",
	"/tool/stat/[range]",
	"/tool/write-request",
	"/tool/write-request/[mode]",
	"/user/[user_name]",
	"/user/[user_name]/edit",
}

func isAppRoute(cleanPath string) bool {
	for _, route := range appRoutes {
		if matchRoute(route, cleanPath) {
			return true
		}
	}
	return false
}

func matchRoute(route, cleanPath string) bool {
	want := strings.Split(route, "/")
	got := strings.Split(cleanPath, "/")
	if len(want) != len(got) {
		return false
	}
	for i := range want {
		if strings.HasPrefix(want[i], "[") {
			if got[i] == "" {
				return false
			}
		} else if want[i] != got[i] {
			return false
		}
	}
	return true
}

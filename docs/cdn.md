# CDN cache

Anonymous page views are cached by the CDN in front of MediaWiki (`$wgUseCdn`) for `$wgCdnMaxAge`, 3 days. MediaWiki sends `Cache-Control: s-maxage=...` for a page that may be shared, and purges it when it is edited, deleted or moved or when a template it uses changes.

MediaWiki answers `Cache-Control: private` instead when the response sets a cookie. Rendering a page that is not in the parser cache writes to the database, and MediaWiki then sets the short-lived `cpPosIndex` cookie (ChronologyProtector), which makes the next request wait for database replicas. So the first view of a page, the one a CDN stores, would not be shareable.

`ZetaExtension\Cdn\CdnHooks` turns ChronologyProtector off for `GET` and `HEAD` requests of visitors who are not logged in. The cookie has no use there: such a request does not save anything that the visitor reads back, and zengine uses one database server without replicas. Logged-in users and `POST` requests keep it.

## Go responses

The router sets `Cache-Control: private, no-store` before middleware runs, including on social login redirects and callbacks. Authentication can reject a request before its handler runs. JSON errors and statistics failures send `no-store`. Successful public statistics GET routes (including HEAD) remain eligible for caching. Check the Varnish allowlist when adding a public statistics route.

The main app injects the visitor's consent policy into its HTML. Successful HTML responses use `private, no-cache` so the browser revalidates the page and shared caches cannot reuse it. Missing routes and missing build assets receive a 404 with `no-store`.

SvelteKit writes only files with a content hash in their names under `/_app/immutable/`, so a changed file gets a new URL. The Go server relies on that and does not check the names: never put other files there. It sends `public, max-age=31536000, immutable` with the 200 and 304 responses of regular files in that directory. The 304 matters for browsers that still hold a copy with a shorter lifetime: revalidating it extends the lifetime. Directories, redirects and errors do not get the header, and neither do files outside that directory, such as `/_app/version.json`. A file of an older version that is no longer in the image is a 404 with `no-store`.

# CDN cache

Anonymous page views are cached by the CDN in front of MediaWiki (`$wgUseCdn`) for `$wgCdnMaxAge`, 3 days. MediaWiki sends `Cache-Control: s-maxage=...` for a page that may be shared, and purges it when it is edited, deleted or moved or when a template it uses changes.

MediaWiki answers `Cache-Control: private` instead when the response sets a cookie. Rendering a page that is not in the parser cache writes to the database, and MediaWiki then sets the short-lived `cpPosIndex` cookie (ChronologyProtector), which makes the next request wait for database replicas. So the first view of a page, the one a CDN stores, would not be shareable.

`ZetaExtension\Cdn\CdnHooks` turns ChronologyProtector off for `GET` and `HEAD` requests of visitors who are not logged in. The cookie has no use there: such a request does not save anything that the visitor reads back, and zengine uses one database server without replicas. Logged-in users and `POST` requests keep it.

# Configuration

The zengine image receives configuration in two forms:

1. **Environment variables**: goapp and MediaWiki (PHP) read values from the process environment. They do not read an env file directly; the deployment environment provides container variables. See `config.env.example` in the repository root.
2. **Externally mounted files**: Files that are not stored in this repository and are provided by the deployment environment. Each deployment decides how to provide them.

## Principles

- This repository specifies whether each file is **maintained here** or **provided externally** (required or optional).
- Do not store secrets in this repository. The application and mounted PHP settings read secrets from **environment variables**. The deployment environment supplies the variable values. Credentials for external analytics APIs (Cloudflare, Google) live in bob, not here.
- Use environment variables for values that differ between environments. Use mounted files (`SiteSettings.php`) only when the configuration structure differs by environment.
- Extension loading and general extension settings are maintained here (`BaseExtensionSettings.php`), next to the installation list, so adding or removing an extension is one change and can be tried with this repository alone. Site-specific parts are loaded and configured by the mounted `SiteExtensionSettings.php`, so they are not exposed: abuse controls (AbuseFilter, auto-confirm thresholds) and extensions that depend on site services (S3 file storage, mail, Score's Shellbox).

## Environment variables

### goapp (`goapp/app/config/config.go`)

| Variable | Default | Description |
| --- | --- | --- |
| `APP_URL` | | Site URL. MediaWiki also uses this for `$wgServer`. |
| `API_SERVER` | | Internal base URL used by the server to call the MediaWiki API (`/w/api.php`), for example to check the logged-in user or collect statistics. |
| `AVATAR_BASE_URL` | | Avatar service URL. |
| `DEV_MODE` | `false` | Development mode, including the Vite dev-server proxy. |
| `INTERNAL_SECRET_KEY` | | Authentication key for internal APIs (`/api/internal/*`), shared with the avatar service. |
| `LOG_LEVEL` | `info` | Log level. |
| `DB_HOST`, `DB_USERNAME`, `DB_PASSWORD` | | MariaDB connection settings. The port is fixed at `3306` and goapp's database at `ldb` (MediaWiki's tables are named with their database, `zetawiki.`). |
| `REDIS_PERSIST_HOST` | goapp defaults to `127.0.0.1`; MediaWiki requires a host to be configured (port `6379` is fixed) | Redis for data that must not be evicted: task queues (Asynq), authentication tokens, and rate limits. See [redis.md](redis.md). |
| `REDIS_VOLATILE_HOST` | goapp defaults to `127.0.0.1`; MediaWiki requires a host to be configured (port `6379` is fixed) | Redis for data that may be evicted: caches. See [redis.md](redis.md). |
| `AD_CLIENT`, `AD_SLOTS` | | Advertising. `AD_SLOTS` is comma-separated. |
| `GA_MEASUREMENT_ID` | | Google Analytics measurement ID for the frontend tag. |
| `BOB_ENDPOINT` | | Base URL of [bob](https://github.com/zetaoss/bob), the in-cluster app server, without a trailing `/`. goapp appends the feature path: `/adsense/payments` (`stat-adsense-payments`), `/cloudflare/analytics` (`stat-cf-daily`, `stat-cf-hourly`), `/cloudflare/crawlers` (`stat-cf-crawler`: verified search crawler responses per hour, the last 48 hours, 30 days on the first run), `/ga/report` (`stat-ga-*`), `/gcp/costs` (`stat-gcp-costs`), `/gsc/query` (`stat-gsc-daily`, `stat-gsc-hourly`), `/gsc/sitemaps` (`stat-gsc-sitemap`), `/gsc/inspect` (`stat-gsc-inspect`: every 5 minutes, up to 10 random articles, spreading `GSC_INSPECT_PER_DAY` over the Pacific day; their canonical URLs come from `API_SERVER`), `/metrics/` (k8s stats for `stat-k8s-hourly`, `stat-k8s-10m` and `ctl metrics`), `/runbox`, `/search`. |
| `GSC_INSPECT_PER_DAY` | `0` | How many random articles `stat-gsc-inspect` checks with the Search Console URL Inspection API per Pacific day (bob `/gsc/inspect`). The API allows 2,000 a day per site; `0` turns the task off. |
| `GITHUB_CLIENT_ID/SECRET`, `GOOGLE_CLIENT_ID/SECRET` | | Social login. |

At startup, goapp reads these values and injects `window.ZCONF` (`avatarBaseUrl`, `gaMeasurementId`, `adClient`, `adSlots`) into the frontend (`goapp/server/runtime/common/injector.go`).

### MediaWiki (PHP)

Most variables are read by `BaseSettings.php`. Set all variables without defaults; list and optional values such as `MW_CDN_SERVERS` and `AD_*` may be empty. goapp and MediaWiki both use the role-specific Redis variables.

| Variable | Use |
| --- | --- |
| `APP_URL` | `$wgServer` (also derives `$wgInternalServer` with `http://` scheme for internal CDN purges; if `SiteSettings.php` overrides `$wgServer`, update `$wgInternalServer` to match) |
| `DB_HOST`, `DB_USERNAME`, `DB_PASSWORD` | `$wgDBserver`, `$wgDBuser`, `$wgDBpassword`. The port is fixed as `3306` and the database name as `zetawiki` (goapp also refers to tables as `zetawiki.*`). |
| `REDIS_VOLATILE_HOST` | Cache `$wgObjectCaches['redis-volatile']`. Port `6379` is fixed. See [redis.md](redis.md). |
| `REDIS_PERSIST_HOST` | Session cache `$wgObjectCaches['redis-persist']`. ZetaExtension social login state (`includes/Auth/PersistRedis.php`) also reads tokens written by goapp from here. Port `6379` is fixed. |
| `MW_SECRET_KEY`, `MW_UPGRADE_KEY` | `$wgSecretKey`, `$wgUpgradeKey` (secrets). |
| `MW_CDN_SERVERS` | `$wgCdnServers` (comma-separated; appends `:80` when a host omits a port because libcurl proxy defaults to 1080. Put trusted proxy IPs/CIDRs in `SiteSettings.php`'s `$wgCdnServersNoPurge`). |
| `SHELLBOX_SCORE_URL`, `SHELLBOX_SECRET_KEY` | `$wgShellboxUrls['score']`, `$wgShellboxSecretKey` (the key is secret). |
| `AVATAR_BASE_URL`, `GA_MEASUREMENT_ID`, `AD_CLIENT`, `AD_SLOTS` | Skin constants (see below). |
| `YOUTUBE_API_KEY` | Optional YouTube Data API v3 key for interactive playlist panels (the key is secret). |
| `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY` | Optional Cloudflare Turnstile keys for the login captcha, read by `BaseExtensionSettings.php` (the second is secret). If either is empty, the login form uses the arithmetic captcha. |
| `MW_INSTALL_PATH` | ZetaExtension maintenance scripts. The image sets this to the MediaWiki directory (`dev`: `/var/www/html`, `prod`: `/app/w`). |

## MediaWiki settings files

All files are placed in the MediaWiki directory (`$IP`). `LocalSettings.php` is the entry point and requires the following files in order. Later files override earlier values.

| Order | File | Source | Purpose |
| --- | --- | --- | --- |
| - | `LocalSettings.php` | Maintained here (`mwz/settings/`) | Entry point; loads the files below in order. |
| 1 | `BaseSettings.php` | Maintained here (`mwz/settings/`) | Shared site, database, cache and job-queue, CDN, upload, permission, and skin settings, including skin constants. Values and secrets come from environment variables (above). |
| 2 | `SiteSettings.php` | Externally provided (required) | Environment-specific settings, excluding extension configuration. Examples include development debug settings and `$wgCdnServersNoPurge`. |
| 3 | `BaseExtensionSettings.php` | Maintained here (`mwz/settings/`) | `wfLoadExtension` calls for the bundled and external extensions and ZetaExtension, except the site-specific ones below. |
| 4 | `SiteExtensionSettings.php` | Externally provided (required) | Site-specific extensions, loaded and configured together: AbuseFilter with the auto-confirm thresholds, AWS (S3 file repository), MailAPI and Score. |

The image places `LocalSettings.php`, `BaseSettings.php` and `BaseExtensionSettings.php` in the MediaWiki directory (`/app/w`), after moving MediaWiki there, so a settings change does not rebuild the MediaWiki layer. The `dev` image does not include them; the development environment links them from the working tree. The deployment environment places `SiteSettings.php` and `SiteExtensionSettings.php` in the same directory. MediaWiki will not start if either file is missing. If a file has no settings, provide a file containing only `<?php`.

### Notes on `BaseSettings.php`

PHP settings files carry no comments; the reasons behind non-obvious values are kept here.

- **Message cache**: `$wgUseLocalMessageCache = true` also keeps interface messages in each server's APCu. Without it, every page view asks Redis for about 50 messages one by one. Servers notice an edited message by comparing a hash in Redis on each request, so an edit reaches every server without waiting for its APCu copy to expire.
- **Localisation cache**: `$wgLocalisationCacheConf['store'] = 'array'` with `$wgCacheDirectory = "$IP/cache"` keeps each language's messages and settings in a container-local PHP file (`cache/<language>.l10n.php`) instead of the `l10n_cache` table. OPcache holds the file in shared memory, so a request reads it without looking up keys one by one as with the CDB files of `'files'`. MediaWiki writes the file of a language on its first use. With `opcache.validate_timestamps = 0`, PHP-FPM does not notice a file that is rewritten while it runs, so build the languages that readers use before PHP-FPM starts (`php maintenance/run.php rebuildLocalisationCache --lang=ko,en`), with the same settings and extensions, and restart it after changing them. All 548 languages together take about 160 MB of OPcache.
- **`$wgAuthenticationTokenVersion`**: mixed into every session and "keep me logged in" token. Bumping it (for example `'1'` → `'2'`) logs every user out, e.g. after a session or `$wgSecretKey` leak. Removing it would also log everyone out once, since the default is `null`.
- **`$wgEmbedVideoRequireConsent`**: Set to `false` to render the standard player directly for standalone videos and playlists. Visible players can contact their providers before a visitor starts playback.
- **`$wgEmbedVideoUseEmbedStyleForLocalVideos`** is `false` because the default loads the EmbedVideo stylesheet and overlay script on every page. The parser still adds the stylesheet for standard embeds. Uploaded videos use native browser controls.
- **`$wgUseParsoidParser`**: MediaWiki 1.47 enables Parsoid by default; set to `false` during the 1.43 → 1.47 upgrade to keep the legacy parser until ZetaSkin, ZetaExtension, and extension compatibility with Parsoid rendering is verified in a separate migration.
- **`usenewrc` = 0**: Recent changes and the watchlist list each change on its own line, not grouped by page, as on Wikimedia wikis (`wmgEnhancedRecentChanges` is `false` by default there) though MediaWiki's own default is `1`. Users can still turn grouping on in their preferences.
- **`confirmed` group**: inherits every `autoconfirmed` right through `$wgGroupInheritsPermissions`, as on Wikimedia wikis. `autoconfirmed` is implicit and needs 90 days and 100 edits here, while `move` is not given to `user`, so a new account that is trusted (for example a bot) can be given `confirmed` by hand and have it removed once it becomes autoconfirmed.
- **`eliminator` group**: `delete`, `undelete`, `browsearchive`, `deletedhistory` and `deletedtext`, the deletion rights common to the group on Wikimedia wikis (jawiki, ptwiki), for accounts such as bots that delete pages without the other `sysop` rights. It replaces the earlier `deleter` group (`delete` only), which had no members; old rights log entries now show `deleter` by its internal name.
- **`$wgRemoveCredentialsBlacklist`** stays at MediaWiki's default, which holds `PasswordAuthenticationRequest`, so `Special:RemoveCredentials` and `action=removeauthenticationdata` cannot remove a password. Passwords are removed only on the login methods page, which keeps at least one way to log in (see `docs/goapp.md`, Social login).
- **`$wgReauthenticateTime`** stays at MediaWiki's default (3600 seconds). Reauthenticating with a social account follows the same limits.
- Only bureaucrats can assign `confirmed` and `eliminator`, as `$wgAddGroups` does not open them to administrators. Their display names are in `mwz/extensions/ZetaExtension/i18n/`.
- **Sitemap** (`$wgSitemapApiConfig`, `$wgSitemapNamespaces`): MediaWiki serves the sitemap at `/w/rest.php/site/v1/sitemap/0`. It lists only articles (`NS_MAIN`) and skips redirects, so search engines see only real pages. `lastmod` is the page's `page_touched` time, which also changes when a template the page uses changes. robots.txt must allow this path and give it as `Sitemap:`, because `/w/` is otherwise disallowed.

### Skin constants

`BaseSettings.php` defines the PHP constants used by ZetaSkin (`mwz/skins/ZetaSkin/includes/SkinZetaSkin.php`).

| Constant | Value |
| --- | --- |
| `AVATAR_BASE_URL`, `GA_MEASUREMENT_ID`, `AD_CLIENT` | Environment variables with the same names. |
| `AD_SLOTS` | The `AD_SLOTS` environment variable, split on commas into an array. |

The skin passes these to the frontend as `window.ZCONF`, built with `json_encode` so the values are escaped.

The skin's bundle is built with content-hashed names (`dist/app.<hash>.js`, `dist/app.<hash>.css`), and the build writes `dist/assets.php` with those names and the content hash of the main app's `/track.js`. `SkinZetaSkin` requires that file (cached by OPcache), so a changed file always gets a new URL and the files can be cached as immutable. The Vite dev server writes `assets.php` too, pointing at the dev stubs `app.js`/`app.css` with their content hash as the query string; without either a build or the dev server the skin fails to render.

## MediaWiki extensions

- **External extensions** (not bundled with MediaWiki, fetched from Git): `mwz/extensions.yaml` lists what is installed. Listed extensions are installed in the image's `base` stage; comment out an entry to remove it. Each extension specifies a source (`repo`/`tag`). The installed commit is pinned in `mwz/extensions.lock` (`make extensions-lock`), so a moving branch such as `REL1_47` stays on the same commit until the lock is updated. PHP dependencies are pinned in `hack/mediawiki-composer.lock`.
- **ZetaExtension**: Part of this repository (`mwz/extensions/ZetaExtension`), so it is not listed for external installation. **ZetaSkin** is a skin and is loaded by `BaseSettings.php`.
- **Bundled extensions** (Cite, VisualEditor, etc.): Nothing needs to be installed.
- **Loading and configuration**: `mwz/settings/BaseExtensionSettings.php` loads the extensions; adding an external extension means an entry in `mwz/extensions.yaml` and a `wfLoadExtension` line there. AbuseFilter, AWS, MailAPI and Score are site-specific, so the externally provided `SiteExtensionSettings.php` loads and configures them instead; without it they are not loaded. An installed extension that is not loaded is simply unused.
- **OAuth** reads its PEM signing keys from the fixed paths `/run/secrets/oauth2/private.key` and `/run/secrets/oauth2/public.key`. The deployment mounts the same key pair into every MediaWiki process, readable by `www-data` with mode `0440` or `0640` (the OAuth library warns about other modes); `SiteExtensionSettings.php`, which loads after it, may override the paths. Without the files only OAuth requests fail. Update the MediaWiki schema with the new image before rolling out web pods, because OAuth hooks query its tables on ordinary edits. OAuth tables left by an old installation lack `oarc_owner_only`, which `update.php` no longer adds; if they are empty, drop `oauth_registered_consumer`, `oauth_accepted_consumer` and `oauth2_access_tokens` and let `update.php` recreate them. OAuth identifies users by central ID through the local lookup (`$wgMWOAuthSharedUserIDs = true`, `$wgMWOAuthSharedUserSource = 'local'`), which on a single wiki is the local user ID, as with the default `false` that MediaWiki 1.47 deprecates. Logged-in users with a confirmed wiki email address may register and manage their own consumers. This configuration is intended for owner-only consumers; ordinary consumers require approval by a user with `mwoauthmanageconsumer`. Administrators (`sysop`) have it so they can disable or re-enable any consumer at Special:OAuthManageConsumers (the extension has no deletion, and owners can only change keys, IP restrictions and the secret; grants change only by proposing a new version); they do not approve ordinary consumers here. Owner-only OAuth 2 tokens do not expire automatically; users can revoke them. To check it after updating OAuth or its dependencies, log in as a user with a confirmed email, `POST /w/rest.php/oauth2/client` with `owner_only: true`, `is_confidential: true`, `grant_types: ["client_credentials"]` and `scopes: ["basic", "editpage"]` (plus `name`, `description` and that user's `email`), then call `api.php` with `Authorization: Bearer <access_token>`: editing an existing page succeeds and creating a page fails with `cantcreate`.
- **Math** is not loaded; SimpleMathJax renders `<math>` instead.
- **Google results on the search page**: ZetaExtension adds a Google results section under the wiki's own results on `Special:Search` when `$wgZetaGoogleSearchEngineId` holds a Programmable Search Engine ID, for example in `SiteExtensionSettings.php`; it is empty by default, which turns the section off. The Google script loads only when the section comes near the screen, and the section hides itself when the script fails or finds nothing. Once the section loads, the visitor's browser sends the search words to Google.
- **VisualEditor** loads only for users who may edit: ZetaExtension's `VisualEditorBeforeEditor` hook (`includes/VisualEditor/VisualEditorHooks.php`) returns `false` without the `edit` right, so anonymous readers, who cannot edit, do not download its init modules.

## Other externally provided files

MediaWiki patches are included in the image ([patches.md](patches.md)).

| File | Target source | Current source | Purpose |
| --- | --- | --- | --- |
| Container startup script | Maintained here (dev/prod-specific) | Provided externally | Place configuration files and start services. |
| `nginx.conf`, `php-fpm.conf`, `php.ini` | Maintained here (dev/prod-specific) | Provided externally | Web server and PHP configuration. |
| `dist_ads.txt`, `dist_robots.txt` | Maintained here | Provided externally | Static files (`/app/svelte/dist/`). |

After moving to the target structure, the only externally provided files will be `SiteSettings.php` and `SiteExtensionSettings.php`.

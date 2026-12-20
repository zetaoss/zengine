# zengine

Monorepo for ZetaWiki services.

## Components

- `svelte/`: main frontend application
- `goapp/`: primary HTTP server for `/`, `/api/*`, `/auth/*`, background and scheduled tasks
- `w/`: MediaWiki core
- `mwz/extensions/ZetaExtension/`: custom MediaWiki extension
- `mwz/skins/ZetaSkin/`: custom MediaWiki skin

## Routing (High Level)

- `/` -> Go app (and frontend)
- `/api/*` -> Go app API routes
- `/auth/*` -> Go app auth routes
- `/wiki/*`, `/w/*` -> MediaWiki stack

## Developer Docs

- Agent execution guide: `AGENTS.md`
- GoApp development and task system: `docs/goapp.md`
- Configuration (environment variables, own vs injected files): `docs/config.md`
- Redis roles (persist / volatile): `docs/redis.md`
- CDN cache of anonymous page views: `docs/cdn.md`
- Frontend apps, skin islands and linking user text (linkify, linkifyText): `docs/front.md`

## Development

Build the MediaWiki runtime with `docker build --target base .`. The default
target is the production image. Use Go 1.25 and Node 24 with pnpm 11 for
local builds. Run `./hack/dev-sync` to install dependencies. In development
mode set `VITE_DEV_HOST` to the main Vite host and port (default `127.0.0.1:5173`).

## MediaWiki Extensions

`mwz/extensions.yaml` lists the third-party MediaWiki extensions installed into
the image and where they come from (repo and tag); `mwz/extensions.lock` pins
the installed commits. `mwz/settings/BaseExtensionSettings.php` loads
them (and the bundled extensions and ZetaExtension); site-specific
ones (AbuseFilter, AWS, MailAPI, Score) are loaded by the deployment's
`SiteExtensionSettings.php` (see `docs/config.md`).

```sh
make extensions-lock      # after editing the list, or to pick up new commits; commit the lock
make composer-lock        # after adding/removing installed extensions; commit the lock
```

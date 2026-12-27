# Agent Working Guide (/app)

This guide helps coding agents quickly understand the monorepo and choose where to work.

## Core Mandates

- **Contextual Precedence**: This file and directory-level `AGENTS.md` files contain the source of truth for repository workflows and standards.
- **Engineering Standards**:
  - **Go Backend**: Follow clean architecture (handlers -> services/jobs -> models). Use GORM for DB operations.
  - **Svelte Frontend**:
    - Maintain mobile-first responsive design using Tailwind CSS.
    - Use reactive stores for shared state.
    - **Quality Standards**:
      - **No `any`**: Strictly avoid `any` types. Define proper interfaces or types.
      - **Import Sorting**: Always maintain sorted imports (use `eslint --fix`).
      - **Verification**: Run `npm run check` and `eslint` before finalizing changes.
      - **Svelte Warnings**: Treat `svelte-check` warnings as review items and resolve them (or document why they are intentionally kept).
  - **Shared Code**: `svelte/src/shared/` holds only code that both main and skin Svelte import. Code used by one app goes in that app's `src/lib/`; `hack/check-shared.mjs` (part of `make checks`) fails otherwise. Never edit the symlink in `mwz/`.

## Scope

- Use `README.md` for a short project overview.
- Use this file for repo-level navigation and investigation workflow.
- Put subsystem details in directory-level `AGENTS.md` files.

## Codebase Map

- `goapp/`: Go backend application
  - `server`: API server handling HTTP requests, routing, and auth
  - `worker`: Background worker for processing jobs and scheduled tasks
  - `tool`: Command-line tool for managing jobs and MediaWiki extensions
- `mwz/`: MediaWiki customization
  - `mwz/extensions/ZetaExtension/`: MediaWiki extension hooks
  - `mwz/skins/ZetaSkin/`: MediaWiki skin integration
  - `mwz/skins/ZetaSkin/svelte/`: **skin svelte** (Svelte components integrated into the skin)
- `svelte/`: **main svelte** (Frontend routes and UI for the main application)
- `w/`: MediaWiki core (Git-ignored)

## Key Subsystems

- **Common-Report**: Aggregated search results and statistics reporting.
- **Forum**: Community discussion board for posts and replies.
- **Write-Request**: User-driven requests for wiki content creation.

## First Checks By Task

- API behavior:
  - Route table: `goapp/server/routes.go`
  - Route handlers: `goapp/server/handlers/api/**`
- Auth/permission issues:
  - Go middleware: `goapp/server/middleware/**`
  - Social auth handler: `goapp/server/handlers/auth/social/social.go`
- Frontend route wiring:
  - `svelte/src/routes/**`
- MediaWiki hook side effects:
  - `mwz/extensions/ZetaExtension/extension.json`
  - `mwz/extensions/ZetaExtension/includes/**`

## Standard Route Investigation Workflow

1. Confirm route in `goapp/server/routes.go`.
2. Open the mapped handler in `goapp/server/handlers/api/**`.
3. Verify middleware and authorization chain.
4. Identify DB tables/models used by the handler.
5. Trace frontend callers in `svelte/src/routes/**` and shared utils.

## Frontend Styling Rule

- Prefer the design tokens defined in `svelte/src/shared/assets/appcn-globals.css`.
- Use Tailwind utilities to express those tokens in markup, rather than introducing ad hoc CSS.

## Frontend Responsive Utilities

- Skin mobile breakpoint source of truth: `mwz/skins/ZetaSkin/svelte/src/lib/utils/screen.ts`
  - `isMdOrLargerStore`: Svelte store (reactive)
  - `isMdOrLarger()`: getter function
- Responsive Styling Rules:
  - Breakpoint follows Tailwind's `md` screen.
  - **Mobile-first**: Write default styles for mobile, use Tailwind `md:` utilities for medium-screen enhancements.
  - **Component Scoping**: Component-specific responsive sizes (e.g. modal dimensions) should use component-local Tailwind classes when practical.
- `mwz/skins/ZetaSkin/svelte/src/shared` is a symlink to `svelte/src/shared`.
  - Utils, components, and styles used by both apps are maintained in **main svelte**'s `shared` folder.
  - Changes are automatically reflected in **skin svelte** via this symlink.

## Frontend Dev Runtime

- Run both Vite servers with `pnpm run dev` for HMR.
- For `mwz/skins/ZetaSkin/svelte` edits, do **not** assume manual `vite build` is required before verification.
- In dev mode, `mwz/skins/ZetaSkin/svelte/vite.config.ts` serves `src/main.ts` through Vite; `dist/app.js` and `dist/app.css` exist mainly as compatibility stubs for MediaWiki asset injection, not as the live source of truth.
- If browser behavior looks stale in dev, prefer checking the Vite dev server/HMR path and browser cache behavior before rebuilding `dist/`.
- When debugging skin Svelte, remember that the page can reload through MediaWiki while the actual JS module still comes from the Vite dev server; `dist/` timestamps alone do not prove the runtime bundle in use.

## Runtime Routing (Nginx Front)

- Nginx listens on `:80` as the public entrypoint.
- `/api/*` -> Go app routes.
- `/auth/*` -> Go app routes.
- `/` -> proxied to Go app (`127.0.0.1:8080`).
- `/api/stat/*` -> served by Go app stat handlers.
- `/wiki/*`, `/w/*` -> MediaWiki rules.

## Subsystem Docs

- GoApp development and task execution guide: `docs/goapp.md`

## Dev Process Notes

- Release: a PR does not set a version. Merging changes to files going into the image (anything except `docs/`, `.github/` and Markdown) runs `.github/workflows/release.yml`, which picks the next version from the latest `v0.x.y` tag on main (`hack/release.mjs`), builds `ghcr.io/zetaoss/zengine:<tag>`, and creates the tag and the GitHub release.
  - The patch number goes up by default. Add the `minor` label to the PR to raise the minor number instead; on a PR that releases nothing, the label applies to the next release.
  - Do not push tags or create releases by hand. Rerun the failed jobs to retry a release; if the image changed since that run built it, or a newer release exists, the rerun stops with the reason.
  - A released version is never rebuilt. If its image is missing, the workflow stops for a manual check.

- Check the installed MediaWiki version from the repository root with:

  ```bash
  php w/maintenance/run.php Version --server localhost
  ```

  The current development environment runs MediaWiki 1.47 LTS. Prefer this command over inferring the runtime version from source files or dependency metadata.
- Rebuild and restart changed Go processes before testing. Check the logs for each service.

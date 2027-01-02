# GoApp Development and Operations Guide

This guide describes the structure of the `goapp` Go backend, local development, HTTP runtime, and Asynq task processing.

## Code structure

| Role | Path |
| --- | --- |
| Process and CLI entry points | `goapp/cmd/{server,worker,scheduler,tool}` |
| API route registry | `goapp/server/routes.go` |
| API and authentication handlers | `goapp/server/handlers/**` |
| Router and middleware | `goapp/server/router/**` |
| Services | `goapp/services/**` |
| Background tasks | `goapp/tasks/**` |
| Models | `goapp/models/**` |
| Task registry and worker | `goapp/worker/**` |
| Database, configuration, and task context | `goapp/app/**` |

HTTP requests generally flow from handler to service or task to model. GORM is used for database operations.

## Processes and deployment topology

```text
server     Any number
worker     Any number
scheduler  Exactly one
```

```bash
cd /app/goapp
go run ./cmd/server
go run ./cmd/worker
go run ./cmd/scheduler
```

- The server handles HTTP requests and enqueues tasks, so it can scale horizontally.
- Asynq coordinates task claims through Redis, so workers can scale horizontally.
- Running multiple schedulers enqueues the same cron tasks from each instance. Keep the deployed scheduler at exactly one replica, and do not combine it with the worker deployment.
- If the scheduler stops, already-enqueued tasks continue to run, but no cron tasks are created while it is down.

### Health endpoints

The server answers `GET /healthz` on its HTTP port. The worker and scheduler have no HTTP server of their own, so each starts a small one (`goapp/app/health`):

| Process | Address | `/livez` | `/readyz` |
| --- | --- | --- | --- |
| worker | `:8081` | 200 while the process runs | Redis (asynq) and database ping |
| scheduler | `:8082` | 200 while the process runs | Redis (asynq) ping |

- The ports differ so that all processes can share a network namespace.
- `/readyz` returns 503 with the error (`not ready: database: ...`) and gives up after 3 seconds. Use it as a readiness probe so a worker that cannot reach its dependencies shows as not ready instead of failing every task unnoticed.
- The worker and scheduler are not behind a Service, so not ready blocks no traffic and the worker keeps taking tasks. What readiness gives is visibility (the pod shows `0/1`) and a rolling update that stops when the new pod never becomes ready. Set the probe's `timeoutSeconds` above 3 so a failure records the 503 body rather than a probe timeout.
- Use `/livez` for the liveness probe. It does not check dependencies, so a Redis or database outage does not restart the processes in a loop; they reconnect on their own.
- If the health server cannot listen, the process exits with an error.
- The database DSN sets `timeout=5s`, so opening a connection to a host that does not answer fails in 5 seconds instead of the OS TCP timeout.

The Dockerfile builds `server`, `worker`, `scheduler`, and `tool` binaries into `/app/bin` in the image. Kubernetes selects the process with each container's `command`. The scheduler deployment must run exactly one replica of `/app/bin/scheduler`.

## Development runtime

Build and run server, worker and scheduler separately from goapp.
Rebuild and restart the affected processes after changes.

Inspect routes with:

```bash
go run ./cmd/tool routes
```

## HTTP runtime

- Nginx on `:80` is the public entry point.
- `/`, `/api/*`, and `/auth/*` are forwarded to GoApp.
- `/wiki/*` and `/w/*` are served by the MediaWiki stack.
- In dev mode, frontend requests are proxied to Vite at `VITE_DEV_HOST` (default `127.0.0.1:5173`).
- In production, `/app/svelte/dist` is served and runtime settings are injected into `window.ZCONF` in `index.html`.

## Middleware and access control

Use the `Router` middleware factory to keep `routes.go` declarative.

- `r.WithUser()`: Adds user information to the context if the user is logged in.
- `r.User()`: Requires a logged-in user.
- `r.Unblocked()`: Requires a logged-in user who is not blocked.
- `r.Sysop()`: Allows only system administrators.
- `r.Internal()`: Allows only internal calls with a valid signature.
- `r.Owner(model)`: Allows only the resource owner.
- `r.OwnerOrSysop(model)`: Allows the owner or a system administrator.

## Main subsystems

### User profile

- Frontend: `svelte/src/routes/user/[user_name]/UserProfile.svelte`
- The Activity tab calls the MediaWiki API directly through `mwapi` in Svelte. Contribution flags can be array values such as `"new"` and `"top"`.

### Social login

- Frontend: `svelte/src/shared/utils/login.ts` (login link), `svelte/src/routes/social-join/**`, `svelte/src/shared/components/loginMethods/**`
- Handlers: `goapp/server/handlers/auth/social/social.go` (OAuth), ZetaExtension `includes/Auth/RestSocialBridge.php` and `RestSocialCreate.php` (MediaWiki session and account), `LoginMethods.php`, `RestLoginMethods.php` and `SocialReauth.php` (login methods and reauthentication)
- Flow: `/auth/redirect/{provider}` stores the OAuth state twice: in the `social_oauth` cookie, which proves that this browser started the flow, and as `oauthstate:<state>` (10 minutes) in the persist Redis, which holds the mode (`login` or `reauth`), the user and the level. The callback checks the cookie and reads the Redis record once; a missing, expired or reused record, or a Redis error, ends the flow whatever the mode. It looks up the `user_social` row but never creates one. If it is linked to a user, it stores a `mwbridge:<token>` (60 seconds) with the user and the `user_social` id and redirects to `/w/rest.php/social/bridge?token=…`. The bridge checks again, when it uses the token, that the row is still linked to that user and not deleted, so a token issued just before an unlink does not log in. It then clears the reauthentication state of another user, resets the session id and tokens as MediaWiki's own login does, logs the browser in and redirects to `returnto`. Otherwise it stores a `socialjoin:<token>` (10 minutes) with the provider and the account id and redirects to `/social-join/<token>`, where `/w/rest.php/social/create` creates the account, inserts the row (or takes over an unlinked one) in the same transaction, and returns a bridge URL. The account id of someone who does not finish signing up or linking (`sociallink:<token>`, 10 minutes) is therefore only in Redis and expires with the token. All tokens can be used once.
- Browser binding: the callback also sets the `social_bind` cookie to a random nonce (HttpOnly, SameSite=Lax, ends with the browser session) and puts its SHA-256 in both token payloads as `bind`; `social/create` carries it into the bridge token it makes. `social/bridge` and `social/create` reject a token with 403 unless the request's cookie matches (`includes/Auth/SocialBind.php`), and the bridge clears the cookie after logging in. A token taken from the redirect therefore works only in the browser that finished the OAuth flow, so nobody can log another browser in to their account (login CSRF) or have someone else create an account linked to their social identity. A new login replaces the cookie, so of two logins started in parallel only the later one completes.
- Reauthentication: MediaWiki 1.47 asks for a fresh login per security-sensitive operation (`Special:UserLogin?force=<operation>`); logging in alone does not count, for passwords and social accounts alike, except for the login methods operation (`ZetaLoginMethods`): `SocialReauth::recordLogin` records the login time for it, so someone who logged in within `$wgReauthenticateTime` is not asked again. A session restored from the "remember me" cookies has no such record. On that page `SocialReauth` adds a button for each usable linked social account, to `/auth/redirect/{provider}?mode=reauth&level=<operation>`. The level must be in an allow-list (in Go and in the bridge) and is kept in the Redis state and the bridge token, not read from the request again. The callback refuses a social account linked to another user; the bridge refuses unless the session's user is the token's, then records the time for that level in the session (`zetaSocialAuth`) and resets the session id and tokens. The `SecuritySensitiveOperationStatus` hook turns `REAUTH` into `OK` when that time is within `$wgReauthenticateTime` for the operation, judged as AuthManager does (an integer, or the pair of limits; the last action time only counts for the same user). It leaves `OK` and `FAIL` alone. Google and GitHub show their account chooser (`prompt=select_account`) for reauthentication, which does not guarantee that the user typed a password again.
- Login page: MediaWiki's `Special:UserLogin` (`특수:로그인`) is the only login form, so a captcha, a second factor or any later step needs no code here. A login that needs a captcha (by default after three failures from an address or twenty for an account) uses Cloudflare Turnstile when `TURNSTILE_SITE_KEY` and `TURNSTILE_SECRET_KEY` are both set, and ConfirmEdit's arithmetic captcha otherwise. The captchas for signup and for edits that add external links stay arithmetic. `/login` is kept for old links: Go answers it with a redirect there that keeps `returnto` and `returntoquery`. `LoginForm` (the `AuthChangeFormFields` hook) adds a button for each enabled provider above the password fields and checks "keep me logged in" by default (`$wgRememberMe = 'choose'`); the choice applies to passwords only, as the note next to it says, because the bridge always keeps a social login. Reauthentication (`force=` while logged in) keeps its own buttons. After a login, `PostLoginRedirect` picks the `:/path` route and `BeforePageRedirect` puts it in place of the page MediaWiki would redirect to. A failed social login returns to the form with `error=zeta-login-error-<code>`, a message `LoginFormValidErrorMessages` allows, and keeps `returnto`; `alwaysShowLogin` makes MediaWiki show it to a logged-in user too. A proxy in front must not cache this page or send it back to `/login`.
- Two-factor authentication: OATHAuth's own pages manage it, as the next step of the login form. OATHAuth adds its security key script only to the request that starts that step, so the `AuthChangeFormFields` hook adds it when that page is reloaded; it also hides the selector that OATHAuth hides with a core class (`emptyPortlet`) our skin does not style. A `returnto` of `:/path` is checked wherever it becomes a redirect (`ReturnTo::route` in PHP, `getReturntoHref` in Svelte for `/logout`, `sanitizeReturnto` in Go), because browsers read `/\host` as another site. Social logins do not ask for a second factor; the provider's own applies.
- Login methods (`Special:Preferences` → Login methods; the legacy `/account/login-methods` route remains available): `GET /w/rest.php/social/methods` lists the password state, the linked accounts (`usable` is false when the provider is not enabled), e-mail state, whether the `ZetaLoginMethods` reauthentication is fresh, and the user's last changes. `POST /social/unlink` and `POST /social/password-remove` need the CSRF token; password removal also needs that reauthentication. Unlinking does not, because it gives nobody a new way in and cannot remove the last method. Both lock the user's `user` row, count the methods again inside the transaction, and refuse to leave none (`last_method`). Older rows spell the provider `GitHub` or `Google`, newer ones in lower case; the column's collation ignores case, so PHP must compare it in lower case too. Only a usable link counts: not deleted, and on an enabled provider. One function (`LoginMethods::unusableReason`) decides this for the counts, the page (`reason`: `disabled`), the reauthentication buttons and the bridge. Password removal goes through AuthManager, which also invalidates the user's bot passwords. After a change, other sessions are logged out as `Special:ChangeCredentials` does (`invalidateSessionsForUser`, then the current session is set again with a new id), a `loginmethods` log entry is written and, if the e-mail is confirmed, the user is told by e-mail. The tab is the last one: `GetPreferences` is registered through `HookHandlers`, which runs in extension load order after the handlers given as strings. `PreferencesHooks` opens the tab for `zeta-loginmethods` and `zeta-link` URLs with a script in the page head, because the skin's script runs too late and another tab would show first. From the preferences tab, reauthenticated users can connect an enabled provider. The OAuth state binds the attempt to the initiating user; the callback checks the MediaWiki session without the Go cache and issues a one-use browser-bound token. `POST /social/link` checks the current user, CSRF token and fresh reauthentication before it consumes the token, so when the reauthentication expired during the OAuth flow the page sends the user to reauthenticate and back with the same token, and the connection resumes (within the token's 10 minutes). The link token is bound by its own cookie, `social_link_bind`, because reauthenticating with a social account replaces and clears `social_bind`. Linking enforces provider and ownership constraints under database locks, and invalidates other sessions. The signup page does not connect to an existing account itself: it tells people who already have one to log in to it and connect from this tab, and its login link returns there.
- Data kept from providers: only the numeric account id, so the authorization asks for nothing more (`openid` for Google, no scope for GitHub). Disconnecting an account deletes its `user_social` row.
- Enabled providers: Go serves a provider only when it is registered and has both a client ID and a secret (`providerConfig`); PHP applies the same rule to the same environment variables (`LoginMethods::enabledProviders`), so removing a provider's client ID or secret turns it off on both sides and its links stop counting as a way to log in. Adding a provider means adding it to the Go registry and to `LoginMethods::PROVIDERS`.
- The `loginmethods` log is restricted to the `loginmethods-log` right (administrators) and is not published to recent changes; users see their own entries on the login methods page.

### Write Request

- Frontend: `svelte/src/routes/tool/write-request/**`
- Route: `/api/write-request/*` in `goapp/server/routes.go`
- Handler: `goapp/server/handlers/api/writerequest/writerequest.go`
- Tasks: `goapp/tasks/writerequest/**`

### Common Report

- Frontend: `svelte/src/routes/tool/common-report/**`
- Route: `/api/common-report*` in `goapp/server/routes.go`
- Handler: `goapp/server/handlers/api/commonreport/commonreport.go`
- Models: `goapp/models/common_report.go`, `goapp/models/common_report_item.go`
- Tasks: `goapp/tasks/commonreport/**`

### Forum

- Frontend: `svelte/src/routes/forum/**`
- Routes: `/api/posts*`, `/api/posts/{post}/replies*` in `goapp/server/routes.go`
- Handlers: `goapp/server/handlers/api/post/post.go`, `goapp/server/handlers/api/reply/reply.go`
- Models: `goapp/models/forum_post.go`, `goapp/models/forum_reply.go`

## Asynq task processing

GoApp background tasks use Asynq and Redis. The old custom queue data structures and `Job` interface are not used; there is no Redis migration or compatibility layer.

```text
HTTP server / task handler ---> asynq.Client ---> Redis ---> asynq.Server
Asynq Scheduler -------------> asynq task ----^                |
                                                              v
                                                    Registry -> XxxTask.Execute
```

| Role | Code |
| --- | --- |
| Task implementation | `goapp/tasks/**` |
| Database/configuration/enqueue context | `goapp/app/taskctx/taskctx.go`, `goapp/app/appctx/context.go` |
| Type, timeout, retry, queue, and cron catalog | `goapp/worker/registry/registry.go` |
| Worker lifecycle | `goapp/worker/worker.go` |
| Scheduler lifecycle | `goapp/worker/scheduler/scheduler.go` |
| Inspect, run, and flush CLI | `goapp/cmd/tool/**` |

The server and worker use `asynq.Client` and `asynq.Server` directly. There is no separate queue-client wrapper, request/result adapter, or task-factory package. The registry connects tasks to `ServeMux` and manages static specifications shared by the scheduler and CLI.

### Defining and registering a task

Define each unit of work as an `XxxTask` in `goapp/tasks/<package>`. There are no `Name`, `Run`, or `Timeout` methods and no `job.Result` layer.

```go
type ExampleTask struct{}

func (t *ExampleTask) Execute(
    ctx context.Context,
    taskCtx taskctx.Context,
    payload ExamplePayload,
) (app.H, error)
```

The registry's generic adapter decodes the Asynq JSON payload into its concrete type. For user-facing and non-periodic tasks (`runbox`, `common-report`, etc.), invalid JSON is archived with `asynq.SkipRetry`, and execution errors, panics, and timeouts follow the Asynq retry policy. For replaceable periodic cron tasks (`stat-*`, `runbox-pruner`, `common-report-nanny`, `request-pruner`, `request-matcher`), final failures (retry exhaustion, `asynq.SkipRetry`, or invalid payload) wrap `asynq.RevokeTask` so `ErrorHandler` still logs `"revoked": true` and Asynq deletes the task without archiving it. Note that timeouts, lease expirations, and panics recovered by Asynq outside the handler bypass `Process` / `applyFailurePolicy()` and still archive upon retry exhaustion per Asynq internals. All cron specs also set `asynq.Unique(ttl)` at 2–3× their actual `Cron` schedule without fixed `TaskID`s (`3m` / `15m` / `30m` / `2h` / `48h`), and the scheduler logs `asynq.ErrDuplicateTask` at info level. Because `RevokeTask` resolves through `Done()` (releasing the Unique lock) whereas `Archive()` on timeout/lease expiration/panic does not release the lock early, subsequent cron ticks within that `UniqueTTL` window are skipped as duplicates until the TTL expires (e.g., `stat-gsc-inspect` `15m` skips up to 2 ticks; `request-pruner` `48h` skips the next day's run). The returned `app.H` is not stored for asynchronous execution; it is used only as output for direct `tool` execution.

To add a task:

1. Implement `XxxTask`, its payload, and `Execute` in `goapp/tasks/<package>`.
2. Register its type, timeout, queue, retry policy, and cron schedule.
3. If external code must enqueue it, define `asynq.NewTask` and its options in a package helper.
4. Ensure idempotency with database claims, unique constraints, upserts, or similar mechanisms.
5. Run `go test ./...` and `go vet ./...`.

Task type strings and JSON payloads are protocols between deployed versions, so maintain compatibility with tasks enqueued by earlier versions.

### Enqueueing and status

Application enqueue helpers use the official Asynq API and options directly.

```go
task := asynq.NewTask(taskType, payload)
info, err := taskCtx.EnqueueTask(ctx, task,
    asynq.Queue("default"),
    asynq.MaxRetry(3),
    asynq.Timeout(5*time.Minute),
)
```

The default retry count is 3. `common-report` uses `asynq.Unique(30*time.Minute)` and treats `asynq.ErrDuplicateTask` as a request that has already been handled.

```text
scheduled -> pending -> active -> completed
                         |
                         +-> retry -> pending
                         +-> archived
```

Delivery is at least once, so every handler must tolerate duplicate and concurrent execution.

### Worker concurrency and shutdown

One `asynq.Server` in each worker process consumes all queues.

- `Concurrency: 1` means each worker process runs only one task at a time, regardless of queue.
- `default` and `runbox` each have a weight of 1, so they are selected equally when both have pending tasks.
- Increasing worker replicas increases total concurrency by the same factor.

On SIGINT, SIGTERM or SIGQUIT (the stop signal the image inherits from php-fpm), active handlers are drained for up to 30 seconds.

### Registered tasks

| Task type | Timeout | Retry | Schedule | Queue / trigger |
| --- | ---: | ---: | --- | --- |
| `common-report` | 5 min | 3 | - | API and nanny, unique for 30 min |
| `common-report-nanny` | 1 min | 3 | `0 * * * *` | `default` |
| `inspire` | 5 sec | 3 | - | Manual |
| `ping-db` | 10 sec | 3 | - | Manual |
| `ping-redis` | 5 sec | 3 | - | Manual |
| `request-matcher` | 5 min | 3 | `15 * * * *` | `default` |
| `request-pruner` | 5 min | 3 | `0 0 * * *` | `default` |
| `runbox` | 2 min | 0 | - | `runbox`, API |
| `runbox-pruner` | 1 min | 3 | `* * * * *` | `default`, every minute |
| `stat-adsense-payments` | 2 min | 3 | `25 */6 * * *` | `default`, amounts AdSense has paid; does nothing when bob has no AdSense credentials |
| `stat-exchange-rates` | 2 min | 3 | `45 */6 * * *` | `default`, USD to KRW on the 23rd of each month (or the last rate before it) from [Frankfurter](https://frankfurter.dev), for `/api/stat/money/monthly`; does nothing without AdSense payments in USD |
| `stat-gcp-costs` | 2 min | 3 | `35 */6 * * *` | `default`, Google Cloud cost per invoice month; does nothing when bob has no billing export |
| `stat-{cf,ga,gsc,k8s,mw}-{daily,hourly}` | 5 min | 3 | `5 * * * *` | `default` |
| `stat-cf-monthly` | 5 min | 3 | `15 3,9,15,21 * * *` | `default`, refreshes the current and previous UTC months and repairs gaps of the last 12 months |
| `stat-ga-monthly` | 5 min | 3 | `15 */6 * * *` | `default`, refreshes the current and previous Seoul months and repairs gaps since January 2024 |
| `stat-cf-crawler` | 5 min | 3 | `5 * * * *` | `default`, Cloudflare-verified search crawler responses of the last 48 hours (30 days when the table is empty) |
| `stat-k8s-10m` | 5 min | 3 | `1-59/10 * * * *` | `default`, fills missing 10-minute slots of the last 48 hours |

`/api/stat/k8s/*` does not read what the `stat-k8s-*` tasks store. It reads the series that bob stores (`/stats/series`) and passes every one of them on, so a metric that bob starts to collect needs no change here until a chart uses it; a monthly chart also needs a rule in `k8sMonthRules`. A time without a measurement is `null`. When bob does not serve `/stats/` or its database is down the API fails without being cached; only with `DEV_MODE` does a bob without `/stats/` (404) give empty charts. The tasks still run for now, so that the previous release has its data.

The `daily` statistics tasks also run at 5 minutes past every hour; each task determines the collection time range internally.

`/api/stat/money/monthly` estimates won amounts. Income is each month's USD payments, less a $5 wire fee per payment day, at 1% below the month's stored rate (the bank buys dollars below the market rate). Expense is the KRW cost plus 10% VAT. Other currencies are left out. Net is income less expense of the same calendar month, so AdSense earnings count in the month they are paid, not earned.

### Metric periods and monthly totals

The Hourly, Daily and Monthly tabs of `/tool/metric` give each metric one definition; only the period changes. The rules below hold for `/api/stat/*`.

**Unique counts.** `uniq_uniques` (Cloudflare) and `active_users` (GA4) in a month are the provider's count for the whole calendar month, stored in `stat_cf_monthly` and `stat_ga_monthly`. Unique counts of shorter periods overlap, so they are never summed, averaged or interpolated: a month without a provider value is `null`.

**Totals.** Cloudflare monthly request and byte totals come from the same provider query as the unique count, and all of them are used together or not at all, so that a ratio never mixes a provider total with a daily sum. Without a provider row, the sum of the stored days is served with its number of days. GA4 users, sessions and views always come from the monthly report, since sessions that cross midnight make the daily sum differ. Nothing is extrapolated to the missing days.

**Period fields.**

| Field | Meaning |
| --- | --- |
| `partial[i]` | The slot is still open in the source's calendar. Hourly slots are UTC. Days and months are UTC for Cloudflare, Kubernetes and MediaWiki, Asia/Seoul for GA4, and America/Los_Angeles for Search Console and the money totals. The 10-minute Kubernetes slots carry no flag, since each covers a full trailing window. |
| `observed_days[metric][i]` | The value covers only this many days: fewer than the month has, or fewer than have started in an open month. `0` or a missing metric means that there is nothing to note. Search Console data arrives days late, so its open month is not flagged. |
| `null` | Nothing was measured. A measured zero is `0`. |
| `prev_values[metric]` | MediaWiki only: the value of the slot before the first one, for the first slot's change. |

The two flags are independent. The page does not tell them apart: a value with either flag is provisional, drawn at 40% opacity in the chart and 60% in the headline, with no text or legend. For running totals such as Pages, only the change (bar and signed number) is provisional; the total line and value stay opaque, and the bar goes from 30% to 15%. The headline takes the latest slot with neither, and falls back to a provisional one. Current-state metrics, such as page counts and storage, show the latest value instead. The daily average in the tooltip appears only on closed months with every day.

Cloudflare and GA4 slots are joined by label for `GA / CF Views`. The ratio stays open until both calendars have closed the slot, and is empty when the Cloudflare side misses days.

**Titles.** The tab names the period, so titles leave it out. A unit that is part of the measurement stays, as in `PHP Requests / h`. The Hourly tab reads Kubernetes metrics every 10 minutes: counts, ratios, p95 and connection peaks cover the trailing hour (`increase(...[1h])`), so neighboring points overlap and must not be added up, while PHP requests are the last 10 minutes scaled to an hour. The tooltip on each title says which.

**Matching days.** A monthly ratio needs both sides on the same dates, not just the same number of days. For counters that are only shown as a ratio (`k8sRatioPairs`), a day counts only if both have it. Where the whole is also shown by itself (`sum_cachedRequests` and `sum_cachedBytes` summed from days, and `origin_shed` within `origin_5xx`), the whole keeps every day and the part is `null` for a month whose dates differ (`omitUnmatchedMonths`). The page then shows undivided 5xx instead of splitting off 503.

**Search crawlers.** The table stores only the crawlers that made requests, so a failed collection looks like a day without requests. A date counts as observed if any crawler has a row on it, and the count applies to every crawler of the month. A date with only some hours still counts as a day. For the Search Console position, a day without impressions has no position and is not counted as missing.

**Snapshots.** A stored month counts as final only if `through_date` is its last day and `fetched_at` is after it ended in the provider's calendar (`MonthCovered`). A snapshot taken on the last day is still incomplete. `fetched_at` is the time before the request was sent. An upsert is applied only if its `(through_date, fetched_at)` is not older than the stored one, and downward corrections are accepted. MariaDB evaluates the assignments from left to right, so `MonthlyConflict` keeps those two columns last. An empty response or an error leaves the stored row as it is.

**Schedule.** Cron runs in Asia/Seoul. A Cloudflare month closes at 09:00 Seoul time and a GA4 month at 00:00, so the two tasks run at different hours, each four times a day, and both store the closed month about 15 minutes later. Until then the closed month's unique count is `null`. Cloudflare months are requested one by one, so that one failure does not lose the others. The GA4 task looks for gaps only in its first run of a Seoul day, because GA4 leaves out months without activity and they would be requested every time. The property reports in Seoul time; `GAZone` falls back to a fixed UTC+9 if the time zone data is missing.

**Backfill.** Both tasks take `since` and `until` together, as inclusive months: `{"since":"2026-01","until":"2026-12"}`. bob's `/cloudflare/analytics` and `/ga/report` take the same months with `interval=month`. When deploying to an environment for the first time, deploy bob first, run the migrations before the new handlers, and run both backfills. Then compare the months, coverage and totals with the provider. Cloudflare keeps about 365 days, so older months cannot be fetched again.

### Operations CLI

```bash
cd /app/goapp
go run ./cmd/tool tasks
go run ./cmd/tool tasks --watch
go run ./cmd/tool flush active
go run ./cmd/tool flush pending
go run ./cmd/tool flush scheduled
go run ./cmd/tool flush retry
go run ./cmd/tool flush all
go run ./cmd/tool archived
go run ./cmd/tool archived --apply
go run ./cmd/tool scheduler-entries
```

`flush active` sends cancellation to active tasks. `flush pending`, `flush scheduled`, and `flush retry` archive tasks only in the named state; `flush all` handles all four states and never deletes archived tasks. `archived` defaults to dry-run, restricts `--types` strictly to subsets of `DefaultRevocableTypes` (rejecting protected tasks such as `runbox` and `common-report`), and `--apply` deletes allowlisted archived tasks after collecting all pages and re-checking task state/type via `GetTaskInfo`. Because `GetTaskInfo` and `DeleteTask` are separate non-atomic Redis operations in Asynq v0.26.0 (and `DeleteTask` also deletes `pending`/`scheduled`/`retry` states), do not run `tool archived --apply` concurrently with manual archive retries or re-runs. Do not modify Asynq Redis keys directly in application code; use `asynq.Inspector` or an official tool.

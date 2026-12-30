# Public page performance

**Proposed direction.** Send readable public content in the first HTML response. Keep JavaScript off the path to reading it. Start with the first page of the forum and measure each change independently. This document describes a target and an experiment. Production behavior is documented in [Frontend](front.md) and [CDN cache](cdn.md).

## Where the work happens

| Request | Today | Target |
| --- | --- | --- |
| Main app public read | Go serves the SPA entry point. SvelteKit loads the route and fetches the content. | The edge serves public HTML on a hit. Go serves a snapshot or renders on a miss. |
| Anonymous wiki read | MediaWiki supplies HTML with CDN caching and dependency purges. | Keep this path. Measure misses and browser work before adding another cache. |
| Personalized reads and writes | Authenticated handlers check permissions. | Keep authorization at the server. Fetch private controls separately and bypass shared caches for private responses. |
| Editing and tools | Interactive applications load their own code. | Load Svelte components on demand. Retain application routing where it helps complex workflows. |

A visitor should be able to read and follow links with scripts disabled. Use native navigation across server-rendered routes and mount Svelte only where interaction requires it. Give each region one renderer so startup never replaces a second copy of the same markup. Retire the main SPA fallback only after all its routes have owners and measurements support the change.

## First experiment — anonymous GET /forum

1. Pin a production build and a database fixture with at least two pages, Korean titles, long titles, escaped characters and replies. Use the deployed preload behavior as the control if [PR #627](https://github.com/zetaoss/zengine/pull/627) has landed. Record the SHA. A faster navbar can improve FCP while the list still arrives late.
2. Behind a reversible switch, handle only the canonical, query-free, anonymous forum list ahead of the [SPA fallback](../goapp/server/runtime/prod/root_handler.go). Preserve GET and HEAD semantics. Keep other routes, queries and signed-in visits on their existing path. Apply the same eligibility rules in development and production.
3. Extract the list query from the [post handler](../goapp/server/handlers/api/post/post.go) into a service shared with the API. Render escaped HTML with the same ordering, page size, reply counts, links and pagination. Preserve the site navigation, theme and request policy. Use ordinary links to enter the experiment from the SPA and test back/forward navigation.
4. Start with shared caching disabled. Render the list once, with no initial posts fetch or full-page hydration. Compare against the [current list](../svelte/src/routes/forum/components/ForumPostList.svelte). Measure origin cost before adding snapshots. Turning the switch off must restore the SPA without a data migration.

### How to decide

Run at least 20 interleaved cold-browser loads per variant at the same mobile viewport, CPU setting, 200 ms RTT and 5 Mbps downstream. Keep assets, fonts, fixture and ad settings equal. First isolate rendering without ads, then repeat with representative ads. Separate origin, edge miss and edge hit results. Record the actual LCP element and when the first visible post title paints using a filmstrip.

| Proposed gate | Evidence |
| --- | --- |
| Content arrives sooner | p75 first visible title and p75 LCP each improve by at least 25% over the same control. |
| Reading works immediately | HTML contains the expected list and working links without JS. Zero client requests are required for list data. |
| Layout stays stable | p75 CLS at most 0.1. Check narrow mobile and desktop layouts. |
| Costs remain visible | Report p75 TTFB and FCP, compressed JS bytes, main-thread time, DB queries, CPU per request and p95 origin latency at equal concurrency. Investigate regressions before expansion. |
| Correctness holds | Compare status, HTML escaping, navigation, login transitions, policy variants and error behavior. No private data crosses sessions. |

Attach raw runs, configuration and traces to the experiment. Treat these thresholds as proposed acceptance criteria. If the list paints earlier but LCP stays flat, identify the limiting asset before expanding. Verify field p75 LCP, CLS and INP by route and device during a limited rollout. Revert on privacy or functional regressions.

## Add caching in a separate experiment

Use measurements to choose the next layer. For hot public lists, publish a versioned HTML snapshot after committed changes. Coalesce concurrent rebuilds, reject older generations and fall back to live rendering on a cold miss. Reuse the [existing queue and disposable cache roles](redis.md) if sharing across replicas is needed.

- Allowlist public GET/HEAD variants only. Bypass sessions, authorization, unknown variants, errors, private responses and responses setting cookies. Exclude user data, tokens and privileged controls from snapshots.
- The [Go injector](../goapp/server/runtime/common/injector.go) derives policy from X-Policy. Apply policy after reading a neutral origin snapshot. Before enabling edge HTML caching, key on the trusted normalized policy at the edge or bypass caching. Test both policy orders and anonymous versus authenticated visits at the same URL.
- Invalidate affected lists on post and reply changes, including counts and pagination. Publish the new generation before purging ordinary stale entries. For deletion or visibility restrictions, suppress stale delivery immediately across all layers. Keep shared caching disabled for content where that guarantee cannot be met.
- Set a freshness budget per route, bound retries and track snapshot age, purge failures, hit ratio and stale responses. Test worker outage, out-of-order updates, cache eviction and rollback. Purge cached variants when reverting.

## Expansion order

1. **Home.** Combine public cards without waiting for the slowest upstream on every read. Refresh recent wiki pages independently. Render escaped comment text immediately and defer link existence checks. Keep account controls private.
2. **Forum detail and onelines.** Validate edits, moderation and deletion before edge caching. Load editors on interaction.
3. **Wiki.** Profile the existing skin and CDN hit rate. Preserve MediaWiki ownership of permissions, parser output, template dependencies and purges. Consider additional rendering infrastructure only for a measured bottleneck.

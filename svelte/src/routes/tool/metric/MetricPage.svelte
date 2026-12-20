<svelte:options runes={true} />

<script lang="ts">
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'
  import ZTabs from '#lib/ui/ZTabs.svelte'
  import ZToggle from '#shared/ui/ZToggle.svelte'
  import httpy from '#shared/utils/httpy.ts'

  import LineChart from './LineChart.svelte'

  type MetricKey = 'uniq_uniques' | 'sum_requests' | 'sum_pageViews' | 'sum_bytes' | 'sum_cachedBytes' | 'sum_cachedRequests'
  type MapMetricKey = 'sum_ipClassMap'
  type GaMetricKey = 'active_users' | 'screen_page_views' | 'sessions'
  type ChartUnit = 'count' | 'bytes' | 'cores' | 'percent' | 'rank'

  interface AnalyticsResp {
    timeslots: string[]
    uniq_uniques: Array<unknown>
    sum_requests: Array<unknown>
    sum_pageViews: Array<unknown>
    sum_bytes: Array<unknown>
    sum_cachedBytes: Array<unknown>
    sum_cachedRequests: Array<unknown>
    sum_ipClassMap: Array<unknown>
  }

  interface GaResp {
    timeslots: string[]
    active_users: Array<unknown>
    screen_page_views: Array<unknown>
    sessions: Array<unknown>
  }

  type GscMetricKey = 'clicks' | 'impressions' | 'ctr' | 'position'
  interface GscResp {
    timeslots: string[]
    clicks: Array<unknown>
    impressions: Array<unknown>
    ctr: Array<unknown>
    position: Array<unknown>
  }

  type MwMetricKey =
    | 'pages'
    | 'articles'
    | 'edits'
    | 'images'
    | 'users'
    | 'activeusers'
    | 'admins'
    | 'jobs'
    | 'main_pages'
    | 'main_lt300'
    | 'main_lt600'
  interface MwStatisticsResp {
    timeslots: string[]
    pages: Array<unknown>
    articles: Array<unknown>
    edits: Array<unknown>
    images: Array<unknown>
    users: Array<unknown>
    activeusers: Array<unknown>
    admins: Array<unknown>
    jobs: Array<unknown>
    main_pages: Array<unknown>
    main_lt300: Array<unknown>
    main_lt600: Array<unknown>
  }

  const PHP_KINDS = [
    { kind: 'index_get', label: 'index.php GET', color: '#338ced' },
    { kind: 'api_get', label: 'API GET', color: '#e76624' },
    { kind: 'edit', label: 'Edit', color: '#00a888' },
    { kind: 'api_post', label: 'API POST (not edit)', color: '#d28e05' },
    { kind: 'other', label: 'Other', color: '#e24d8b' },
  ] as const
  type PhpKind = (typeof PHP_KINDS)[number]['kind']
  type PhpMetricKey = `php_cpu_${PhpKind | 'actual'}` | `php_requests_${PhpKind}`

  type K8sMetricKey =
    | 'node_cpu_usage'
    | 'node_cpu_allocatable'
    | 'node_memory_usage'
    | 'node_memory_allocatable'
    | 'pod_cpu_usage'
    | 'pod_memory_usage'
    | 'pvc_storage_usage'
    | 'pvc_storage_capacity'
    | 'pod_count'
    | 'origin_requests'
    | 'origin_5xx'
    | 'origin_p95_ms'
    | 'origin_rejected'
    | 'origin_shed'
    | 'cache_hits'
    | 'cache_misses'
    | 'backend_requests'
    | 'backend_errors'
    | 'backend_p95_ms'
    | 'anon_requests'
    | 'anon_backend_requests'
    | 'anon_shed'
    | 'anon_conn_peak'
    | 'crawler_conn_peak'
    | 'crawler_requests'
    | 'crawler_shed'
    | 'anon_conn_limit'
    | 'crawler_conn_limit'
    | 'docker_system_size'
    | 'redis_persist_memory_used'
    | 'redis_persist_memory_max'
    | 'redis_volatile_memory_used'
    | 'redis_volatile_memory_max'
    | 'redis_volatile_evicted_keys'
    | 'redis_volatile_hits'
    | 'redis_volatile_misses'
    | PhpMetricKey

  interface K8sResp {
    timeslots: string[]
    node_cpu_usage: Array<unknown>
    node_cpu_allocatable: Array<unknown>
    node_memory_usage: Array<unknown>
    node_memory_allocatable: Array<unknown>
    pod_cpu_usage: Array<unknown>
    pod_memory_usage: Array<unknown>
    pvc_storage_usage: Array<unknown>
    pvc_storage_capacity: Array<unknown>
    pod_count: Array<unknown>
    origin_requests: Array<unknown>
    origin_5xx: Array<unknown>
    origin_p95_ms: Array<unknown>
    origin_rejected: Array<unknown>
    origin_shed: Array<unknown>
    cache_hits: Array<unknown>
    cache_misses: Array<unknown>
    backend_requests: Array<unknown>
    backend_errors: Array<unknown>
    backend_p95_ms: Array<unknown>
    anon_requests: Array<unknown>
    anon_backend_requests: Array<unknown>
    anon_shed: Array<unknown>
    zengine_generation: Array<unknown>
    varnish_generation: Array<unknown>
    anon_conn_peak: Array<unknown>
    crawler_conn_peak: Array<unknown>
    crawler_requests: Array<unknown>
    crawler_shed: Array<unknown>
    anon_conn_limit: Array<unknown>
    crawler_conn_limit: Array<unknown>
    docker_system_size: Array<unknown>
    redis_persist_memory_used: Array<unknown>
    redis_persist_memory_max: Array<unknown>
    redis_volatile_memory_used: Array<unknown>
    redis_volatile_memory_max: Array<unknown>
    redis_volatile_evicted_keys: Array<unknown>
    redis_volatile_hits: Array<unknown>
    redis_volatile_misses: Array<unknown>
    php_cpu_index_get: Array<unknown>
    php_cpu_api_get: Array<unknown>
    php_cpu_edit: Array<unknown>
    php_cpu_api_post: Array<unknown>
    php_cpu_other: Array<unknown>
    php_cpu_actual: Array<unknown>
    php_requests_index_get: Array<unknown>
    php_requests_api_get: Array<unknown>
    php_requests_edit: Array<unknown>
    php_requests_api_post: Array<unknown>
    php_requests_other: Array<unknown>
  }

  interface GscIndexResp {
    timeslots: string[]
    inspected: Array<unknown>
    indexed_ratio: Array<unknown>
    crawled_not_indexed_ratio: Array<unknown>
    discovered_not_indexed_ratio: Array<unknown>
    sitemap_submitted: Array<unknown>
    sitemap_errors: Array<unknown>
    sitemap_last_downloaded: string | null
  }

  type GscIndexKey = Exclude<keyof GscIndexResp, 'timeslots' | 'sitemap_last_downloaded'>

  // Per bot: <bot>_requests, <bot>_refused_ratio, <bot>_not_found_ratio, <bot>_error_ratio.
  interface CrawlerResp {
    timeslots: string[]
    bots: string[]
    series: Record<string, Array<unknown>>
  }

  const EMPTY_CRAWLERS: CrawlerResp = { timeslots: [], bots: [], series: {} }

  const CRAWLER_NAMES: Record<string, string> = {
    google: 'Google',
    bing: 'Bing',
    naver: 'Naver (Yeti)',
    yandex: 'Yandex',
    apple: 'Apple',
    other: 'Other Search',
  }

  const EMPTY_GSC_INDEX: GscIndexResp = {
    timeslots: [],
    inspected: [],
    indexed_ratio: [],
    crawled_not_indexed_ratio: [],
    discovered_not_indexed_ratio: [],
    sitemap_submitted: [],
    sitemap_errors: [],
    sitemap_last_downloaded: null,
  }

  interface RowDef {
    key: string
    label: string
    value: number | null
    secondaryValue?: number | null
    unit: ChartUnit
    series: Array<{ label: string; color?: string; area?: boolean; layer?: 'main' | 'sub'; values: Array<number | null> }>
    diffValues?: Array<number | null>
    stacked?: boolean
    summary?: RowDef['series']
    notes?: Array<string | null>
  }

  const EMPTY: AnalyticsResp = {
    timeslots: [],
    uniq_uniques: [],
    sum_requests: [],
    sum_pageViews: [],
    sum_bytes: [],
    sum_cachedBytes: [],
    sum_cachedRequests: [],
    sum_ipClassMap: [],
  }
  const EMPTY_GA: GaResp = {
    timeslots: [],
    active_users: [],
    screen_page_views: [],
    sessions: [],
  }
  const EMPTY_GSC: GscResp = {
    timeslots: [],
    clicks: [],
    impressions: [],
    ctr: [],
    position: [],
  }
  const EMPTY_MW: MwStatisticsResp = {
    timeslots: [],
    pages: [],
    articles: [],
    edits: [],
    images: [],
    users: [],
    activeusers: [],
    admins: [],
    jobs: [],
    main_pages: [],
    main_lt300: [],
    main_lt600: [],
  }
  const EMPTY_K8S: K8sResp = {
    timeslots: [],
    node_cpu_usage: [],
    node_cpu_allocatable: [],
    node_memory_usage: [],
    node_memory_allocatable: [],
    pod_cpu_usage: [],
    pod_memory_usage: [],
    pvc_storage_usage: [],
    pvc_storage_capacity: [],
    pod_count: [],
    origin_requests: [],
    origin_5xx: [],
    origin_p95_ms: [],
    origin_rejected: [],
    origin_shed: [],
    cache_hits: [],
    cache_misses: [],
    backend_requests: [],
    backend_errors: [],
    backend_p95_ms: [],
    anon_requests: [],
    anon_backend_requests: [],
    anon_shed: [],
    zengine_generation: [],
    varnish_generation: [],
    anon_conn_peak: [],
    crawler_conn_peak: [],
    crawler_requests: [],
    crawler_shed: [],
    anon_conn_limit: [],
    crawler_conn_limit: [],
    docker_system_size: [],
    redis_persist_memory_used: [],
    redis_persist_memory_max: [],
    redis_volatile_memory_used: [],
    redis_volatile_memory_max: [],
    redis_volatile_evicted_keys: [],
    redis_volatile_hits: [],
    redis_volatile_misses: [],
    php_cpu_index_get: [],
    php_cpu_api_get: [],
    php_cpu_edit: [],
    php_cpu_api_post: [],
    php_cpu_other: [],
    php_cpu_actual: [],
    php_requests_index_get: [],
    php_requests_api_get: [],
    php_requests_edit: [],
    php_requests_api_post: [],
    php_requests_other: [],
  }
  const DEFAULT_LINE_COLOR = '#0891b2'
  const SUB_LINE_COLOR = 'var(--color-a-gray-300)'
  const PHP_MEASURED_MIN_PERCENT = 70
  const PHP_ACTUAL_COLOR = '#7d7d7d'

  let loading = $state(true)
  let failed = $state<string | null>(null)

  function parseRange(value: string | undefined) {
    const r = value ?? ''
    return r === '240d' ? r : '48h'
  }

  let range = $derived.by<'48h' | '240d'>(() => parseRange(page.params.range))

  let observedRouteRange: string | null = null

  let valueMode = $state<'compact' | 'exact'>('compact')
  let diffModeByKey = $state<Record<string, boolean>>({})
  let showChanges = $state(true)
  // The hovered slot, shared by the charts as its label: k8s has 10-minute slots on the 48h tab, the others hourly.
  let syncedHoverLabel = $state<string | null>(null)
  let gscHoverIndex = $state<number | null>(null)
  let gscIndexData = $state<GscIndexResp>(EMPTY_GSC_INDEX)
  let crawlerData = $state<CrawlerResp>(EMPTY_CRAWLERS)
  let data = $state<AnalyticsResp>(EMPTY)
  let gaData = $state<GaResp>(EMPTY_GA)
  let gscData = $state<GscResp>(EMPTY_GSC)
  let mwData = $state<MwStatisticsResp>(EMPTY_MW)
  let k8sData = $state<K8sResp>(EMPTY_K8S)
  let fetchVersion = 0

  const rangeTabs = $derived.by(() => [
    { value: '48h', label: '48 Hours', href: resolve('/tool/metric/[range]', { range: '48h' }) },
    { value: '240d', label: '240 Days', href: resolve('/tool/metric/[range]', { range: '240d' }) },
  ])

  const labels = $derived.by(() => (range === '48h' ? data.timeslots : data.timeslots.map((v) => normalizeDateKey(v))))
  const labelsGa = $derived.by(() => (range === '48h' ? gaData.timeslots : gaData.timeslots.map((v) => normalizeDateKey(v))))
  const rows = $derived.by<RowDef[]>(() => buildRows(data))
  const gaRows = $derived.by<RowDef[]>(() => buildGaRows(gaData, data))
  const labelsGsc = $derived.by(() => (range === '48h' ? gscData.timeslots : gscData.timeslots.map((v) => normalizeDateKey(v))))
  const gscRows = $derived.by<RowDef[]>(() => buildGscRows(gscData))
  const gscSharesTimeAxis = $derived.by(() => sameLabels(labelsGsc, labels))
  const labelsGscIndex = $derived.by(() =>
    range === '48h' ? gscIndexData.timeslots : gscIndexData.timeslots.map((v) => normalizeDateKey(v)),
  )
  const gscIndexRows = $derived.by<RowDef[]>(() => buildGscIndexRows(gscIndexData))
  const labelsCrawlers = $derived.by(() =>
    range === '48h' ? crawlerData.timeslots : crawlerData.timeslots.map((v) => normalizeDateKey(v)),
  )
  const crawlerRows = $derived.by<RowDef[]>(() => buildCrawlerRows(crawlerData))
  const labelsMw = $derived.by(() => (range === '48h' ? mwData.timeslots : mwData.timeslots.map((v) => normalizeDateKey(v))))
  const mwRows = $derived.by<RowDef[]>(() => buildMwRows(mwData))
  const labelsK8s = $derived.by(() => (range === '48h' ? k8sData.timeslots : k8sData.timeslots.map((v) => normalizeDateKey(v))))
  const k8sRows = $derived.by<RowDef[]>(() => buildK8sRows(k8sData))
  const changes = $derived.by(() => buildChanges(k8sData, labelsK8s, range === '48h'))
  const ingressRows = $derived.by<RowDef[]>(() => buildIngressRows(k8sData, range === '48h'))
  const varnishRows = $derived.by<RowDef[]>(() => buildVarnishRows(k8sData, range === '48h'))
  const redisRows = $derived.by<RowDef[]>(() => buildRedisRows(k8sData, range === '48h'))
  const visibleTimeslots = $derived.by(() => {
    if (data.timeslots.length > 0) return data.timeslots
    if (gaData.timeslots.length > 0) return gaData.timeslots
    if (gscData.timeslots.length > 0) return gscData.timeslots
    if (k8sData.timeslots.length > 0) return k8sData.timeslots
    return mwData.timeslots
  })

  async function fetchData(selectedRange: '48h' | '240d') {
    const version = ++fetchVersion
    void fetchGscIndex(selectedRange, version)
    void fetchCrawlers(selectedRange, version)
    loading = true
    failed = null

    if (selectedRange === '48h') {
      const [[cfResp, cfErr], [gaResp, gaErr], [gscResp, gscErr], [mwResp, mwErr], [k8sResp, k8sErr]] = await Promise.all([
        httpy.get<AnalyticsResp>('/api/stat/cf-analytics/hourly'),
        httpy.get<GaResp>('/api/stat/ga/hourly'),
        httpy.get<GscResp>('/api/stat/gsc/hourly'),
        httpy.get<MwStatisticsResp>('/api/stat/mw-statistics/hourly'),
        httpy.get<K8sResp>('/api/stat/k8s/10m'),
      ])
      if (version !== fetchVersion) return
      if (cfErr) {
        failed = cfErr.message
        loading = false
        return
      }
      if (mwErr) {
        failed = mwErr.message
        loading = false
        return
      }
      if (gscErr) {
        failed = gscErr.message
        loading = false
        return
      }
      if (gaErr) {
        failed = gaErr.message
        loading = false
        return
      }
      if (k8sErr) {
        failed = k8sErr.message
        loading = false
        return
      }
      data = normalizeResp(cfResp)
      gaData = normalizeGaResp(gaResp)
      gscData = normalizeGscResp(gscResp)
      mwData = normalizeMwResp(mwResp)
      k8sData = normalizeK8sResp(k8sResp)
      loading = false
      return
    }

    const days = 240
    const [[cfResp, cfErr], [gaResp, gaErr], [gscResp, gscErr], [mwResp, mwErr], [k8sResp, k8sErr]] = await Promise.all([
      httpy.get<AnalyticsResp>(`/api/stat/cf-analytics/daily/${days}`),
      httpy.get<GaResp>(`/api/stat/ga/daily/${days}`),
      httpy.get<GscResp>(`/api/stat/gsc/daily/${days}`),
      httpy.get<MwStatisticsResp>(`/api/stat/mw-statistics/daily/${days}`),
      httpy.get<K8sResp>(`/api/stat/k8s/daily/${days}`),
    ])
    if (version !== fetchVersion) return

    if (cfErr) {
      failed = cfErr.message
      loading = false
      return
    }
    if (mwErr) {
      failed = mwErr.message
      loading = false
      return
    }
    if (gscErr) {
      failed = gscErr.message
      loading = false
      return
    }
    if (gaErr) {
      failed = gaErr.message
      loading = false
      return
    }
    if (k8sErr) {
      failed = k8sErr.message
      loading = false
      return
    }

    data = normalizeResp(cfResp)
    gaData = normalizeGaResp(gaResp)
    gscData = normalizeGscResp(gscResp)
    mwData = normalizeMwResp(mwResp)
    k8sData = normalizeK8sResp(k8sResp)
    loading = false
  }

  // On the 48h tab the ratios cover the 24 hours ending with each hour (an hour has only about 8
  // inspections). It loads on its own so a failure leaves the section empty instead of failing the page.
  async function fetchGscIndex(selectedRange: '48h' | '240d', version: number) {
    const [resp, err] = await httpy.get<GscIndexResp>(selectedRange === '48h' ? '/api/stat/gsc/index/hourly' : '/api/stat/gsc/index/240')
    if (version !== fetchVersion) return
    gscIndexData = err ? EMPTY_GSC_INDEX : normalizeGscIndexResp(resp)
  }

  // Cloudflare-verified search crawlers. Loads on its own like the Search Index section.
  async function fetchCrawlers(selectedRange: '48h' | '240d', version: number) {
    const [resp, err] = await httpy.get<Record<string, unknown>>(
      selectedRange === '48h' ? '/api/stat/cf-crawlers/hourly' : '/api/stat/cf-crawlers/daily/240',
    )
    if (version !== fetchVersion) return
    crawlerData = err ? EMPTY_CRAWLERS : normalizeCrawlerResp(resp)
  }

  function normalizeCrawlerResp(input: Record<string, unknown> | null): CrawlerResp {
    if (!input) return EMPTY_CRAWLERS
    const arr = (v: unknown) => (Array.isArray(v) ? v : [])
    const bots = arr(input.bots).map((v) => String(v))
    const series: Record<string, Array<unknown>> = {}
    for (const bot of bots) {
      for (const name of ['requests', 'refused_ratio', 'not_found_ratio', 'error_ratio']) {
        series[`${bot}_${name}`] = arr(input[`${bot}_${name}`])
      }
    }
    return { timeslots: arr(input.timeslots).map((v) => String(v)), bots, series }
  }

  // Two rows per crawler that sent requests in the range: requests, and the shares refused
  // (403, 429), not found (404) and failed (5xx, including Varnish's 503 over the backend cap).
  function buildCrawlerRows(resp: CrawlerResp): RowDef[] {
    const of = (key: string) => (resp.series[key] ?? []).map((v) => toNumber(v))
    const rows: RowDef[] = []
    for (const bot of resp.bots) {
      const requests = of(`${bot}_requests`)
      if (!requests.some((v) => v !== null && v > 0)) continue
      const name = CRAWLER_NAMES[bot] ?? bot
      const refused = of(`${bot}_refused_ratio`)
      rows.push({
        key: `crawler-${bot}-requests`,
        label: `${name} Requests`,
        value: lastOf(requests),
        unit: 'count',
        series: [{ label: 'Requests', values: requests }],
      })
      rows.push({
        key: `crawler-${bot}-ratios`,
        label: `${name} 403·429 / 404 / 5xx`,
        value: lastOf(refused),
        unit: 'percent',
        series: [
          { label: '403·429', area: false, values: refused },
          { label: '404', color: SUB_LINE_COLOR, area: false, values: of(`${bot}_not_found_ratio`) },
          { label: '5xx', color: '#dc2626', area: false, values: of(`${bot}_error_ratio`) },
        ],
      })
    }
    return rows
  }

  function normalizeGscIndexResp(input: GscIndexResp | null): GscIndexResp {
    if (!input) return EMPTY_GSC_INDEX
    const arr = (v: unknown) => (Array.isArray(v) ? v : [])
    return {
      timeslots: arr(input.timeslots).map((v) => String(v)),
      inspected: arr(input.inspected),
      indexed_ratio: arr(input.indexed_ratio),
      crawled_not_indexed_ratio: arr(input.crawled_not_indexed_ratio),
      discovered_not_indexed_ratio: arr(input.discovered_not_indexed_ratio),
      sitemap_submitted: arr(input.sitemap_submitted),
      sitemap_errors: arr(input.sitemap_errors),
      sitemap_last_downloaded: typeof input.sitemap_last_downloaded === 'string' ? input.sitemap_last_downloaded : null,
    }
  }

  function buildGscIndexRows(resp: GscIndexResp): RowDef[] {
    const of = (key: GscIndexKey) => resp[key].map((v) => toNumber(v))
    const row = (key: GscIndexKey, label: string, unit: ChartUnit): RowDef => {
      const values = of(key)
      return { key: `gsc-index-${key}`, label, value: lastOf(values), unit, series: [{ label, values }] }
    }
    const read = resp.sitemap_last_downloaded ? new Date(resp.sitemap_last_downloaded) : null
    const readLabel =
      read && !Number.isNaN(read.getTime())
        ? ` (read ${read.toLocaleString('ko-KR', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })})`
        : ''
    const window = range === '48h' ? ' (24h)' : ''
    return [
      row('indexed_ratio', `Indexed Ratio${window}`, 'percent'),
      row('inspected', 'Inspected Pages', 'count'),
      row('crawled_not_indexed_ratio', `Crawled, Not Indexed${window}`, 'percent'),
      row('discovered_not_indexed_ratio', `Discovered, Not Indexed${window}`, 'percent'),
      row('sitemap_submitted', `Sitemap URLs${readLabel}`, 'count'),
      row('sitemap_errors', 'Sitemap Errors', 'count'),
    ]
  }

  function setRange(nextRange: string) {
    void goto(`${resolve('/tool/metric/[range]', { range: nextRange })}${page.url.search}`, { replace: true, reset: false })
  }

  function normalizeResp(input: AnalyticsResp | null): AnalyticsResp {
    if (!input) return EMPTY
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      uniq_uniques: Array.isArray(input.uniq_uniques) ? input.uniq_uniques : [],
      sum_requests: Array.isArray(input.sum_requests) ? input.sum_requests : [],
      sum_pageViews: Array.isArray(input.sum_pageViews) ? input.sum_pageViews : [],
      sum_bytes: Array.isArray(input.sum_bytes) ? input.sum_bytes : [],
      sum_cachedBytes: Array.isArray(input.sum_cachedBytes) ? input.sum_cachedBytes : [],
      sum_cachedRequests: Array.isArray(input.sum_cachedRequests) ? input.sum_cachedRequests : [],
      sum_ipClassMap: Array.isArray(input.sum_ipClassMap) ? input.sum_ipClassMap : [],
    }
  }

  function normalizeMwResp(input: MwStatisticsResp | null): MwStatisticsResp {
    if (!input) return EMPTY_MW
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      pages: Array.isArray(input.pages) ? input.pages : [],
      articles: Array.isArray(input.articles) ? input.articles : [],
      edits: Array.isArray(input.edits) ? input.edits : [],
      images: Array.isArray(input.images) ? input.images : [],
      users: Array.isArray(input.users) ? input.users : [],
      activeusers: Array.isArray(input.activeusers) ? input.activeusers : [],
      admins: Array.isArray(input.admins) ? input.admins : [],
      jobs: Array.isArray(input.jobs) ? input.jobs : [],
      main_pages: Array.isArray(input.main_pages) ? input.main_pages : [],
      main_lt300: Array.isArray(input.main_lt300) ? input.main_lt300 : [],
      main_lt600: Array.isArray(input.main_lt600) ? input.main_lt600 : [],
    }
  }

  function normalizeGaResp(input: GaResp | null): GaResp {
    if (!input) return EMPTY_GA
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      active_users: Array.isArray(input.active_users) ? input.active_users : [],
      screen_page_views: Array.isArray(input.screen_page_views) ? input.screen_page_views : [],
      sessions: Array.isArray(input.sessions) ? input.sessions : [],
    }
  }

  function normalizeGscResp(input: GscResp | null): GscResp {
    if (!input) return EMPTY_GSC
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      clicks: Array.isArray(input.clicks) ? input.clicks : [],
      impressions: Array.isArray(input.impressions) ? input.impressions : [],
      ctr: Array.isArray(input.ctr) ? input.ctr : [],
      position: Array.isArray(input.position) ? input.position : [],
    }
  }

  function normalizeK8sResp(input: K8sResp | null): K8sResp {
    if (!input) return EMPTY_K8S
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      node_cpu_usage: Array.isArray(input.node_cpu_usage) ? input.node_cpu_usage : [],
      node_cpu_allocatable: Array.isArray(input.node_cpu_allocatable) ? input.node_cpu_allocatable : [],
      node_memory_usage: Array.isArray(input.node_memory_usage) ? input.node_memory_usage : [],
      node_memory_allocatable: Array.isArray(input.node_memory_allocatable) ? input.node_memory_allocatable : [],
      pod_cpu_usage: Array.isArray(input.pod_cpu_usage) ? input.pod_cpu_usage : [],
      pod_memory_usage: Array.isArray(input.pod_memory_usage) ? input.pod_memory_usage : [],
      pvc_storage_usage: Array.isArray(input.pvc_storage_usage) ? input.pvc_storage_usage : [],
      pvc_storage_capacity: Array.isArray(input.pvc_storage_capacity) ? input.pvc_storage_capacity : [],
      pod_count: Array.isArray(input.pod_count) ? input.pod_count : [],
      origin_requests: Array.isArray(input.origin_requests) ? input.origin_requests : [],
      origin_5xx: Array.isArray(input.origin_5xx) ? input.origin_5xx : [],
      origin_p95_ms: Array.isArray(input.origin_p95_ms) ? input.origin_p95_ms : [],
      origin_rejected: Array.isArray(input.origin_rejected) ? input.origin_rejected : [],
      origin_shed: Array.isArray(input.origin_shed) ? input.origin_shed : [],
      cache_hits: Array.isArray(input.cache_hits) ? input.cache_hits : [],
      cache_misses: Array.isArray(input.cache_misses) ? input.cache_misses : [],
      backend_requests: Array.isArray(input.backend_requests) ? input.backend_requests : [],
      backend_errors: Array.isArray(input.backend_errors) ? input.backend_errors : [],
      backend_p95_ms: Array.isArray(input.backend_p95_ms) ? input.backend_p95_ms : [],
      anon_requests: Array.isArray(input.anon_requests) ? input.anon_requests : [],
      anon_backend_requests: Array.isArray(input.anon_backend_requests) ? input.anon_backend_requests : [],
      anon_shed: Array.isArray(input.anon_shed) ? input.anon_shed : [],
      zengine_generation: Array.isArray(input.zengine_generation) ? input.zengine_generation : [],
      varnish_generation: Array.isArray(input.varnish_generation) ? input.varnish_generation : [],
      anon_conn_peak: Array.isArray(input.anon_conn_peak) ? input.anon_conn_peak : [],
      crawler_conn_peak: Array.isArray(input.crawler_conn_peak) ? input.crawler_conn_peak : [],
      crawler_requests: Array.isArray(input.crawler_requests) ? input.crawler_requests : [],
      crawler_shed: Array.isArray(input.crawler_shed) ? input.crawler_shed : [],
      anon_conn_limit: Array.isArray(input.anon_conn_limit) ? input.anon_conn_limit : [],
      crawler_conn_limit: Array.isArray(input.crawler_conn_limit) ? input.crawler_conn_limit : [],
      docker_system_size: Array.isArray(input.docker_system_size) ? input.docker_system_size : [],
      redis_persist_memory_used: Array.isArray(input.redis_persist_memory_used) ? input.redis_persist_memory_used : [],
      redis_persist_memory_max: Array.isArray(input.redis_persist_memory_max) ? input.redis_persist_memory_max : [],
      redis_volatile_memory_used: Array.isArray(input.redis_volatile_memory_used) ? input.redis_volatile_memory_used : [],
      redis_volatile_memory_max: Array.isArray(input.redis_volatile_memory_max) ? input.redis_volatile_memory_max : [],
      redis_volatile_evicted_keys: Array.isArray(input.redis_volatile_evicted_keys) ? input.redis_volatile_evicted_keys : [],
      redis_volatile_hits: Array.isArray(input.redis_volatile_hits) ? input.redis_volatile_hits : [],
      redis_volatile_misses: Array.isArray(input.redis_volatile_misses) ? input.redis_volatile_misses : [],
      php_cpu_index_get: Array.isArray(input.php_cpu_index_get) ? input.php_cpu_index_get : [],
      php_cpu_api_get: Array.isArray(input.php_cpu_api_get) ? input.php_cpu_api_get : [],
      php_cpu_edit: Array.isArray(input.php_cpu_edit) ? input.php_cpu_edit : [],
      php_cpu_api_post: Array.isArray(input.php_cpu_api_post) ? input.php_cpu_api_post : [],
      php_cpu_other: Array.isArray(input.php_cpu_other) ? input.php_cpu_other : [],
      php_cpu_actual: Array.isArray(input.php_cpu_actual) ? input.php_cpu_actual : [],
      php_requests_index_get: Array.isArray(input.php_requests_index_get) ? input.php_requests_index_get : [],
      php_requests_api_get: Array.isArray(input.php_requests_api_get) ? input.php_requests_api_get : [],
      php_requests_edit: Array.isArray(input.php_requests_edit) ? input.php_requests_edit : [],
      php_requests_api_post: Array.isArray(input.php_requests_api_post) ? input.php_requests_api_post : [],
      php_requests_other: Array.isArray(input.php_requests_other) ? input.php_requests_other : [],
    }
  }

  // Change times from the Deployment generations: a change is a slot whose generation is above the
  // last measured one. 48h marks zengine and varnish, 240d only varnish (zengine changes too often).
  function buildChanges(resp: K8sResp, labels: string[], withZengine: boolean): Array<{ label: string; names: string[] }> {
    const namesByLabel: Record<string, string[]> = {}
    const sources: Array<[string, Array<unknown>]> = withZengine
      ? [
          ['zengine', resp.zengine_generation],
          ['varnish', resp.varnish_generation],
        ]
      : [['varnish', resp.varnish_generation]]
    for (const [name, values] of sources) {
      let prev: number | null = null
      for (let i = 0; i < values.length && i < labels.length; i += 1) {
        const value = toNumber(values[i])
        if (value == null) continue
        if (prev != null && value > prev) namesByLabel[labels[i]] = [...(namesByLabel[labels[i]] ?? []), name]
        prev = value
      }
    }
    return Object.entries(namesByLabel).map(([label, names]) => ({ label, names }))
  }

  function buildRows(resp: AnalyticsResp): RowDef[] {
    return [
      {
        key: 'total-requests',
        label: 'Requests',
        value: sumMetric(resp, 'sum_requests'),
        unit: 'count',
        series: [{ label: 'Requests', values: seriesOf(resp, 'sum_requests') }],
      },
      {
        key: 'unique-visitors',
        label: 'Unique Visitors',
        value: sumMetric(resp, 'uniq_uniques'),
        unit: 'count',
        series: [{ label: 'Unique Visitors', values: seriesOf(resp, 'uniq_uniques') }],
      },
      {
        key: 'percent-cached',
        label: 'Requests Cached',
        value: percentCachedTotal(resp),
        unit: 'percent',
        series: [{ label: 'Requests Cached', values: percentCachedSeries(resp) }],
      },
      {
        key: 'data-served',
        label: 'Data Cached / Served',
        value: sumMetric(resp, 'sum_cachedBytes'),
        secondaryValue: sumMetric(resp, 'sum_bytes'),
        unit: 'bytes',
        series: [
          { label: 'Data Cached', area: true, layer: 'main', values: seriesOf(resp, 'sum_cachedBytes') },
          { label: 'Data Served', color: SUB_LINE_COLOR, area: true, layer: 'sub', values: seriesOf(resp, 'sum_bytes') },
        ],
      },
      {
        key: 'search-engines',
        label: 'Search Engines',
        value: shareTotal(resp, 'sum_ipClassMap', isSearchEngine),
        unit: 'percent',
        series: [{ label: 'Search Engines', values: shareSeries(resp, 'sum_ipClassMap', isSearchEngine) }],
      },
    ]
  }

  // A Cloudflare map metric is a list of {key, requests}, such as the IP classes in sum_ipClassMap.
  function mapEntries(value: unknown): Array<{ key: string; requests: number }> | null {
    if (!Array.isArray(value)) return null
    const out: Array<{ key: string; requests: number }> = []
    for (const item of value) {
      if (typeof item !== 'object' || item === null) continue
      const { key, requests } = item as { key?: unknown; requests?: unknown }
      if ((typeof key !== 'string' && typeof key !== 'number') || typeof requests !== 'number' || !Number.isFinite(requests)) continue
      out.push({ key: String(key), requests })
    }
    return out
  }

  function shareParts(value: unknown, pick: (key: string) => boolean): [number, number] | null {
    const entries = mapEntries(value)
    if (entries == null) return null
    let picked = 0
    let total = 0
    for (const entry of entries) {
      total += entry.requests
      if (pick(entry.key)) picked += entry.requests
    }
    return [picked, total]
  }

  function shareSeries(resp: AnalyticsResp, key: MapMetricKey, pick: (key: string) => boolean): Array<number | null> {
    return resp.timeslots.map((_, idx) => {
      const parts = shareParts(resp[key][idx] ?? null, pick)
      if (parts == null || parts[1] <= 0) return null
      return (parts[0] / parts[1]) * 100
    })
  }

  function shareTotal(resp: AnalyticsResp, key: MapMetricKey, pick: (key: string) => boolean): number | null {
    let picked = 0
    let total = 0
    for (const value of resp[key]) {
      const parts = shareParts(value, pick)
      if (parts == null) continue
      picked += parts[0]
      total += parts[1]
    }
    return total > 0 ? (picked / total) * 100 : null
  }

  function isSearchEngine(key: string) {
    return key === 'searchEngine'
  }

  // Cloudflare page views placed on the GA time slots. On the 240d tab GA dates are in the GA
  // property's time zone and Cloudflare dates in UTC.
  function cfPageViewsOnGaSlots(ga: GaResp, cf: AnalyticsResp): Array<number | null> {
    const byLabel: Record<string, number | null> = {}
    const cfViews = seriesOf(cf, 'sum_pageViews')
    cf.timeslots.forEach((slot, idx) => {
      byLabel[range === '48h' ? slot : normalizeDateKey(slot)] = cfViews[idx] ?? null
    })
    return ga.timeslots.map((slot) => byLabel[range === '48h' ? slot : normalizeDateKey(slot)] ?? null)
  }

  // GA views as a percent of Cloudflare page views. Cloudflare also counts bots and visitors that block
  // GA, so the usual level is low; a jump means GA got hits that never reached the site.
  function ratioSeries(part: Array<number | null>, whole: Array<number | null>): Array<number | null> {
    return whole.map((w, idx) => {
      const p = part[idx] ?? null
      if (p == null || w == null || w <= 0) return null
      return (p / w) * 100
    })
  }

  function ratioTotal(part: Array<number | null>, whole: Array<number | null>): number | null {
    let p = 0
    let w = 0
    whole.forEach((value, idx) => {
      const partValue = part[idx] ?? null
      if (value == null || partValue == null) return
      p += partValue
      w += value
    })
    return w > 0 ? (p / w) * 100 : null
  }

  function buildMwRows(resp: MwStatisticsResp): RowDef[] {
    const mainPages = seriesOfMw(resp, 'main_pages')
    const lt300 = percentOf(seriesOfMw(resp, 'main_lt300'), mainPages)
    const lt600 = percentOf(seriesOfMw(resp, 'main_lt600'), mainPages)
    return [
      {
        key: 'mw-pages',
        label: 'Pages',
        value: lastMetric(resp, 'pages'),
        unit: 'count',
        series: [{ label: 'Pages', values: seriesOfMw(resp, 'pages') }],
        diffValues: diffSeriesOfMw(resp, 'pages'),
      },
      {
        key: 'mw-articles',
        label: 'Articles',
        value: lastMetric(resp, 'articles'),
        unit: 'count',
        series: [{ label: 'Articles', values: seriesOfMw(resp, 'articles') }],
        diffValues: diffSeriesOfMw(resp, 'articles'),
      },
      {
        key: 'mw-edits',
        label: 'Edits',
        value: lastMetric(resp, 'edits'),
        unit: 'count',
        series: [{ label: 'Edits', values: seriesOfMw(resp, 'edits') }],
        diffValues: diffSeriesOfMw(resp, 'edits'),
      },
      {
        key: 'mw-images',
        label: 'Images',
        value: lastMetric(resp, 'images'),
        unit: 'count',
        series: [{ label: 'Images', values: seriesOfMw(resp, 'images') }],
        diffValues: diffSeriesOfMw(resp, 'images'),
      },
      {
        key: 'mw-users',
        label: 'Users',
        value: lastMetric(resp, 'users'),
        unit: 'count',
        series: [{ label: 'Users', values: seriesOfMw(resp, 'users') }],
      },
      {
        key: 'mw-activeusers',
        label: 'Active Users',
        value: lastMetric(resp, 'activeusers'),
        unit: 'count',
        series: [{ label: 'Active Users', values: seriesOfMw(resp, 'activeusers') }],
      },
      {
        key: 'mw-jobs',
        label: 'Jobs',
        value: lastMetric(resp, 'jobs'),
        unit: 'count',
        series: [{ label: 'Jobs', values: seriesOfMw(resp, 'jobs') }],
      },
      {
        key: 'mw-short-articles',
        label: 'Short Articles (<600B / <300B)',
        value: lastOf(lt600),
        unit: 'percent',
        series: [
          { label: '<600B', values: lt600, layer: 'main' },
          { label: '<300B', values: lt300, color: SUB_LINE_COLOR, area: false, layer: 'sub' },
        ],
      },
    ]
  }

  // Cross-source ratios live in the numerator's section, with the denominator source named in the label.
  function buildGaRows(resp: GaResp, cf: AnalyticsResp): RowDef[] {
    const views = seriesOfGa(resp, 'screen_page_views')
    const cfViews = cfPageViewsOnGaSlots(resp, cf)
    return [
      {
        key: 'ga-active-users',
        label: 'Active Users',
        value: sumGaMetric(resp, 'active_users'),
        unit: 'count',
        series: [{ label: 'Active Users', values: seriesOfGa(resp, 'active_users') }],
      },
      {
        key: 'ga-views',
        label: 'Views',
        value: sumGaMetric(resp, 'screen_page_views'),
        unit: 'count',
        series: [{ label: 'Views', values: views }],
      },
      {
        key: 'ga-sessions',
        label: 'Sessions',
        value: sumGaMetric(resp, 'sessions'),
        unit: 'count',
        series: [{ label: 'Sessions', values: seriesOfGa(resp, 'sessions') }],
      },
      {
        key: 'ga-coverage',
        label: 'GA Views / CF Page Views',
        value: ratioTotal(views, cfViews),
        unit: 'percent',
        series: [{ label: 'GA Views / CF Page Views', values: ratioSeries(views, cfViews) }],
      },
    ]
  }

  function buildGscRows(resp: GscResp): RowDef[] {
    return [
      {
        key: 'gsc-clicks',
        label: 'Clicks',
        value: sumGscMetric(resp, 'clicks'),
        unit: 'count',
        series: [{ label: 'Clicks', values: seriesOfGsc(resp, 'clicks') }],
      },
      {
        key: 'gsc-impressions',
        label: 'Impressions',
        value: sumGscMetric(resp, 'impressions'),
        unit: 'count',
        series: [{ label: 'Impressions', values: seriesOfGsc(resp, 'impressions') }],
      },
      {
        key: 'gsc-ctr',
        label: 'CTR',
        value: totalCtr(resp),
        unit: 'percent',
        series: [{ label: 'CTR', values: seriesOfGsc(resp, 'ctr') }],
      },
      {
        key: 'gsc-position',
        label: 'Position',
        value: weightedAveragePosition(resp),
        unit: 'rank',
        series: [{ label: 'Position', values: seriesOfGsc(resp, 'position') }],
      },
    ]
  }

  function buildK8sRows(resp: K8sResp): RowDef[] {
    return [
      {
        key: 'k8s-node-cpu',
        label: 'Nodepool CPU',
        value: lastK8sMetric(resp, 'node_cpu_usage'),
        secondaryValue: lastK8sMetric(resp, 'node_cpu_allocatable'),
        unit: 'cores',
        series: [
          { label: 'Nodepool CPU Usage', area: true, layer: 'main', values: seriesOfK8s(resp, 'node_cpu_usage') },
          {
            label: 'Nodepool CPU Allocatable',
            color: SUB_LINE_COLOR,
            area: true,
            layer: 'sub',
            values: seriesOfK8s(resp, 'node_cpu_allocatable'),
          },
        ],
      },
      {
        key: 'k8s-node-memory',
        label: 'Nodepool Memory',
        value: lastK8sMetric(resp, 'node_memory_usage'),
        secondaryValue: lastK8sMetric(resp, 'node_memory_allocatable'),
        unit: 'bytes',
        series: [
          { label: 'Nodepool Memory Usage', area: true, layer: 'main', values: seriesOfK8s(resp, 'node_memory_usage') },
          {
            label: 'Nodepool Memory Allocatable',
            color: SUB_LINE_COLOR,
            area: true,
            layer: 'sub',
            values: seriesOfK8s(resp, 'node_memory_allocatable'),
          },
        ],
      },
      {
        key: 'k8s-pod-cpu',
        label: 'Namespace CPU',
        value: lastK8sMetric(resp, 'pod_cpu_usage'),
        unit: 'cores',
        series: [{ label: 'Namespace CPU Usage', values: seriesOfK8s(resp, 'pod_cpu_usage') }],
      },
      ...buildPhpRows(resp),
      {
        key: 'k8s-pod-memory',
        label: 'Namespace Memory',
        value: lastK8sMetric(resp, 'pod_memory_usage'),
        unit: 'bytes',
        series: [{ label: 'Namespace Memory Usage', values: seriesOfK8s(resp, 'pod_memory_usage') }],
      },
      {
        key: 'k8s-pvc-storage',
        label: 'PVC Storage',
        value: lastK8sMetric(resp, 'pvc_storage_usage'),
        secondaryValue: lastK8sMetric(resp, 'pvc_storage_capacity'),
        unit: 'bytes',
        series: [
          { label: 'PVC Storage Usage', area: true, layer: 'main', values: seriesOfK8s(resp, 'pvc_storage_usage') },
          {
            label: 'PVC Storage Capacity',
            color: SUB_LINE_COLOR,
            area: true,
            layer: 'sub',
            values: seriesOfK8s(resp, 'pvc_storage_capacity'),
          },
        ],
      },
      {
        key: 'docker-system-size',
        label: 'Docker System Size',
        value: lastK8sMetric(resp, 'docker_system_size'),
        unit: 'bytes',
        series: [{ label: 'Docker System Size', area: true, values: seriesOfK8s(resp, 'docker_system_size') }],
      },
    ]
  }

  // CPU and requests cover the same interval in every tab: the 10-minute slot, or the day's collected hours.
  // The kinds are compared with the container's own CPU; far below it, part of the requests was not collected.
  function buildPhpRows(resp: K8sResp): RowDef[] {
    const kinds = PHP_KINDS.map(({ kind, label, color }) => {
      const cpu = seriesOfK8s(resp, `php_cpu_${kind}`)
      const requests = seriesOfK8s(resp, `php_requests_${kind}`)
      return { label, color, cpu, requests, each: msPerRequest(cpu, requests) }
    })
    const cpu = kinds.map((k) => k.cpu).reduce(sumOf)
    const requests = kinds.map((k) => k.requests).reduce(sumOf)
    const each = msPerRequest(cpu, requests)
    const actual = seriesOfK8s(resp, 'php_cpu_actual')
    const latest = cpu.findLastIndex((v) => v != null)
    return [
      {
        key: 'php-cpu',
        label: 'PHP CPU / Actual',
        value: cpu[latest] ?? null,
        secondaryValue: actual[latest] ?? null,
        unit: 'cores',
        stacked: true,
        series: [
          ...kinds.map((k) => ({ label: k.label, color: k.color, layer: 'main' as const, values: k.cpu })),
          { label: 'Actual', color: PHP_ACTUAL_COLOR, area: false, layer: 'sub', values: actual },
        ],
        summary: [
          { label: 'Requests', values: cpu },
          { label: 'Actual', values: actual },
        ],
        notes: percentOf(cpu, actual).map((v) => (v != null && v < PHP_MEASURED_MIN_PERCENT ? '측정률 낮음' : null)),
      },
      {
        key: 'php-requests',
        label: 'PHP Requests / h',
        value: lastOf(requests),
        unit: 'count',
        stacked: true,
        series: kinds.map((k) => ({ label: k.label, color: k.color, layer: 'main', values: k.requests.map(roundOrNull) })),
        summary: [{ label: 'Requests', values: requests.map(roundOrNull) }],
      },
      {
        key: 'php-cpu-per-request',
        label: 'PHP CPU per Request (ms)',
        value: lastOf(each),
        unit: 'count',
        series: kinds.map((k) => ({ label: k.label, color: k.color, area: false, layer: 'main', values: k.each })),
        summary: [{ label: 'All', values: each }],
      },
    ]
  }

  function roundOrNull(v: number | null): number | null {
    return v == null ? null : Math.round(v)
  }

  function msPerRequest(cores: Array<number | null>, perHour: Array<number | null>): Array<number | null> {
    return cores.map((c, idx) => {
      const n = perHour[idx]
      return c == null || n == null || n <= 0 ? null : Math.round((c * 3_600_000) / n)
    })
  }

  // 48h points are counts over the trailing hour of each 10-minute slot; 240d points are daily totals.
  // Daily p95 is the median of the hourly p95s (the hourly histograms are not kept).
  function buildIngressRows(resp: K8sResp, hourly: boolean): RowDef[] {
    const requests = seriesOfK8s(resp, 'origin_requests')
    const rounded = requests.map((v) => (v == null ? null : Math.round(v)))
    const p95 = seriesOfK8s(resp, 'origin_p95_ms').map((v) => (v == null ? null : Math.round(v)))
    const per = hourly ? '/ h' : '/ day'
    return [
      {
        key: 'ingress-requests',
        label: `Requests ${per}`,
        value: lastOf(rounded),
        unit: 'count',
        series: [{ label: `Requests ${per}`, values: rounded }],
      },
      ratioRow('ingress-rejected', 'Rejected Ratio (403, 429)', percentOf(seriesOfK8s(resp, 'origin_rejected'), requests)),
      ratioRow('ingress-5xx', '5xx Ratio', percentOf(seriesOfK8s(resp, 'origin_5xx'), requests)),
      latencyRow('ingress-p95', 'p95 Latency', p95, hourly),
    ]
  }

  // Load shedding applies to anonymous page fetches only, so its base is the anonymous backend demand.
  // Backend errors are failed fetches other than load shedding plus 5xx responses from the backend.
  function buildVarnishRows(resp: K8sResp, hourly: boolean): RowDef[] {
    const hits = seriesOfK8s(resp, 'cache_hits')
    const misses = seriesOfK8s(resp, 'cache_misses')
    const shed = seriesOfK8s(resp, 'anon_shed')
    const anon = seriesOfK8s(resp, 'anon_backend_requests')
    const crawlerShed = seriesOfK8s(resp, 'crawler_shed')
    const anonPeak = seriesOfK8s(resp, 'anon_conn_peak')
    const crawlerPeak = seriesOfK8s(resp, 'crawler_conn_peak')
    const backendP95 = seriesOfK8s(resp, 'backend_p95_ms').map((v) => (v == null ? null : Math.round(v)))
    return [
      ratioRow('varnish-cache-hit', 'Cache Hit Ratio', percentOf(hits, sumOf(hits, misses))),
      ratioRow('varnish-shed', 'Anon Load Shed Ratio', percentOf(shed, sumOf(anon, shed))),
      ratioRow(
        'varnish-crawler-shed',
        'Crawler Shed Ratio',
        percentOf(crawlerShed, sumOf(seriesOfK8s(resp, 'crawler_requests'), crawlerShed)),
      ),
      connRow('varnish-anon-conn', 'Anon Backend Conn Peak / Limit', anonPeak, seriesOfK8s(resp, 'anon_conn_limit')),
      connRow('varnish-crawler-conn', 'Crawler Backend Conn Peak / Limit', crawlerPeak, seriesOfK8s(resp, 'crawler_conn_limit')),
      ratioRow(
        'varnish-backend-error',
        'Backend Error Ratio',
        percentOf(seriesOfK8s(resp, 'backend_errors'), seriesOfK8s(resp, 'backend_requests')),
      ),
      latencyRow('varnish-backend-p95', 'Backend p95 Latency', backendP95, hourly),
    ]
  }

  function buildRedisRows(resp: K8sResp, hourly: boolean): RowDef[] {
    const hits = seriesOfK8s(resp, 'redis_volatile_hits')
    const misses = seriesOfK8s(resp, 'redis_volatile_misses')
    const evicted = seriesOfK8s(resp, 'redis_volatile_evicted_keys').map((v) => (v == null ? null : Math.round(v)))
    const per = hourly ? '/ h' : '/ day'
    return [
      {
        key: 'redis-persist-memory',
        label: 'Persist Memory',
        value: lastK8sMetric(resp, 'redis_persist_memory_used'),
        secondaryValue: lastK8sMetric(resp, 'redis_persist_memory_max'),
        unit: 'bytes',
        series: [
          { label: 'Persist Used', area: true, layer: 'main', values: seriesOfK8s(resp, 'redis_persist_memory_used') },
          {
            label: 'Persist Max',
            color: SUB_LINE_COLOR,
            area: true,
            layer: 'sub',
            values: seriesOfK8s(resp, 'redis_persist_memory_max'),
          },
        ],
      },
      {
        key: 'redis-volatile-memory',
        label: 'Volatile Memory',
        value: lastK8sMetric(resp, 'redis_volatile_memory_used'),
        secondaryValue: lastK8sMetric(resp, 'redis_volatile_memory_max'),
        unit: 'bytes',
        series: [
          { label: 'Volatile Used', area: true, layer: 'main', values: seriesOfK8s(resp, 'redis_volatile_memory_used') },
          {
            label: 'Volatile Max',
            color: SUB_LINE_COLOR,
            area: true,
            layer: 'sub',
            values: seriesOfK8s(resp, 'redis_volatile_memory_max'),
          },
        ],
      },
      ratioRow('redis-volatile-hit', 'Volatile Cache Hit Ratio', percentOf(hits, sumOf(hits, misses))),
      {
        key: 'redis-volatile-evicted',
        label: `Volatile Evicted Keys ${per}`,
        value: lastOf(evicted),
        unit: 'count',
        series: [{ label: `Evicted Keys ${per}`, values: evicted }],
      },
    ]
  }

  // The limit is each backend's .max_connections, read from the VCL by varnish-config-exporter.
  function connRow(key: string, label: string, peak: Array<number | null>, limit: Array<number | null>): RowDef {
    return {
      key,
      label,
      value: lastOf(peak),
      secondaryValue: lastOf(limit),
      unit: 'count',
      series: [
        { label: 'Peak', area: true, layer: 'main', values: peak },
        { label: 'Limit', color: SUB_LINE_COLOR, area: false, layer: 'sub', values: limit },
      ],
    }
  }

  function ratioRow(key: string, label: string, values: Array<number | null>): RowDef {
    return { key, label, value: lastOf(values), unit: 'percent', series: [{ label, values }] }
  }

  function latencyRow(key: string, label: string, values: Array<number | null>, hourly: boolean): RowDef {
    const full = hourly ? `${label} (ms)` : `${label} (ms, median of hours)`
    return { key, label: full, value: lastOf(values), unit: 'count', series: [{ label: full, values }] }
  }

  function sumOf(a: Array<number | null>, b: Array<number | null>): Array<number | null> {
    return a.map((v, idx) => {
      const w = b[idx]
      return v == null || w == null ? null : v + w
    })
  }

  function percentOf(parts: Array<number | null>, totals: Array<number | null>): Array<number | null> {
    return parts.map((part, idx) => {
      const total = totals[idx]
      if (part == null || total == null || total <= 0) return null
      return (part / total) * 100
    })
  }

  function lastOf(values: Array<number | null>): number | null {
    for (let i = values.length - 1; i >= 0; i -= 1) {
      if (values[i] != null) return values[i]
    }
    return null
  }

  function seriesOf(resp: AnalyticsResp, key: MetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function sumMetric(resp: AnalyticsResp, key: MetricKey): number {
    let total = 0
    const src = resp[key] ?? []
    for (let i = 0; i < src.length; i += 1) {
      const value = toNumber(src[i] ?? null)
      if (value != null) total += value
    }
    return total
  }

  function seriesOfGa(resp: GaResp, key: GaMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function sumGaMetric(resp: GaResp, key: GaMetricKey): number {
    let total = 0
    const src = resp[key] ?? []
    for (let i = 0; i < src.length; i += 1) {
      const value = toNumber(src[i] ?? null)
      if (value != null) total += value
    }
    return total
  }

  function seriesOfGsc(resp: GscResp, key: GscMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function sumGscMetric(resp: GscResp, key: Extract<GscMetricKey, 'clicks' | 'impressions'>): number {
    let total = 0
    const src = resp[key] ?? []
    for (let i = 0; i < src.length; i += 1) {
      const value = toNumber(src[i] ?? null)
      if (value != null) total += value
    }
    return total
  }

  function totalCtr(resp: GscResp): number | null {
    const clicks = sumGscMetric(resp, 'clicks')
    const impressions = sumGscMetric(resp, 'impressions')
    if (!Number.isFinite(impressions) || impressions <= 0) return null
    return (clicks / impressions) * 100
  }

  function weightedAveragePosition(resp: GscResp): number | null {
    let weighted = 0
    let totalImpressions = 0

    for (let i = 0; i < resp.timeslots.length; i += 1) {
      const position = toNumber(resp.position[i] ?? null)
      const impressions = toNumber(resp.impressions[i] ?? null)
      if (position == null || impressions == null || impressions <= 0) continue
      weighted += position * impressions
      totalImpressions += impressions
    }

    if (!Number.isFinite(totalImpressions) || totalImpressions <= 0) return null
    return weighted / totalImpressions
  }

  function seriesOfMw(resp: MwStatisticsResp, key: MwMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function seriesOfK8s(resp: K8sResp, key: K8sMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function lastK8sMetric(resp: K8sResp, key: K8sMetricKey): number | null {
    const src = resp[key] ?? []
    for (let i = src.length - 1; i >= 0; i -= 1) {
      const value = toNumber(src[i] ?? null)
      if (value != null) return value
    }
    return null
  }

  function lastMetric(resp: MwStatisticsResp, key: MwMetricKey): number | null {
    const src = resp[key] ?? []
    for (let i = src.length - 1; i >= 0; i -= 1) {
      const value = toNumber(src[i] ?? null)
      if (value != null) return value
    }
    return null
  }

  function diffSeriesOfMw(resp: MwStatisticsResp, key: MwMetricKey): Array<number | null> {
    const base = seriesOfMw(resp, key)
    return base.map((value, index) => {
      if (index === 0 || value == null) return null
      const prev = base[index - 1]
      if (prev == null) return null
      const diff = value - prev
      return Number.isFinite(diff) ? diff : null
    })
  }

  function supportsDiff(row: RowDef) {
    return Array.isArray(row.diffValues)
  }

  function percentCachedSeries(resp: AnalyticsResp): Array<number | null> {
    return resp.timeslots.map((_, idx) => {
      const requests = toNumber(resp.sum_requests[idx] ?? null)
      const cached = toNumber(resp.sum_cachedRequests[idx] ?? null)
      if (requests == null || requests <= 0 || cached == null) return null
      return (cached / requests) * 100
    })
  }

  function percentCachedTotal(resp: AnalyticsResp): number | null {
    const requests = sumMetric(resp, 'sum_requests')
    const cached = sumMetric(resp, 'sum_cachedRequests')
    if (!Number.isFinite(requests) || requests <= 0) return null
    return (cached / requests) * 100
  }

  function toNumber(value: unknown): number | null {
    return typeof value === 'number' && Number.isFinite(value) ? value : null
  }

  function md(value: string | null | undefined) {
    if (!value) return '-'
    const dayPart = normalizeDateKey(value)
    const compact = dayPart.replace(/[^0-9]/g, '')
    if (compact.length >= 8) {
      const m = Number(compact.slice(4, 6))
      const d = Number(compact.slice(6, 8))
      if (!Number.isFinite(m) || !Number.isFinite(d)) return '-'
      return `${m}.${d}`
    }
    return '-'
  }

  function fmtCount(value: number | null | undefined) {
    if (typeof value !== 'number' || !Number.isFinite(value)) return '-'
    const abs = Math.abs(value)
    if (abs >= 1_000_000_000) return `${stripZero((value / 1_000_000_000).toFixed(1))}B`
    if (abs >= 1_000_000) return `${stripZero((value / 1_000_000).toFixed(1))}M`
    if (abs >= 1_000) return `${stripZero((value / 1_000).toFixed(1))}k`
    if (!Number.isInteger(value)) return `${stripZero(value.toFixed(1))}`
    return `${Math.round(value).toLocaleString('en-US')}`
  }

  function fmtBytes(value: number | null | undefined) {
    if (typeof value !== 'number' || !Number.isFinite(value)) return '-'
    const units = ['B', 'Ki', 'Mi', 'Gi', 'Ti']
    let n = value
    let u = 0
    while (n >= 1024 && u < units.length - 1) {
      n /= 1024
      u += 1
    }
    return `${stripZero(n.toFixed(1))}${units[u]}`
  }

  function fmtPercent(value: number | null | undefined) {
    if (typeof value !== 'number' || !Number.isFinite(value)) return '-'
    return `${value.toFixed(1)}%`
  }

  function fmtRank(value: number | null | undefined) {
    if (typeof value !== 'number' || !Number.isFinite(value)) return '-'
    return value.toFixed(1)
  }

  function fmtExact(value: number | null | undefined, unit: ChartUnit) {
    if (typeof value !== 'number' || !Number.isFinite(value)) return '-'
    if (unit === 'percent') {
      return `${value.toLocaleString('en-US', { maximumFractionDigits: 4 })}%`
    }
    if (unit === 'bytes') {
      return `${value.toLocaleString('en-US', { maximumFractionDigits: 0 })} B`
    }
    if (unit === 'rank') {
      return value.toLocaleString('en-US', { minimumFractionDigits: 1, maximumFractionDigits: 2 })
    }
    if (!Number.isInteger(value)) {
      return value.toLocaleString('en-US', { maximumFractionDigits: 4 })
    }
    return value.toLocaleString('en-US', { maximumFractionDigits: 0 })
  }

  function formatStatValue(value: number | null, unit: ChartUnit) {
    if (unit === 'cores') return value == null ? '-' : `${Math.round(value * 1000)}m`
    if (valueMode === 'exact') return fmtExact(value, unit)
    if (unit === 'bytes') return fmtBytes(value)
    if (unit === 'percent') return fmtPercent(value)
    if (unit === 'rank') return fmtRank(value)
    return fmtCount(value)
  }

  function formatUsagePercent(usage: number | null, limit: number | null | undefined) {
    if (usage == null || limit == null || limit <= 0) return '-'
    const percentage = (usage / limit) * 100
    return `${percentage.toFixed(1)}%`
  }

  function stripZero(value: string) {
    if (value.includes('.')) {
      return value.replace(/\.?0+$/, '')
    }
    return value
  }

  function normalizeDateKey(value: string) {
    return value.trim().slice(0, 10)
  }

  // Labels are sorted RFC3339 times (48h) or YYYY-MM-DD dates (240d), so a chart shows its last slot
  // at or before the hovered label: an hourly chart shows 13:00 while a k8s chart is at 13:20.
  function hoverIndexIn(chartLabels: string[]): number | null {
    if (syncedHoverLabel == null) return null
    let found = -1
    for (let i = 0; i < chartLabels.length && chartLabels[i] <= syncedHoverLabel; i += 1) found = i
    return found >= 0 ? found : null
  }

  // A change is drawn on a chart's last slot at or before it, the same rule as the hover. A change
  // after the chart's last slot ends (its data stops earlier, as GA can) is not drawn there.
  function markersIn(chartLabels: string[]): Array<{ index: number; label: string }> {
    if (!showChanges || chartLabels.length === 0) return []
    const last = chartLabels.length - 1
    const step = last > 0 ? Date.parse(chartLabels[last]) - Date.parse(chartLabels[last - 1]) : 0
    const end = Date.parse(chartLabels[last]) + step
    const namesByIndex: Record<number, string[]> = {}
    for (const change of changes) {
      if (Date.parse(change.label) >= end) continue
      let found = -1
      for (let i = 0; i < chartLabels.length && chartLabels[i] <= change.label; i += 1) found = i
      if (found < 0) continue
      const names = namesByIndex[found] ?? []
      namesByIndex[found] = [...names, ...change.names.filter((name) => !names.includes(name))]
    }
    return Object.entries(namesByIndex).map(([index, names]) => ({ index: Number(index), label: names.join(', ') }))
  }

  function setHover(chartLabels: string[], index: number | null) {
    syncedHoverLabel = index == null ? null : (chartLabels[index] ?? null)
  }

  function sameLabels(a: string[], b: string[]) {
    if (a.length === 0 || b.length === 0 || a.length !== b.length) return false
    for (let i = 0; i < a.length; i += 1) {
      if (a[i] !== b[i]) return false
    }
    return true
  }

  $effect(() => {
    if (range !== observedRouteRange) {
      const nextRange = range
      observedRouteRange = range
      syncedHoverLabel = null
      gscHoverIndex = null
      void fetchData(nextRange)
    }
  })
</script>

<div class="px-2 py-5">
  <h2 class="m-0 text-2xl font-bold">메트릭</h2>

  <div class="mb-4 mt-3 flex flex-wrap items-center justify-between gap-3">
    <ZTabs tabs={rangeTabs} selected={range} onChange={setRange} />

    <p class="text-sm text-a-gray-500">
      {md(visibleTimeslots[0])} - {md(visibleTimeslots[visibleTimeslots.length - 1])}
    </p>
  </div>

  {#if loading}
    <div class="flex h-20 items-center justify-center">
      <ZSpinner />
    </div>
  {:else if failed}
    <div class="rounded border border-a-red-300 bg-a-red-50 p-4 text-sm text-a-red-700">조회 실패: {failed}</div>
  {:else}
    {#snippet statSection(title: string, sectionRows: RowDef[], sectionLabels: string[], first = false)}
      <section class={first ? undefined : 'mt-8'}>
        <h3 class="mb-1 mt-0 rounded bg-a-gray-100 px-2 py-1 text-base font-normal text-a-gray-500">{title}</h3>
        <div class="grid gap-x-8 md:grid-cols-2">
          {#each sectionRows as row (row.key)}
            <div class="border-t border-a-gray-200 pb-1 pt-2">
              <aside class="flex items-baseline justify-between gap-2">
                <div class="truncate text-a-gray-500">{row.label}</div>
                <div class="shrink-0 text-[1.1rem] font-bold">
                  {formatStatValue(row.value, row.unit)}
                  {#if row.secondaryValue !== undefined}
                    <span class="text-[0.9rem] font-medium text-a-gray-500">
                      / {formatStatValue(row.secondaryValue, row.unit)} ({formatUsagePercent(row.value, row.secondaryValue)})
                    </span>
                  {/if}
                </div>
              </aside>

              <LineChart
                height={64}
                title={row.label}
                labels={sectionLabels}
                unit={row.unit}
                color={DEFAULT_LINE_COLOR}
                {valueMode}
                fillArea={row.series.length === 1}
                showRatioPercent={row.secondaryValue !== undefined}
                selectedLabelMode={range === '48h' ? 'hour' : 'date'}
                hoveredIndex={hoverIndexIn(sectionLabels)}
                onHoverIndex={(index) => {
                  setHover(sectionLabels, index)
                }}
                series={row.series}
                stacked={row.stacked}
                summary={row.summary}
                notes={row.notes}
                markers={markersIn(sectionLabels)}
              />
            </div>
          {/each}
        </div>
      </section>
    {/snippet}

    <!-- Sections follow the request path (edge, origin, cluster), then audience and content. -->
    {@render statSection('Cloudflare', rows, labels, true)}
    {@render statSection('Ingress', ingressRows, labelsK8s)}
    {@render statSection('Varnish', varnishRows, labelsK8s)}
    {@render statSection('Redis', redisRows, labelsK8s)}
    {@render statSection('Kubernetes', k8sRows, labelsK8s)}
    {@render statSection('Google Analytics', gaRows, labelsGa)}

    <section class="mt-8">
      <h3 class="mb-1 mt-0 rounded bg-a-gray-100 px-2 py-1 text-base font-normal text-a-gray-500">Google Search Console</h3>
      <div class="grid gap-x-8 md:grid-cols-2">
        {#each gscRows as row (row.key)}
          <div class="border-t border-a-gray-200 pb-1 pt-2">
            <aside class="flex items-baseline justify-between gap-2">
              <div class="truncate text-a-gray-500">{row.label}</div>
              <div class="shrink-0 text-[1.1rem] font-bold">{formatStatValue(row.value, row.unit)}</div>
            </aside>

            <LineChart
              height={64}
              title={row.label}
              labels={labelsGsc}
              unit={row.unit}
              color={DEFAULT_LINE_COLOR}
              {valueMode}
              selectedLabelMode={range === '48h' ? 'hour' : 'date'}
              hoveredIndex={gscSharesTimeAxis ? hoverIndexIn(labelsGsc) : gscHoverIndex}
              markers={gscSharesTimeAxis ? markersIn(labelsGsc) : []}
              onHoverIndex={(index) => {
                if (gscSharesTimeAxis) setHover(labelsGsc, index)
                else gscHoverIndex = index
              }}
              series={row.series}
            />
          </div>
        {/each}
      </div>
    </section>

    {@render statSection('Search Index (sampled URL inspections)', gscIndexRows, labelsGscIndex)}

    {@render statSection('Search Crawlers (Cloudflare verified)', crawlerRows, labelsCrawlers)}

    <section class="mt-8">
      <h3 class="mb-1 mt-0 rounded bg-a-gray-100 px-2 py-1 text-base font-normal text-a-gray-500">MediaWiki</h3>
      <div class="grid gap-x-8 md:grid-cols-2">
        {#each mwRows as row (row.key)}
          <div class="border-t border-a-gray-200 pb-1 pt-2">
            <aside class="flex items-baseline justify-between gap-2">
              <div class="truncate text-a-gray-500">{row.label}</div>
              <div class="shrink-0 text-[1.1rem] font-bold">{formatStatValue(row.value, row.unit)}</div>
            </aside>

            <LineChart
              height={64}
              title={supportsDiff(row) && diffModeByKey[row.key] === true ? `${row.label} diff` : row.label}
              labels={labelsMw}
              unit={row.unit}
              color={DEFAULT_LINE_COLOR}
              {valueMode}
              fillArea={!(supportsDiff(row) && diffModeByKey[row.key] === true)}
              selectedLabelMode={range === '48h' ? 'hour' : 'date'}
              hoveredIndex={hoverIndexIn(labelsMw)}
              markers={markersIn(labelsMw)}
              onHoverIndex={(index) => {
                setHover(labelsMw, index)
              }}
              series={supportsDiff(row) && diffModeByKey[row.key] === true
                ? [{ label: `${row.label} diff`, values: row.diffValues ?? [] }]
                : row.series}
              barValues={supportsDiff(row) && diffModeByKey[row.key] === true ? (row.diffValues ?? []) : null}
              barColor={DEFAULT_LINE_COLOR}
            />
          </div>
        {/each}
      </div>
    </section>

    <div class="mt-8 flex justify-center">
      <div class="flex flex-wrap items-center justify-center gap-6 text-sm text-a-gray-500">
        <div class="flex items-center gap-2">
          <span>exact</span>
          <ZToggle
            label="exact"
            checked={valueMode === 'exact'}
            showIcon={false}
            onchange={(event) => {
              valueMode = event.checked ? 'exact' : 'compact'
            }}
          />
        </div>

        <div class="flex items-center gap-2">
          <span>diff</span>
          <ZToggle
            label="diff"
            checked={Object.values(diffModeByKey).some(Boolean)}
            showIcon={false}
            onchange={(event) => {
              const checked = event.checked
              const next: Record<string, boolean> = {}
              for (const row of mwRows) {
                if (supportsDiff(row)) next[row.key] = checked
              }
              diffModeByKey = next
            }}
          />
        </div>

        <div class="flex items-center gap-2">
          <span>변경</span>
          <ZToggle
            label="변경"
            checked={showChanges}
            showIcon={false}
            onchange={(event) => {
              showChanges = event.checked
            }}
          />
        </div>
      </div>
    </div>
  {/if}
</div>

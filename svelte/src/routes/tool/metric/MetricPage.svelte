<svelte:options runes={true} />

<script lang="ts">
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'
  import ZTabs from '#lib/ui/ZTabs.svelte'
  import httpy from '#shared/utils/httpy.ts'

  import InfoTip from './InfoTip.svelte'
  import LineChart from './LineChart.svelte'
  import { alignViews, differences, eitherIncomplete, headline, isProvisional } from './period'
  import { formatDateLabel, formatHourLabel } from './slotLabel'

  type MetricKey = 'uniq_uniques' | 'sum_requests' | 'sum_pageViews' | 'sum_bytes' | 'sum_cachedBytes' | 'sum_cachedRequests'
  type MapMetricKey = 'sum_ipClassMap'
  type GaMetricKey = 'active_users' | 'screen_page_views' | 'sessions'
  type ChartUnit = 'count' | 'bytes' | 'cores' | 'percent' | 'rank' | 'money' | 'ms'
  type Range = 'hourly' | 'daily' | 'monthly'

  interface AnalyticsResp {
    observed_days?: Record<string, number[]>
    timeslots: string[]
    partial?: boolean[]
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
    partial?: boolean[]
    active_users: Array<unknown>
    screen_page_views: Array<unknown>
    sessions: Array<unknown>
  }

  type GscMetricKey = 'clicks' | 'impressions' | 'ctr' | 'position'
  interface GscResp {
    observed_days?: Record<string, number[]>
    timeslots: string[]
    partial?: boolean[]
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
    partial?: boolean[]
    prev_values?: Record<string, unknown>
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
    { kind: 'index_get', label: 'GET index', color: '#338ced' },
    { kind: 'api_get', label: 'GET API', color: '#e76624' },
    { kind: 'edit', label: 'POST edit', color: '#00a888' },
    { kind: 'api_post', label: 'POST API', color: '#d28e05' },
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
    observed_days?: Record<string, number[]>
    timeslots: string[]
    partial?: boolean[]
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
    partial?: boolean[]
    timeslots: string[]
    inspected: Array<unknown>
    indexed_ratio: Array<unknown>
    crawled_not_indexed_ratio: Array<unknown>
    discovered_not_indexed_ratio: Array<unknown>
    sitemap_submitted: Array<unknown>
    sitemap_errors: Array<unknown>
    sitemap_last_downloaded: string | null
  }

  type GscIndexKey = Exclude<keyof GscIndexResp, 'timeslots' | 'partial' | 'sitemap_last_downloaded'>

  // Per bot: <bot>_requests, <bot>_forbidden_ratio, <bot>_limited_ratio, <bot>_not_found_ratio, <bot>_unavailable_ratio, <bot>_error_ratio.
  interface CrawlerResp {
    partial?: boolean[]
    timeslots: string[]
    bots: string[]
    series: Record<string, Array<unknown>>
    observed_days?: Record<string, number[]>
  }

  interface MoneyResp {
    partial?: boolean[]
    timeslots: string[]
    income: Array<unknown>
    payments: Array<unknown>
    expense: Array<unknown>
    cost: Array<unknown>
    net: Array<unknown>
  }

  const EMPTY_MONEY: MoneyResp = { timeslots: [], income: [], payments: [], expense: [], cost: [], net: [] }
  const EMPTY_CRAWLERS: CrawlerResp = { timeslots: [], bots: [], series: {} }

  const CRAWLER_NAMES: Record<string, string> = {
    google: 'Google',
    bing: 'Bing',
    naver: 'Naver (Yeti)',
    yandex: 'Yandex',
    apple: 'Apple',
    other: 'Other Search',
  }
  const CRAWLER_COLORS: Record<string, string> = {
    google: '#338ced',
    bing: '#00a888',
    naver: '#d28e05',
    yandex: '#e76624',
    apple: '#e24d8b',
    other: '#9ca3af',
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
    observed?: number[]
    live?: boolean
    key: string
    label: string
    info?: string
    value: number | null
    secondaryValue?: number | null
    slotValues: Array<number | null>
    slotSecondary?: Array<number | null>
    restIndex?: number
    unit: ChartUnit
    currency?: string
    series: Array<{
      label: string
      color?: string
      area?: boolean
      layer?: 'main' | 'sub'
      currency?: string
      values: Array<number | null>
      slotLabels?: Array<string | null>
    }>
    diffValues?: Array<number | null>
    partial?: boolean[]
    dailyAvg?: boolean
    stacked?: boolean
    bars?: boolean
    barColor?: string
    negativeBarColor?: string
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
  const NEGATIVE_COLOR = '#ea580c'
  const SUB_LINE_COLOR = 'var(--color-a-gray-300)'
  const NOT_FOUND_COLOR = '#9ca3af'
  const SERVER_ERROR_COLOR = '#dc2626'
  const UNAVAILABLE_COLOR = '#ea580c'
  const RATE_LIMIT_COLOR = '#8b5cf6'
  const ACCENT_COLOR = '#d28e05'
  const LABEL_MODE = { hourly: 'hour', daily: 'date', monthly: 'month' } as const
  const TRAILING_HOUR = '10분마다 직전 1시간을 집계'
  const PHP_MEASURED_MIN_PERCENT = 70
  const PHP_ACTUAL_COLOR = '#7d7d7d'

  let loading = $state(true)
  let failed = $state<string | null>(null)

  const range = $derived((page.params.range ?? 'hourly') as Range)

  let observedRouteRange: string | null = null

  // The hovered slot, shared by the charts as its label: k8s has 10-minute slots on the hourly tab, the others hourly.
  let syncedHoverLabel = $state<string | null>(null)
  let gscHoverIndex = $state<number | null>(null)
  let gscIndexData = $state<GscIndexResp>(EMPTY_GSC_INDEX)
  let crawlerData = $state<CrawlerResp>(EMPTY_CRAWLERS)
  let moneyData = $state<MoneyResp>(EMPTY_MONEY)
  let data = $state<AnalyticsResp>(EMPTY)
  let gaData = $state<GaResp>(EMPTY_GA)
  let gscData = $state<GscResp>(EMPTY_GSC)
  let mwData = $state<MwStatisticsResp>(EMPTY_MW)
  let k8sData = $state<K8sResp>(EMPTY_K8S)
  let fetchVersion = 0

  const rangeTabs = $derived.by(() => [
    { value: 'hourly', label: 'Hourly', href: resolve('/tool/metric/[range]', { range: 'hourly' }) },
    { value: 'daily', label: 'Daily', href: resolve('/tool/metric/[range]', { range: 'daily' }) },
    { value: 'monthly', label: 'Monthly', href: resolve('/tool/metric/[range]', { range: 'monthly' }) },
  ])

  const labels = $derived.by(() => (range === 'hourly' ? data.timeslots : data.timeslots.map((v) => normalizeDateKey(v))))
  const labelsGa = $derived.by(() => (range === 'hourly' ? gaData.timeslots : gaData.timeslots.map((v) => normalizeDateKey(v))))
  const rows = $derived.by<RowDef[]>(() => buildRows(data))
  const gaRows = $derived.by<RowDef[]>(() => buildGaRows(gaData, data))
  const labelsGsc = $derived.by(() => (range === 'hourly' ? gscData.timeslots : gscData.timeslots.map((v) => normalizeDateKey(v))))
  const gscRows = $derived.by<RowDef[]>(() => buildGscRows(gscData))
  const gscSharesTimeAxis = $derived.by(() => sameLabels(labelsGsc, labels))
  const labelsGscIndex = $derived.by(() =>
    range === 'hourly' ? gscIndexData.timeslots : gscIndexData.timeslots.map((v) => normalizeDateKey(v)),
  )
  const gscIndexRows = $derived.by<RowDef[]>(() => buildGscIndexRows(gscIndexData))
  const labelsCrawlers = $derived.by(() =>
    range === 'hourly' ? crawlerData.timeslots : crawlerData.timeslots.map((v) => normalizeDateKey(v)),
  )
  const crawlerRows = $derived.by<RowDef[]>(() => buildCrawlerRows(crawlerData))
  const moneyRows = $derived.by<RowDef[]>(() => [...buildIncomeRows(moneyData), ...buildExpenseRows(moneyData), ...buildNetRows(moneyData)])
  const labelsMw = $derived.by(() => (range === 'hourly' ? mwData.timeslots : mwData.timeslots.map((v) => normalizeDateKey(v))))
  const mwRows = $derived.by<RowDef[]>(() => buildMwRows(mwData))
  const labelsK8s = $derived.by(() => (range === 'hourly' ? k8sData.timeslots : k8sData.timeslots.map((v) => normalizeDateKey(v))))
  const k8sRows = $derived.by<RowDef[]>(() => buildK8sRows(k8sData))
  const changes = $derived.by(() => (range === 'monthly' ? [] : buildChanges(k8sData, labelsK8s, range === 'hourly')))
  const ingressRows = $derived.by<RowDef[]>(() => buildIngressRows(k8sData, range))
  const varnishRows = $derived.by<RowDef[]>(() => buildVarnishRows(k8sData, range))
  const redisRows = $derived.by<RowDef[]>(() => buildRedisRows(k8sData))
  const visibleTimeslots = $derived.by(() => {
    if (data.timeslots.length > 0) return data.timeslots
    if (gaData.timeslots.length > 0) return gaData.timeslots
    if (gscData.timeslots.length > 0) return gscData.timeslots
    if (k8sData.timeslots.length > 0) return k8sData.timeslots
    return mwData.timeslots
  })

  async function fetchData(selectedRange: Range) {
    const version = ++fetchVersion
    void fetchGscIndex(selectedRange, version)
    void fetchCrawlers(selectedRange, version)
    void fetchMoney(selectedRange, version)
    loading = true
    failed = null

    const [[cfResp, cfErr], [gaResp, gaErr], [gscResp, gscErr], [mwResp, mwErr], [k8sResp, k8sErr]] = await Promise.all([
      httpy.get<AnalyticsResp>(`/api/stat/cf-analytics/${selectedRange}`),
      httpy.get<GaResp>(`/api/stat/ga/${selectedRange}`),
      httpy.get<GscResp>(`/api/stat/gsc/${selectedRange}`),
      httpy.get<MwStatisticsResp>(`/api/stat/mw-statistics/${selectedRange}`),
      httpy.get<K8sResp>(`/api/stat/k8s/${selectedRange === 'hourly' ? '10m' : selectedRange}`),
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

  // On the hourly tab the ratios cover the 24 hours ending with each hour (an hour has only about 8
  // inspections). It loads on its own so a failure leaves the section empty instead of failing the page.
  async function fetchGscIndex(selectedRange: Range, version: number) {
    const [resp, err] = await httpy.get<GscIndexResp>(`/api/stat/gsc/index/${selectedRange}`)
    if (version !== fetchVersion) return
    gscIndexData = err ? EMPTY_GSC_INDEX : normalizeGscIndexResp(resp)
  }

  // Cloudflare-verified search crawlers. Loads on its own like the Search Index section.
  async function fetchCrawlers(selectedRange: Range, version: number) {
    const [resp, err] = await httpy.get<Record<string, unknown>>(`/api/stat/cf-crawlers/${selectedRange}`)
    if (version !== fetchVersion) return
    crawlerData = err ? EMPTY_CRAWLERS : normalizeCrawlerResp(resp)
  }

  function buildIncomeRows(resp: MoneyResp): RowDef[] {
    const income = resp.income.map((v) => toNumber(v))
    if (income.every((v) => v == null)) return []
    const line = { label: 'Income', color: 'transparent', area: false, values: income }
    return [
      {
        key: 'income',
        label: 'Income',
        info: '광고 수익금(지급된 달 기준). 달러는 지급일 무렵의 환율과 수수료를 반영해 원화로 환산. 괄호 안은 실제 지급액. 대표값은 24개월 합계',
        value: income.reduce<number>((total, v) => total + (v ?? 0), 0),
        slotValues: income,
        partial: resp.partial,
        unit: 'money',
        currency: 'KRW',
        bars: true,
        series: [line],
        summary: [line, { label: 'Payments', currency: 'USD', values: resp.payments.map((v) => toNumber(v)) }],
      },
    ]
  }

  function buildExpenseRows(resp: MoneyResp): RowDef[] {
    const expense = resp.expense.map((v) => toNumber(v))
    if (expense.every((v) => v == null)) return []
    const line = { label: 'Expense', color: 'transparent', area: false, values: expense }
    return [
      {
        key: 'expense',
        label: 'Expense',
        info: 'Cloud 비용에 세금 10%를 더한 금액. 괄호 안은 세전 금액. 대표값은 24개월 합계',
        value: expense.reduce<number>((total, v) => total + (v ?? 0), 0),
        slotValues: expense,
        partial: resp.partial,
        unit: 'money',
        currency: 'KRW',
        bars: true,
        barColor: NEGATIVE_COLOR,
        series: [line],
        summary: [line, { label: 'Cost', currency: 'KRW', values: resp.cost.map((v) => toNumber(v)) }],
      },
    ]
  }

  async function fetchMoney(selectedRange: Range, version: number) {
    moneyData = EMPTY_MONEY
    if (selectedRange !== 'monthly') return
    const [resp, err] = await httpy.get<MoneyResp>('/api/stat/money/monthly')
    if (version !== fetchVersion || err || !resp) return
    moneyData = resp
  }

  function buildNetRows(resp: MoneyResp): RowDef[] {
    const net = resp.net.map((v) => toNumber(v))
    if (net.every((v) => v == null)) return []
    return [
      {
        key: 'net-income',
        label: 'Net Income',
        info: 'Income에서 Expense를 뺀 금액. 이번 달은 지금까지의 금액. 대표값은 24개월 합계',
        value: net.reduce<number>((total, v) => total + (v ?? 0), 0),
        slotValues: net,
        partial: resp.partial,
        unit: 'money',
        currency: 'KRW',
        bars: true,
        negativeBarColor: NEGATIVE_COLOR,
        series: [{ label: 'Net income', color: 'transparent', area: false, values: net }],
      },
    ]
  }

  function normalizeCrawlerResp(input: Record<string, unknown> | null): CrawlerResp {
    if (!input) return EMPTY_CRAWLERS
    const arr = (v: unknown) => (Array.isArray(v) ? v : [])
    const bots = arr(input.bots).map((v) => String(v))
    const series: Record<string, Array<unknown>> = {}
    for (const bot of bots) {
      for (const name of ['requests', 'forbidden_ratio', 'limited_ratio', 'not_found_ratio', 'unavailable_ratio', 'error_ratio']) {
        series[`${bot}_${name}`] = arr(input[`${bot}_${name}`])
      }
    }
    return {
      partial: normalizePartial(input.partial),
      observed_days: input.observed_days as CrawlerResp['observed_days'],
      timeslots: arr(input.timeslots).map((v) => String(v)),
      bots,
      series,
    }
  }

  // Requests of all crawlers, then per crawler the shares refused (403), rate limited (429), not found (404) and
  // failed (5xx, including Varnish's 503 over the backend cap).
  function buildCrawlerRows(resp: CrawlerResp): RowDef[] {
    const of = (key: string) => (resp.series[key] ?? []).map((v) => toNumber(v))
    const bots = resp.bots
      .map((bot) => ({
        bot,
        name: CRAWLER_NAMES[bot] ?? bot,
        color: CRAWLER_COLORS[bot] ?? NOT_FOUND_COLOR,
        requests: of(`${bot}_requests`),
      }))
      .filter(({ requests }) => requests.some((v) => v !== null && v > 0))
    if (bots.length === 0) return []
    const total = resp.timeslots.map((_, idx) => {
      const known = bots.map(({ requests }) => requests[idx]).filter((v) => v != null)
      return known.length > 0 ? known.reduce((a, b) => a + b, 0) : null
    })
    const rows: RowDef[] = [
      {
        key: 'crawler-requests',
        label: 'Requests',
        info: 'Cloudflare가 확인한 검색엔진 크롤러의 요청 수. 이름만 흉내 낸 봇은 제외',
        ...headline(total, undefined, false, resp.partial, resp.observed_days?.requests),
        unit: 'count',
        stacked: true,
        series: bots.map(({ name, color, requests }) => ({
          label: name,
          color,
          layer: 'main',
          values: requests.map((v, idx) => (total[idx] == null ? null : (v ?? 0))),
        })),
        summary: [{ label: 'Requests', values: total }],
      },
    ]
    for (const { bot, name, requests } of bots) {
      const kinds = [
        { label: 'Other 5xx', color: SERVER_ERROR_COLOR, values: of(`${bot}_error_ratio`) },
        { label: '503', color: UNAVAILABLE_COLOR, values: of(`${bot}_unavailable_ratio`) },
        { label: '429', color: RATE_LIMIT_COLOR, values: of(`${bot}_limited_ratio`) },
        { label: '403', color: DEFAULT_LINE_COLOR, values: of(`${bot}_forbidden_ratio`) },
        { label: '404', color: NOT_FOUND_COLOR, values: of(`${bot}_not_found_ratio`) },
      ]
      const errors = requests.map((n, idx) => (n == null ? null : kinds.reduce((sum, kind) => sum + (kind.values[idx] ?? 0), 0)))
      rows.push({
        key: `crawler-${bot}-ratios`,
        label: `${name} Fail%`,
        info: '403·404·429·5xx 응답 비율',
        ...headline(errors, undefined, false, resp.partial, resp.observed_days?.requests),
        unit: 'percent',
        stacked: true,
        series: kinds.map((kind) => ({ ...kind, layer: 'main' })),
        summary: [{ label: 'Total', values: errors }],
      })
    }
    return rows
  }

  function normalizeGscIndexResp(input: GscIndexResp | null): GscIndexResp {
    if (!input) return EMPTY_GSC_INDEX
    const arr = (v: unknown) => (Array.isArray(v) ? v : [])
    return {
      timeslots: arr(input.timeslots).map((v) => String(v)),
      partial: normalizePartial(input.partial),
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
    const row = (key: GscIndexKey, label: string, live = false, info?: string): RowDef => {
      const values = of(key)
      return {
        key: `gsc-index-${key}`,
        label,
        ...(info ? { info } : {}),
        ...headline(values, undefined, live, resp.partial),
        unit: 'count',
        series: [{ label, values }],
      }
    }
    const indexed = of('indexed_ratio')
    const read = resp.sitemap_last_downloaded ? new Date(resp.sitemap_last_downloaded) : null
    const readInfo =
      read && !Number.isNaN(read.getTime())
        ? `마지막으로 읽은 시각: ${read.toLocaleString('ko-KR', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })}`
        : undefined
    return [
      {
        key: 'gsc-index-status',
        label: 'Index Status',
        info: `무작위 표본 문서의 Google 색인 상태${range === 'hourly' ? ' (직전 24시간)' : ''}. 큰 숫자는 색인된 비율`,
        ...headline(indexed, undefined, false, resp.partial),
        unit: 'percent',
        stacked: true,
        series: [
          { label: 'Indexed', color: DEFAULT_LINE_COLOR, layer: 'main', values: indexed },
          { label: 'Crawled, not indexed', color: ACCENT_COLOR, layer: 'main', values: of('crawled_not_indexed_ratio') },
          { label: 'Discovered, not indexed', color: NOT_FOUND_COLOR, layer: 'main', values: of('discovered_not_indexed_ratio') },
        ],
        summary: [{ label: 'Indexed', values: indexed }],
      },
      row('inspected', 'Inspected Pages'),
      row('sitemap_submitted', 'Sitemap URLs', true, readInfo),
      row('sitemap_errors', 'Sitemap Errors', true),
    ]
  }

  function setRange(nextRange: string) {
    void goto(`${resolve('/tool/metric/[range]', { range: nextRange })}${page.url.search}`, { replace: true, reset: false })
  }

  function normalizePartial(input: unknown): boolean[] | undefined {
    return Array.isArray(input) ? input.map((v) => Boolean(v)) : undefined
  }

  function normalizeResp(input: AnalyticsResp | null): AnalyticsResp {
    if (!input) return EMPTY
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      partial: normalizePartial(input.partial),
      observed_days: input.observed_days,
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
      partial: normalizePartial(input.partial),
      prev_values: input.prev_values && typeof input.prev_values === 'object' ? input.prev_values : undefined,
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
      partial: normalizePartial(input.partial),
      active_users: Array.isArray(input.active_users) ? input.active_users : [],
      screen_page_views: Array.isArray(input.screen_page_views) ? input.screen_page_views : [],
      sessions: Array.isArray(input.sessions) ? input.sessions : [],
    }
  }

  function normalizeGscResp(input: GscResp | null): GscResp {
    if (!input) return EMPTY_GSC
    return {
      timeslots: Array.isArray(input.timeslots) ? input.timeslots.map((v) => String(v)) : [],
      partial: normalizePartial(input.partial),
      observed_days: input.observed_days,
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
      partial: normalizePartial(input.partial),
      observed_days: input.observed_days,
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
  // last measured one. The hourly tab marks zengine and varnish, the daily tab only varnish (zengine changes too often) and
  // the monthly tab nothing.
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
    const cfPeriod = range === 'hourly' ? '해당 시간' : range === 'daily' ? '해당 날짜' : '해당 월'
    const partial = resp.partial
    return [
      {
        key: 'total-requests',
        label: 'Requests',
        info: `${cfPeriod}의 전체 요청 수 합계 (UTC 기준)${range === 'monthly' ? '. 월간 원천값 우선, 일부 일자만 있으면 관측 합계 표시' : ''}`,
        ...headline(seriesOf(resp, 'sum_requests'), undefined, false, partial, resp.observed_days?.sum_requests),
        unit: 'count',
        dailyAvg: true,
        series: [{ label: 'Requests', values: seriesOf(resp, 'sum_requests') }],
      },
      {
        key: 'unique-visitors',
        label: 'Unique IPs',
        info: `Cloudflare가 집계한 ${cfPeriod}의 고유 IP 주소 수(봇·API 요청 포함, 실제 방문자 수와 다름, UTC 기준)`,
        ...headline(seriesOf(resp, 'uniq_uniques').map(roundOrNull), undefined, false, partial),
        unit: 'count',
        series: [{ label: 'Unique IPs', values: seriesOf(resp, 'uniq_uniques').map(roundOrNull) }],
      },
      {
        key: 'percent-cached',
        label: 'Requests Cached%',
        ...headline(percentCachedSeries(resp), undefined, false, partial, resp.observed_days?.sum_cachedRequests),
        unit: 'percent',
        series: [{ label: 'Requests Cached%', values: percentCachedSeries(resp) }],
      },
      {
        key: 'data-served',
        label: 'Cached Bytes',
        info: '캐시된 전송량 / 전체 전송량 (비율)',
        ...headline(
          seriesOf(resp, 'sum_cachedBytes'),
          seriesOf(resp, 'sum_bytes'),
          false,
          partial,
          eitherIncomplete(resp.observed_days?.sum_cachedBytes, resp.observed_days?.sum_bytes),
        ),
        unit: 'bytes',
        series: [
          { label: 'Data Cached', area: true, layer: 'main', values: seriesOf(resp, 'sum_cachedBytes') },
          { label: 'Data Served', color: SUB_LINE_COLOR, area: true, layer: 'sub', values: seriesOf(resp, 'sum_bytes') },
        ],
      },
      {
        key: 'search-engines',
        label: 'Search Engines',
        ...headline(shareSeries(resp, 'sum_ipClassMap', isSearchEngine), undefined, false, partial, resp.observed_days?.sum_ipClassMap),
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

  function isSearchEngine(key: string) {
    return key === 'searchEngine'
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

  function buildMwRows(resp: MwStatisticsResp): RowDef[] {
    const mainPages = seriesOfMw(resp, 'main_pages')
    const lt300 = percentOf(seriesOfMw(resp, 'main_lt300'), mainPages)
    const lt600 = percentOf(seriesOfMw(resp, 'main_lt600'), mainPages)
    const diffInfo = '각 기간의 마지막 관측값과 직전 기간의 마지막 관측값 사이의 증감. 진행 중인 기간은 지금까지의 증감'
    const partial = resp.partial
    return [
      {
        key: 'mw-pages',
        label: 'Pages',
        info: diffInfo,
        ...headline(seriesOfMw(resp, 'pages'), undefined, true, partial),
        unit: 'count',
        series: [{ label: 'Pages', values: seriesOfMw(resp, 'pages') }],
        diffValues: diffSeriesOfMw(resp, 'pages'),
      },
      {
        key: 'mw-articles',
        label: 'Articles',
        info: diffInfo,
        ...headline(seriesOfMw(resp, 'articles'), undefined, true, partial),
        unit: 'count',
        series: [{ label: 'Articles', values: seriesOfMw(resp, 'articles') }],
        diffValues: diffSeriesOfMw(resp, 'articles'),
      },
      {
        key: 'mw-edits',
        label: 'Edits',
        info: diffInfo,
        ...headline(seriesOfMw(resp, 'edits'), undefined, true, partial),
        unit: 'count',
        series: [{ label: 'Edits', values: seriesOfMw(resp, 'edits') }],
        diffValues: diffSeriesOfMw(resp, 'edits'),
      },
      {
        key: 'mw-images',
        label: 'Images',
        info: diffInfo,
        ...headline(seriesOfMw(resp, 'images'), undefined, true, partial),
        unit: 'count',
        series: [{ label: 'Images', values: seriesOfMw(resp, 'images') }],
        diffValues: diffSeriesOfMw(resp, 'images'),
      },
      {
        key: 'mw-users',
        label: 'Users',
        info: diffInfo,
        ...headline(seriesOfMw(resp, 'users'), undefined, true, partial),
        unit: 'count',
        series: [{ label: 'Users', values: seriesOfMw(resp, 'users') }],
        diffValues: diffSeriesOfMw(resp, 'users'),
      },
      {
        key: 'mw-activeusers',
        label: 'Active Users',
        ...headline(seriesOfMw(resp, 'activeusers'), undefined, true, partial),
        unit: 'count',
        series: [{ label: 'Active Users', values: seriesOfMw(resp, 'activeusers') }],
      },
      {
        key: 'mw-jobs',
        label: 'Jobs',
        info: `대기 중인 백그라운드 작업 수${range === 'monthly' ? ' (일별 평균)' : ''}`,
        ...headline(seriesOfMw(resp, 'jobs'), undefined, range !== 'monthly', partial),
        unit: 'count',
        series: [{ label: 'Jobs', values: seriesOfMw(resp, 'jobs') }],
      },
      {
        key: 'mw-short-articles',
        label: 'Short Articles',
        ...headline(lt600, undefined, true, partial),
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
    const partial = resp.partial
    const views = seriesOfGa(resp, 'screen_page_views')
    const users = seriesOfGa(resp, 'active_users').map(roundOrNull)
    const key = (slot: string) => (range === 'hourly' ? slot : normalizeDateKey(slot))
    const { views: cfViews, partial: ratioPartial } = alignViews(
      resp.timeslots.map(key),
      cf.timeslots.map(key),
      seriesOf(cf, 'sum_pageViews'),
      partial,
      cf.partial,
      cf.observed_days?.sum_pageViews,
    )
    const activeInfo =
      range === 'hourly'
        ? '해당 시간 동안 활동한 고유 사용자 수 (UTC 기준)'
        : range === 'daily'
          ? '해당 날짜에 활동한 고유 사용자 수 (DAU, Asia/Seoul 기준)'
          : 'GA4가 집계한 해당 월의 활성 사용자 수 (MAU, Asia/Seoul 기준)'
    return [
      {
        key: 'ga-active-users',
        label: 'Active Users',
        info: activeInfo,
        ...headline(users, undefined, false, partial),
        unit: 'count',
        series: [{ label: 'Active Users', values: users }],
      },
      {
        key: 'ga-views',
        label: 'Views, Sessions',
        info: range === 'monthly' ? 'GA4 달력 월 기준 조회수 및 세션 (Asia/Seoul 기준)' : 'GA4 조회수 및 세션',
        ...headline(views, undefined, false, partial),
        unit: 'count',
        series: [
          { label: 'Views', values: views, layer: 'main' },
          { label: 'Sessions', values: seriesOfGa(resp, 'sessions'), color: SUB_LINE_COLOR, area: false, layer: 'sub' },
        ],
      },
      {
        key: 'ga-coverage',
        label: 'GA / CF Views',
        info:
          range === 'hourly'
            ? 'Cloudflare 페이지뷰 대비 GA 조회수 비율'
            : 'Cloudflare 페이지뷰 대비 GA 조회수 비율 (GA Asia/Seoul · CF UTC 간 9시간 경계 차이)',
        ...headline(ratioSeries(views, cfViews), undefined, false, ratioPartial),
        unit: 'percent',
        series: [{ label: 'GA / CF Views', values: ratioSeries(views, cfViews) }],
      },
    ]
  }

  function buildGscRows(resp: GscResp): RowDef[] {
    const partial = resp.partial
    return [
      {
        key: 'gsc-clicks',
        label: 'Clicks',
        ...headline(seriesOfGsc(resp, 'clicks'), undefined, false, partial, resp.observed_days?.clicks),
        unit: 'count',
        dailyAvg: true,
        series: [{ label: 'Clicks', values: seriesOfGsc(resp, 'clicks') }],
      },
      {
        key: 'gsc-impressions',
        label: 'Impressions',
        ...headline(seriesOfGsc(resp, 'impressions'), undefined, false, partial, resp.observed_days?.impressions),
        unit: 'count',
        dailyAvg: true,
        series: [{ label: 'Impressions', values: seriesOfGsc(resp, 'impressions') }],
      },
      {
        key: 'gsc-ctr',
        label: 'CTR',
        ...headline(seriesOfGsc(resp, 'ctr'), undefined, false, partial, resp.observed_days?.ctr),
        unit: 'percent',
        series: [{ label: 'CTR', values: seriesOfGsc(resp, 'ctr') }],
      },
      {
        key: 'gsc-position',
        label: 'Position',
        ...headline(seriesOfGsc(resp, 'position'), undefined, false, partial, resp.observed_days?.position),
        unit: 'rank',
        series: [{ label: 'Position', values: seriesOfGsc(resp, 'position') }],
      },
    ]
  }

  function usageRow(key: string, label: string, unit: ChartUnit, kind: 'cpu' | 'memory', resp: K8sResp): RowDef {
    const node = seriesOfK8s(resp, `node_${kind}_usage`)
    const limit = seriesOfK8s(resp, `node_${kind}_allocatable`)
    return {
      key,
      label,
      ...k8sHeadline(node, limit),
      unit,
      series: [
        { label: 'Nodepool', area: true, layer: 'main', values: node },
        { label: 'Namespace', color: ACCENT_COLOR, area: false, layer: 'main', values: seriesOfK8s(resp, `pod_${kind}_usage`) },
        { label: 'Allocatable', color: SUB_LINE_COLOR, area: true, layer: 'sub', values: limit },
      ],
      summary: [
        { label: 'Nodepool', values: node },
        { label: 'Allocatable', values: limit },
      ],
    }
  }

  function buildK8sRows(resp: K8sResp): RowDef[] {
    return [
      usageRow('k8s-cpu', 'CPU', 'cores', 'cpu', resp),
      usageRow('k8s-memory', 'Memory', 'bytes', 'memory', resp),
      ...buildPhpRows(resp),
      {
        key: 'k8s-pvc-storage',
        label: 'PVC Storage',
        ...headline(seriesOfK8s(resp, 'pvc_storage_usage'), seriesOfK8s(resp, 'pvc_storage_capacity'), true, resp.partial),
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
        label: 'Docker Size',
        ...headline(seriesOfK8s(resp, 'docker_system_size'), undefined, true, resp.partial),
        unit: 'bytes',
        series: [{ label: 'Docker Size', area: true, values: seriesOfK8s(resp, 'docker_system_size') }],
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
    return [
      {
        key: 'php-cpu',
        label: 'PHP CPU',
        info: '요청 종류별 CPU 합계와 PHP 컨테이너 전체 CPU. 괄호 안은 측정된 비율이며, 낮으면 일부 요청이 집계되지 않은 것. POST edit는 문서 저장 요청(API로 저장한 것 포함)',
        ...k8sHeadline(cpu, actual),
        unit: 'cores',
        stacked: true,
        series: [
          ...kinds.map((k) => ({ label: k.label, color: k.color, layer: 'main' as const, values: k.cpu })),
          { label: 'Container', color: PHP_ACTUAL_COLOR, area: false, layer: 'sub', values: actual },
        ],
        summary: [
          { label: 'Requests', values: cpu },
          { label: 'Container', values: actual },
        ],
        notes: percentOf(cpu, actual).map((v) => (v != null && v < PHP_MEASURED_MIN_PERCENT ? '측정률 낮음' : null)),
      },
      {
        key: 'php-requests',
        label: 'PHP Requests / h',
        info: {
          hourly: '10분 동안의 요청 수를 시간당으로 환산한 비율',
          daily: '시간당 요청 수의 하루 평균 (UTC 기준)',
          monthly: '시간당 요청 수의 일별 평균 (UTC 기준)',
        }[range],
        ...k8sHeadline(requests),
        unit: 'count',
        stacked: true,
        series: kinds.map((k) => ({ label: k.label, color: k.color, layer: 'main', values: k.requests.map(roundOrNull) })),
        summary: [{ label: 'Requests', values: requests.map(roundOrNull) }],
      },
      {
        key: 'php-cpu-per-request',
        label: 'PHP CPU / Req',
        info: '요청 1건당 평균 PHP CPU 시간',
        ...k8sHeadline(each),
        unit: 'ms',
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

  // Hourly points are counts over the trailing hour of each 10-minute slot; the others are totals of the day or month.
  // A day's p95 is the median of its hourly p95s, a month's the median of its days (the histograms are not kept).
  function buildIngressRows(resp: K8sResp, unit: Range): RowDef[] {
    const requests = seriesOfK8s(resp, 'origin_requests')
    const rejected = percentOf(seriesOfK8s(resp, 'origin_rejected'), requests)
    const errors = seriesOfK8s(resp, 'origin_5xx')
    const shed = seriesOfK8s(resp, 'origin_shed').map((v, idx) => (v == null || errors[idx] == null ? null : Math.min(v, errors[idx])))
    const other = errors.map((v, idx) => (v == null ? null : v - (shed[idx] ?? 0)))
    const failed = percentOf(errors, requests)
    const rounded = requests.map((v) => (v == null ? null : Math.round(v)))
    const p95 = seriesOfK8s(resp, 'origin_p95_ms').map((v) => (v == null ? null : Math.round(v)))
    return [
      {
        key: 'ingress-requests',
        label: 'Requests',
        info: k8sTotalInfo('Ingress가 받은 요청 수'),
        ...k8sHeadline(rounded, undefined, 'origin_requests'),
        dailyAvg: true,
        unit: 'count',
        series: [{ label: 'Requests', values: rounded }],
      },
      {
        key: 'ingress-errors',
        label: 'Fail%',
        info: withK8sWindow('403·429·5xx 응답 비율. 503과 5xx를 관측한 날짜가 다르면 나누지 않고 5xx로 표시'),
        ...k8sHeadline(sumOf(failed, rejected), undefined, 'origin_requests'),
        unit: 'percent',
        stacked: true,
        series: [
          {
            label: 'Other 5xx',
            color: SERVER_ERROR_COLOR,
            layer: 'main',
            values: percentOf(other, requests),
            slotLabels: shed.map((v) => (v == null ? '5xx' : null)),
          },
          { label: '503 (shed)', color: UNAVAILABLE_COLOR, layer: 'main', values: percentOf(shed, requests) },
          { label: '403·429', color: DEFAULT_LINE_COLOR, layer: 'main', values: rejected },
        ],
        summary: [{ label: 'Total', values: sumOf(failed, rejected) }],
      },
      latencyRow('ingress-p95', 'p95 Latency', '요청의 95%가 끝나는 시간', p95, unit),
    ]
  }

  // Load shedding applies to anonymous page fetches only, so its base is the anonymous backend demand.
  // Backend errors are failed fetches other than load shedding plus 5xx responses from the backend.
  function buildVarnishRows(resp: K8sResp, unit: Range): RowDef[] {
    const hits = seriesOfK8s(resp, 'cache_hits')
    const misses = seriesOfK8s(resp, 'cache_misses')
    const shed = seriesOfK8s(resp, 'anon_shed')
    const anon = seriesOfK8s(resp, 'anon_backend_requests')
    const crawlerShed = seriesOfK8s(resp, 'crawler_shed')
    const anonRatio = percentOf(shed, sumOf(anon, shed))
    const crawlerRatio = percentOf(crawlerShed, sumOf(seriesOfK8s(resp, 'crawler_requests'), crawlerShed))
    const shedObserved = eitherIncomplete(resp.observed_days?.anon_shed, resp.observed_days?.crawler_shed)
    const anonPeak = seriesOfK8s(resp, 'anon_conn_peak')
    const crawlerPeak = seriesOfK8s(resp, 'crawler_conn_peak')
    const backendP95 = seriesOfK8s(resp, 'backend_p95_ms').map((v) => (v == null ? null : Math.round(v)))
    return [
      ratioRow('varnish-cache-hit', 'cache_hits', 'Cache Hit%', percentOf(hits, sumOf(hits, misses)), '캐시에서 바로 응답한 비율'),
      {
        key: 'varnish-shed',
        label: 'Shed%',
        info: withK8sWindow('연결 한도 초과로 거절한 비율 (503)'),
        ...headline(anonRatio, undefined, range === 'hourly', resp.partial, shedObserved),
        unit: 'percent',
        series: [
          { label: 'Anon', layer: 'main', values: anonRatio },
          { label: 'Crawler', color: ACCENT_COLOR, area: false, layer: 'sub', values: crawlerRatio },
        ],
      },
      connRow('varnish-anon-conn', 'Anon Conn', anonPeak, seriesOfK8s(resp, 'anon_conn_limit')),
      connRow('varnish-crawler-conn', 'Crawler Conn', crawlerPeak, seriesOfK8s(resp, 'crawler_conn_limit')),
      ratioRow(
        'varnish-backend-error',
        'backend_requests',
        'Error%',
        percentOf(seriesOfK8s(resp, 'backend_errors'), seriesOfK8s(resp, 'backend_requests')),
        '연결 실패 및 백엔드 5xx 비율 (503 shed 제외)',
      ),
      latencyRow('varnish-backend-p95', 'p95 Latency', '캐시에 없는 요청의 95%가 끝나는 시간', backendP95, unit),
    ]
  }

  function buildRedisRows(resp: K8sResp): RowDef[] {
    const hits = seriesOfK8s(resp, 'redis_volatile_hits')
    const misses = seriesOfK8s(resp, 'redis_volatile_misses')
    const evicted = seriesOfK8s(resp, 'redis_volatile_evicted_keys').map((v) => (v == null ? null : Math.round(v)))
    return [
      {
        key: 'redis-persist-memory',
        label: 'Persist Memory',
        ...k8sHeadline(seriesOfK8s(resp, 'redis_persist_memory_used'), seriesOfK8s(resp, 'redis_persist_memory_max')),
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
        ...k8sHeadline(seriesOfK8s(resp, 'redis_volatile_memory_used'), seriesOfK8s(resp, 'redis_volatile_memory_max')),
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
      ratioRow('redis-volatile-hit', 'redis_volatile_hits', 'Volatile Hit%', percentOf(hits, sumOf(hits, misses)), 'volatile 캐시 적중률'),
      {
        key: 'redis-volatile-evicted',
        label: 'Evicted Keys',
        info: k8sTotalInfo('volatile 캐시에서 밀려난 키 수'),
        ...k8sHeadline(evicted, undefined, 'redis_volatile_evicted_keys'),
        dailyAvg: true,
        unit: 'count',
        series: [{ label: 'Evicted Keys', values: evicted }],
      },
    ]
  }

  // The limit is each backend's .max_connections, read from the VCL by varnish-config-exporter.
  function connRow(key: string, label: string, peak: Array<number | null>, limit: Array<number | null>): RowDef {
    return {
      key,
      label,
      info: {
        hourly: '10분마다 측정한 직전 1시간의 최대 동시 연결 수와 해당 시점의 연결 한도',
        daily: '하루 중 최대 동시 연결 수와 연결 한도 (UTC 기준)',
        monthly: '일별 최대 동시 연결 수와 연결 한도의 월 중앙값 (UTC 기준)',
      }[range],
      ...k8sHeadline(peak, limit),
      unit: 'count',
      series: [
        { label: 'Peak', area: true, layer: 'main', values: peak },
        { label: 'Limit', color: SUB_LINE_COLOR, area: false, layer: 'sub', values: limit },
      ],
    }
  }

  function ratioRow(key: string, metric: string, label: string, values: Array<number | null>, info: string): RowDef {
    return {
      key,
      label,
      info: withK8sWindow(info),
      ...k8sHeadline(values, undefined, metric),
      unit: 'percent',
      series: [{ label, values }],
    }
  }

  function latencyRow(key: string, label: string, meaning: string, values: Array<number | null>, unit: Range): RowDef {
    const info = withK8sWindow(meaning + { hourly: '', daily: ' (시간별 중앙값)', monthly: ' (일별 중앙값)' }[unit])
    return { key, label, info, ...k8sHeadline(values), unit: 'ms', series: [{ label, values }] }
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

  function withK8sWindow(meaning: string) {
    return range === 'hourly' ? `${meaning}. ${TRAILING_HOUR}` : meaning
  }

  function k8sTotalInfo(meaning: string) {
    const period = {
      hourly: `${TRAILING_HOUR}한 합계라 이웃한 점끼리 기간이 겹침`,
      daily: '해당 날짜의 합계 (UTC 기준)',
      monthly: '해당 월의 합계 (UTC 기준). 일부 날짜만 있으면 관측 합계',
    }[range]
    return `${meaning}. ${period}`
  }

  function k8sHeadline(values: Array<number | null>, secondary?: Array<number | null>, metric?: string) {
    return headline(values, secondary, range === 'hourly', k8sData.partial, metric ? k8sData.observed_days?.[metric] : undefined)
  }

  function seriesOf(resp: AnalyticsResp, key: MetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function seriesOfGa(resp: GaResp, key: GaMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function seriesOfGsc(resp: GscResp, key: GscMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function seriesOfMw(resp: MwStatisticsResp, key: MwMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function seriesOfK8s(resp: K8sResp, key: K8sMetricKey): Array<number | null> {
    const src = resp[key] ?? []
    return resp.timeslots.map((_, idx) => toNumber(src[idx] ?? null))
  }

  function diffSeriesOfMw(resp: MwStatisticsResp, key: MwMetricKey): Array<number | null> {
    const base = seriesOfMw(resp, key)
    const prevFirst = toNumber(resp.prev_values?.[key] ?? null)
    return differences(base, prevFirst)
  }

  function formatSignedCount(value: number | null | undefined) {
    if (typeof value !== 'number' || !Number.isFinite(value)) return null
    const sign = value > 0 ? '+' : value < 0 ? '-' : ''
    return `${sign}${fmtCount(Math.abs(value))}`
  }

  function percentCachedSeries(resp: AnalyticsResp): Array<number | null> {
    return resp.timeslots.map((_, idx) => {
      const requests = toNumber(resp.sum_requests[idx] ?? null)
      const cached = toNumber(resp.sum_cachedRequests[idx] ?? null)
      if (requests == null || requests <= 0 || cached == null) return null
      return (cached / requests) * 100
    })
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
    if (compact.length === 6) return `${compact.slice(0, 4)}.${Number(compact.slice(4))}`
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

  function formatStatValue(value: number | null, unit: ChartUnit, currency = '') {
    if (unit === 'ms') return value == null ? '-' : value >= 1000 ? `${stripZero((value / 1000).toFixed(1))}s` : `${Math.round(value)}ms`
    if (unit === 'cores') return value == null ? '-' : `${Math.round(value * 1000)}m`
    if (unit === 'money') return value == null ? '-' : value.toLocaleString('en-US', { style: 'currency', currency })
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

  // Labels are sorted RFC3339 times (hourly), YYYY-MM-DD dates (daily) or YYYY-MM months (monthly), so a chart shows its last slot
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
    if (chartLabels.length === 0) return []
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
    {#snippet rowHead(row: RowDef, rowLabels: string[], hovered: number | null)}
      {@const idx = hovered ?? row.restIndex ?? null}
      {@const value = hovered == null ? row.value : (row.slotValues[hovered] ?? null)}
      {@const secondary = hovered == null ? row.secondaryValue : row.slotSecondary?.[hovered]}
      {@const provisional = !row.live && isProvisional(idx, row.partial, row.observed)}
      {@const diff = row.diffValues && idx != null ? formatSignedCount(row.diffValues[idx] ?? null) : null}
      <aside class="flex items-baseline justify-between gap-2">
        <div class="relative flex min-w-0 items-center gap-1 text-a-gray-500">
          {#if row.info}
            <InfoTip label={row.label} text={row.info} />
          {:else}
            <span class="truncate">{row.label}</span>
          {/if}
        </div>
        <div class="shrink-0 text-[1.1rem] font-bold tabular-nums">
          {#if hovered != null}
            <span class="mr-1 text-[0.9rem] font-medium text-a-gray-500">
              {range === 'hourly' ? formatHourLabel(rowLabels[hovered]) : formatDateLabel(rowLabels[hovered])}
            </span>
          {/if}
          <span class={{ 'opacity-60': provisional }}>{formatStatValue(value, row.unit, row.currency)}</span>
          {#if row.diffValues && diff != null}
            <span
              class={[
                'ml-1 text-[0.9rem] font-medium',
                diff.startsWith('-') ? 'text-a-red-700' : 'text-a-gray-500',
                row.partial?.[idx ?? -1] && 'opacity-60',
              ]}
            >
              {diff}
            </span>
          {:else if row.slotSecondary}
            <span class={['text-[0.9rem] font-medium text-a-gray-500', provisional && 'opacity-60']}>
              / {formatStatValue(secondary ?? null, row.unit)} ({formatUsagePercent(value, secondary)})
            </span>
          {/if}
        </div>
      </aside>
    {/snippet}

    {#snippet statSection(title: string, sectionRows: RowDef[], sectionLabels: string[], first = false)}
      <section class={first ? undefined : 'mt-8'}>
        <h3 class="mb-1 mt-0 rounded bg-a-gray-100 px-2 py-1 text-base font-normal text-a-gray-500">{title}</h3>
        <div class="grid grid-cols-1 gap-x-8 md:grid-cols-2">
          {#each sectionRows as row (row.key)}
            <div class="border-t border-a-gray-200 pb-1 pt-2">
              {@render rowHead(row, sectionLabels, hoverIndexIn(sectionLabels))}

              <LineChart
                height={64}
                title={row.label}
                labels={sectionLabels}
                unit={row.unit}
                color={DEFAULT_LINE_COLOR}
                currency={row.currency}
                fillArea={row.series.length === 1}
                showRatioPercent={row.secondaryValue !== undefined}
                selectedLabelMode={LABEL_MODE[range]}
                hoveredIndex={hoverIndexIn(sectionLabels)}
                onHoverIndex={(index) => {
                  setHover(sectionLabels, index)
                }}
                series={row.series}
                stacked={row.stacked}
                barValues={row.bars ? row.series[0].values : null}
                negativeBarColor={row.negativeBarColor}
                barColor={row.barColor ?? DEFAULT_LINE_COLOR}
                summary={row.summary}
                notes={row.notes}
                restIndex={row.restIndex}
                partial={row.partial}
                observed={row.observed}
                showDailyAvg={row.dailyAvg}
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
      <div class="grid grid-cols-1 gap-x-8 md:grid-cols-2">
        {#each gscRows as row (row.key)}
          <div class="border-t border-a-gray-200 pb-1 pt-2">
            {@render rowHead(row, labelsGsc, gscSharesTimeAxis ? hoverIndexIn(labelsGsc) : gscHoverIndex)}

            <LineChart
              height={64}
              title={row.label}
              labels={labelsGsc}
              unit={row.unit}
              color={DEFAULT_LINE_COLOR}
              selectedLabelMode={LABEL_MODE[range]}
              hoveredIndex={gscSharesTimeAxis ? hoverIndexIn(labelsGsc) : gscHoverIndex}
              markers={gscSharesTimeAxis ? markersIn(labelsGsc) : []}
              onHoverIndex={(index) => {
                if (gscSharesTimeAxis) setHover(labelsGsc, index)
                else gscHoverIndex = index
              }}
              partial={row.partial}
              observed={row.observed}
              showDailyAvg={row.dailyAvg}
              series={row.series}
            />
          </div>
        {/each}
      </div>
    </section>

    {@render statSection('Search Index', gscIndexRows, labelsGscIndex)}

    {@render statSection('Search Crawlers', crawlerRows, labelsCrawlers)}

    <section class="mt-8">
      <h3 class="mb-1 mt-0 rounded bg-a-gray-100 px-2 py-1 text-base font-normal text-a-gray-500">MediaWiki</h3>
      <div class="grid grid-cols-1 gap-x-8 md:grid-cols-2">
        {#each mwRows as row (row.key)}
          <div class="border-t border-a-gray-200 pb-1 pt-2">
            {@render rowHead(row, labelsMw, hoverIndexIn(labelsMw))}

            <LineChart
              height={64}
              title={row.label}
              labels={labelsMw}
              unit={row.unit}
              color={DEFAULT_LINE_COLOR}
              fillArea={!row.diffValues}
              selectedLabelMode={LABEL_MODE[range]}
              hoveredIndex={hoverIndexIn(labelsMw)}
              markers={markersIn(labelsMw)}
              onHoverIndex={(index) => {
                setHover(labelsMw, index)
              }}
              series={row.diffValues ? [{ label: `${row.label} change`, color: 'transparent', values: row.diffValues }] : row.series}
              restIndex={row.restIndex}
              partial={row.partial}
              observed={row.observed}
              totals={row.diffValues ? row.series[0].values : null}
              barValues={row.diffValues ?? null}
              negativeBarColor={row.diffValues ? NEGATIVE_COLOR : null}
              barColor={DEFAULT_LINE_COLOR}
            />
          </div>
        {/each}
      </div>
    </section>

    {#if moneyRows.length > 0}
      {@render statSection('Income & Expense', moneyRows, moneyData.timeslots)}
    {/if}
  {/if}
</div>

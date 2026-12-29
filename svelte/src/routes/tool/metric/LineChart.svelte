<svelte:options runes={true} />

<script lang="ts">
  import 'uplot/dist/uPlot.min.css'

  import { onDestroy, onMount } from 'svelte'
  import uPlot from 'uplot'

  import { daysInMonth, slotStatus } from './period'
  import { formatDateLabel, formatHourLabel } from './slotLabel'

  type Unit = 'count' | 'bytes' | 'cores' | 'percent' | 'rank' | 'money' | 'ms'

  interface LineSeries {
    label: string
    color?: string
    area?: boolean
    layer?: 'main' | 'sub'
    currency?: string
    values: Array<number | null>
  }

  interface ValueRow {
    line: LineSeries
    value: number | null
    change?: boolean
  }

  // A change drawn as a dashed vertical line at a slot; its name shows while that slot is hovered.
  interface Marker {
    index: number
    label: string
  }

  interface Props {
    title: string
    labels: string[]
    unit: Unit
    series: LineSeries[]
    barValues?: Array<number | null> | null
    barColor?: string
    negativeBarColor?: string | null
    color?: string
    fillArea?: boolean
    showRatioPercent?: boolean
    currency?: string
    height?: number
    hoveredIndex?: number | null
    onHoverIndex?: (index: number | null) => void
    selectedLabelMode?: 'date' | 'hour' | 'month'
    markers?: Marker[]
    // Draws the main series on top of each other, in order, with the others as lines above them.
    stacked?: boolean
    // What the hover label shows instead of the series; the series are listed in the legend.
    summary?: LineSeries[] | null
    notes?: Array<string | null>
    totals?: Array<number | null> | null
    restIndex?: number | null
    partial?: boolean[]
    observed?: number[]
    showDailyAvg?: boolean
  }

  const {
    title,
    labels,
    unit,
    series,
    barValues = null,
    barColor = '#0891b2',
    negativeBarColor = null,
    color = '#0891b2',
    fillArea = true,
    showRatioPercent = false,
    currency = '',
    height = 80,
    hoveredIndex = null,
    onHoverIndex,
    selectedLabelMode = 'date',
    markers = [],
    stacked = false,
    summary = null,
    notes = [],
    totals = null,
    restIndex = null,
    partial = [],
    observed = [],
    showDailyAvg = false,
  }: Props = $props()

  const TOTAL_COLOR = '#7d7d7d'
  const OPEN_BAND = 'rgba(120, 120, 120, 0.12)'
  const INCOMPLETE_BAND = 'rgba(217, 119, 6, 0.2)'

  let hostEl = $state<HTMLDivElement | null>(null)
  let chartEl = $state<HTMLDivElement | null>(null)
  let valueLabelEl = $state<HTMLDivElement | null>(null)
  let grayStrokeProbeEl = $state<HTMLSpanElement | null>(null)
  let grayFillProbeEl = $state<HTMLSpanElement | null>(null)
  let chart = $state<uPlot | null>(null)
  let resizeObserver = $state<ResizeObserver | null>(null)
  let themeObserver = $state<MutationObserver | null>(null)
  let width = $state(0)
  let renderedSignature = $state('')
  let applyingExternalSync = $state(false)
  let pointerInside = $state(false)
  let valueLabelX = $state(0)
  let valueLabelY = $state(0)
  let destroyed = false

  const renderedSeries = $derived.by(() =>
    [...series].sort((a, b) => (Number(a.layer === 'main') - Number(b.layer === 'main')) * (stacked ? -1 : 1)),
  )
  const stackCount = $derived.by(() => (stacked ? series.filter((line) => line.layer === 'main').length : 0))

  const structureSignature = $derived.by(
    () =>
      `${unit}::${renderedSeries.map((s) => `${s.label}:${s.color ?? color}:${s.area ?? fillArea}:${s.layer ?? ''}`).join('|')}::${barColor}::${barValues ? barValues.length : 0}::${negativeBarColor ?? ''}::${stackCount}::${totals ? 'totals' : ''}`,
  )

  const hasAnyData = $derived.by(() => series.some((line) => line.values.some((v) => typeof v === 'number' && Number.isFinite(v))))

  const selectedIdx = $derived.by(() => {
    if (hoveredIndex == null) return null
    if (hoveredIndex < 0 || hoveredIndex >= labels.length) return null
    return hoveredIndex
  })

  const selectedTotal = $derived.by(() => (selectedIdx == null ? null : toNumber(totals?.[selectedIdx] ?? null)))

  const valueLabelVisible = $derived.by(() => {
    if (selectedIdx == null || !pointerInside) return false
    return selectedTotal != null || series.some((line) => toNumber(line.values[selectedIdx] ?? null) !== null)
  })

  const selectedLabel = $derived.by(() => {
    if (selectedIdx == null) return '-'
    const label = labels[selectedIdx]
    return selectedLabelMode === 'hour' ? formatHourLabel(label) : formatDateLabel(label)
  })

  const selectedMarker = $derived.by(() => (selectedIdx == null ? null : (markers.find((m) => m.index === selectedIdx)?.label ?? null)))
  const selectedIsPartial = $derived.by(() => selectedIdx != null && Boolean(partial[selectedIdx]))
  const selectedIsIncomplete = $derived(selectedIdx != null && Boolean(observed[selectedIdx]))
  const selectedStatus = $derived(selectedIdx == null ? '' : slotStatus(labels[selectedIdx], selectedIsPartial, observed[selectedIdx]))
  const selectedDailyAvg = $derived.by(() => {
    if (
      !showDailyAvg ||
      selectedLabelMode !== 'month' ||
      selectedIdx == null ||
      selectedIsPartial ||
      selectedIsIncomplete ||
      tooltipRows.length !== 1
    )
      return null
    const val = tooltipRows[0]?.value ?? null
    if (val == null || (unit !== 'count' && unit !== 'bytes')) return null
    const label = labels[selectedIdx] ?? ''
    const days = daysInMonth(label)
    if (!days) return null
    const avg = val / days
    return (unit === 'count' ? avg.toLocaleString('en-US', { maximumFractionDigits: avg >= 100 ? 0 : 1 }) : formatValue(avg)) + '/day'
  })

  const tooltipRows = $derived.by(() => {
    if (selectedIdx == null) return [] as Array<{ line: LineSeries; value: number | null }>
    return (summary ?? series).map((line) => ({
      line,
      value: toNumber(line.values[selectedIdx] ?? null),
    }))
  })

  function totalRows(idx: number): ValueRow[] {
    return [
      { line: { label: 'Total', color: TOTAL_COLOR, values: [] }, value: toNumber(totals?.[idx] ?? null) },
      { line: { label: 'Change', color: barColor, values: [] }, value: toNumber(series[0]?.values[idx] ?? null), change: true },
    ]
  }

  const hasLegend = $derived(totals != null || series.length > (showRatioPercent && !stacked ? 2 : 1))

  const latestIdx = $derived.by(() => {
    let idx = restIndex ?? labels.length - 1
    if (restIndex == null && !totals) while (idx > 0 && series.every((line) => toNumber(line.values[idx] ?? null) == null)) idx -= 1
    return idx
  })

  function rowsAt(idx: number): ValueRow[] {
    if (totals) return totalRows(idx)
    return series.map((line) => ({ line, value: toNumber(line.values[idx] ?? null) }))
  }

  // The legend follows the hovered slot, else shows the headline's slot or the last one with data.
  const legendRows = $derived(hasLegend ? rowsAt(selectedIdx ?? latestIdx) : [])

  const legendWidths = $derived.by(() => {
    const widths: number[] = []
    if (!hasLegend) return widths
    for (let idx = 0; idx < labels.length; idx += 1) {
      rowsAt(idx).forEach((row, i) => {
        widths[i] = Math.max(widths[i] ?? 0, legendValue(row).length)
      })
    }
    return widths
  })

  const listRows = $derived.by<ValueRow[]>(() => {
    if (!pointerInside || selectedIdx == null || !hasLegend) return []
    const rows = rowsAt(selectedIdx).filter((row) => row.value != null)
    if (totals) return rows
    if (!stacked) return rows.sort((a, b) => (b.value ?? 0) - (a.value ?? 0))
    return [...rows.filter((row) => row.line.layer !== 'main'), ...rows.filter((row) => row.line.layer === 'main').reverse()]
  })

  const selectedNote = $derived.by(() => (selectedIdx == null ? null : (notes[selectedIdx] ?? null)))

  function formatValue(value: number | null, valueCurrency = currency) {
    if (value == null) return '-'

    if (unit === 'cores') return `${Math.round(value * 1000)}m`
    if (unit === 'ms') return value >= 1000 ? `${stripZero((value / 1000).toFixed(1))}s` : `${Math.round(value)}ms`
    if (unit === 'money') return value.toLocaleString('en-US', { style: 'currency', currency: valueCurrency })

    if (unit === 'percent') {
      return `${value.toFixed(1)}%`
    }

    if (unit === 'bytes') {
      const units = ['B', 'Ki', 'Mi', 'Gi', 'Ti']
      let n = value
      let u = 0
      while (n >= 1024 && u < units.length - 1) {
        n /= 1024
        u += 1
      }
      return `${stripZero(n.toFixed(1))}${units[u]}`
    }

    if (unit === 'rank') {
      return stripZero(value.toFixed(1))
    }

    if (!Number.isInteger(value)) {
      return stripZero(value.toFixed(1))
    }

    const rounded = Math.round(value)
    const abs = Math.abs(rounded)
    if (abs >= 1_000_000_000) return `${stripZero((rounded / 1_000_000_000).toFixed(1))}B`
    if (abs >= 1_000_000) return `${stripZero((rounded / 1_000_000).toFixed(1))}M`
    if (abs >= 1_000) return `${stripZero((rounded / 1_000).toFixed(1))}k`
    return `${rounded}`
  }

  function formatHoverValue(value: number | null, valueCurrency = currency) {
    if (value == null) return '-'
    if (unit === 'count') return value.toLocaleString('en-US', { maximumFractionDigits: 2 })
    if (unit === 'ms') return `${Math.round(value).toLocaleString('en-US')}ms`
    if (unit === 'percent' || unit === 'rank') {
      return `${value.toLocaleString('en-US', { maximumFractionDigits: 2 })}${unit === 'percent' ? '%' : ''}`
    }
    return formatValue(value, valueCurrency)
  }

  function signed(value: number | null, text: string) {
    return value != null && value > 0 ? `+${text}` : text
  }

  function legendValue(row: ValueRow) {
    return row.change ? signed(row.value, formatValue(row.value)) : formatValue(row.value)
  }

  function formatRatioPercent(usage: number | null, limit: number | null) {
    if (usage == null || limit == null || limit <= 0) return '-'
    const percentage = (usage / limit) * 100
    return `${percentage.toFixed(1)}%`
  }

  function stripZero(value: string) {
    return value.replace(/\.?0+$/, '')
  }

  function toNumber(value: number | null) {
    return typeof value === 'number' && Number.isFinite(value) ? value : null
  }

  function fillColor(color: string, alpha = 0.16) {
    if (/^#[0-9a-fA-F]{6}$/.test(color)) {
      const r = Number.parseInt(color.slice(1, 3), 16)
      const g = Number.parseInt(color.slice(3, 5), 16)
      const b = Number.parseInt(color.slice(5, 7), 16)
      return `rgba(${r}, ${g}, ${b}, ${alpha})`
    }
    if (/^#[0-9a-fA-F]{3}$/.test(color)) {
      const r = Number.parseInt(color[1] + color[1], 16)
      const g = Number.parseInt(color[2] + color[2], 16)
      const b = Number.parseInt(color[3] + color[3], 16)
      return `rgba(${r}, ${g}, ${b}, ${alpha})`
    }
    if (/^hsl\(/i.test(color)) return color.replace(/^hsl\(/i, 'hsla(').replace(/\)$/, `, ${alpha})`)
    if (/^rgb\(/i.test(color)) return color.replace(/^rgb\(/i, 'rgba(').replace(/\)$/, `, ${alpha})`)
    return color
  }

  function resolveCanvasColor(value: string) {
    if (value !== 'var(--color-a-gray-300)' || !grayStrokeProbeEl) return value
    return getComputedStyle(grayStrokeProbeEl).color || value
  }

  function resolveCanvasFill(value: string) {
    if (!value.includes('var(')) return fillColor(value)
    if (value === 'var(--color-a-gray-300)' && grayFillProbeEl) {
      return getComputedStyle(grayFillProbeEl).color || value
    }
    return value
  }

  function isolatedPoints(u: uPlot, seriesIdx: number) {
    if (destroyed) return null
    const values = u.data[seriesIdx] ?? []
    const found: number[] = []
    for (let i = 0; i < values.length; i += 1) {
      if (values[i] != null && values[i - 1] == null && values[i + 1] == null) found.push(i)
    }
    return found.length > 0 ? found : null
  }

  function buildData(): uPlot.AlignedData {
    const x = labels.map((_, i) => i)
    const ys = renderedSeries.map((line) => line.values.map((v) => toNumber(v)))
    for (let s = 1; s < stackCount; s += 1) {
      ys[s] = ys[s].map((v, i) => {
        const below = ys[s - 1][i]
        return v == null ? below : v + (below ?? 0)
      })
    }
    if (totals) ys.push(totals.map((v) => toNumber(v)))
    return [x, ...ys]
  }

  function drawZeroLine(u: uPlot) {
    if (!negativeBarColor) return
    const ctx = u.ctx
    const y = Math.round(u.valToPos(0, 'y', true)) + 0.5
    ctx.save()
    ctx.strokeStyle = 'rgba(120, 120, 120, 0.5)'
    ctx.lineWidth = Math.max(1, Math.round(devicePixelRatio))
    ctx.beginPath()
    ctx.moveTo(u.bbox.left, y)
    ctx.lineTo(u.bbox.left + u.bbox.width, y)
    ctx.stroke()
    ctx.restore()
  }

  function drawBars(u: uPlot) {
    if (!barValues) return

    const ctx = u.ctx
    const { left, top, width: plotWidth, height: plotHeight } = u.bbox
    const count = labels.length
    if (count === 0) return

    const slotWidth = plotWidth / count
    const barWidth = Math.max(Math.min(4, slotWidth), Math.min(18, slotWidth / 1.8))

    ctx.save()
    ctx.beginPath()
    ctx.rect(left, top, plotWidth, plotHeight)
    ctx.clip()

    for (let i = 0; i < count; i += 1) {
      const value = toNumber(barValues[i] ?? null)
      if (value == null || (value < 0 && !negativeBarColor) || (value === 0 && totals)) continue

      const xCenter = u.valToPos(i, 'x', true)
      const yEnd = u.valToPos(value, 'y', true)
      const yBase = u.valToPos(0, 'y', true)
      const barHeight = Math.max(Math.abs(yBase - yEnd), 2 * devicePixelRatio)
      const yTop = value < 0 ? yBase : yBase - barHeight

      if (!Number.isFinite(xCenter) || !Number.isFinite(yTop) || !Number.isFinite(barHeight)) continue

      const isPartialBar = Boolean(partial[i])
      const fill = value < 0 && negativeBarColor ? negativeBarColor : barColor
      ctx.fillStyle = fillColor(fill, isPartialBar ? 0.14 : 0.32)
      ctx.fillRect(xCenter - barWidth / 2, yTop, barWidth, barHeight)
      if (isPartialBar) {
        ctx.save()
        ctx.strokeStyle = fillColor(fill, 0.55)
        ctx.lineWidth = Math.max(1, Math.round(devicePixelRatio))
        ctx.setLineDash([2 * devicePixelRatio, 2 * devicePixelRatio])
        ctx.strokeRect(xCenter - barWidth / 2, yTop, barWidth, barHeight)
        ctx.restore()
      }
    }

    ctx.restore()
  }

  function drawPeriodBands(u: uPlot) {
    if (!partial.some(Boolean) && !observed.some(Boolean)) return
    const ctx = u.ctx
    const { left, top, width: plotWidth, height: plotHeight } = u.bbox
    const count = labels.length
    if (count === 0) return

    ctx.save()
    ctx.beginPath()
    ctx.rect(left, top, plotWidth, plotHeight)
    ctx.clip()

    for (let i = 0; i < count; i += 1) {
      if (!partial[i] && !observed[i]) continue
      const xCenter = u.valToPos(i, 'x', true)
      const step = pointStep(u, i, count)
      const xStart = i > 0 ? (u.valToPos(i - 1, 'x', true) + xCenter) / 2 : xCenter - step / 2
      const xEnd = i < count - 1 ? (xCenter + u.valToPos(i + 1, 'x', true)) / 2 : xCenter + step / 2
      if (!Number.isFinite(xStart) || !Number.isFinite(xEnd)) continue
      ctx.fillStyle = observed[i] ? INCOMPLETE_BAND : OPEN_BAND
      ctx.fillRect(xStart, top, Math.max(xEnd - xStart, 1), plotHeight)
      if (!partial[i]) continue
      ctx.strokeStyle = 'rgba(120, 120, 120, 0.45)'
      ctx.lineWidth = Math.max(1, Math.round(devicePixelRatio))
      ctx.setLineDash([3 * devicePixelRatio, 3 * devicePixelRatio])
      ctx.beginPath()
      ctx.moveTo(Math.round(xStart) + 0.5, top)
      ctx.lineTo(Math.round(xStart) + 0.5, top + plotHeight)
      ctx.stroke()
    }

    ctx.restore()
  }

  function drawMarkers(u: uPlot) {
    if (markers.length === 0) return

    const ctx = u.ctx
    const { left, top, width: plotWidth, height: plotHeight } = u.bbox

    ctx.save()
    ctx.beginPath()
    ctx.rect(left, top, plotWidth, plotHeight)
    ctx.clip()
    ctx.strokeStyle = resolveCanvasColor('var(--color-a-gray-300)')
    ctx.lineWidth = Math.max(1, Math.round(devicePixelRatio))
    ctx.setLineDash([4 * devicePixelRatio, 3 * devicePixelRatio])
    ctx.beginPath()
    for (const marker of markers) {
      const x = Math.round(u.valToPos(marker.index, 'x', true)) + 0.5
      if (!Number.isFinite(x)) continue
      ctx.moveTo(x, top)
      ctx.lineTo(x, top + plotHeight)
    }
    ctx.stroke()
    ctx.restore()
  }

  function drawWeekendBands(u: uPlot) {
    const ctx = u.ctx
    const { left, top, width: plotWidth, height: plotHeight } = u.bbox
    const count = labels.length
    if (count === 0) return

    ctx.save()
    ctx.beginPath()
    ctx.rect(left, top, plotWidth, plotHeight)
    ctx.clip()
    ctx.fillStyle = '#88888817'

    for (let i = 0; i < count; i += 1) {
      if (!isWeekendLabel(labels[i])) continue

      const xCenter = u.valToPos(i, 'x', true)
      const xPrev = i > 0 ? u.valToPos(i - 1, 'x', true) : xCenter - pointStep(u, i, count)
      const xNext = i < count - 1 ? u.valToPos(i + 1, 'x', true) : xCenter + pointStep(u, i, count)
      const xStart = (xPrev + xCenter) / 2
      const xEnd = (xCenter + xNext) / 2

      if (!Number.isFinite(xStart) || !Number.isFinite(xEnd)) continue
      ctx.fillRect(xStart, top, Math.max(xEnd - xStart, 1), plotHeight)
    }

    ctx.restore()
  }

  function pointStep(u: uPlot, index: number, count: number) {
    if (count <= 1) return u.bbox.width
    if (index > 0) return Math.abs(u.valToPos(index, 'x', true) - u.valToPos(index - 1, 'x', true))
    return Math.abs(u.valToPos(index + 1, 'x', true) - u.valToPos(index, 'x', true))
  }

  function isWeekendLabel(value: string | undefined) {
    if (!value) return false

    const date = selectedLabelMode === 'hour' ? new Date(value) : parseDateKey(value)
    if (Number.isNaN(date.getTime())) return false

    const day = date.getDay()
    return day === 0 || day === 6
  }

  function parseDateKey(value: string) {
    const dayPart = value.trim().slice(0, 10)
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(dayPart)
    if (!match) return new Date(Number.NaN)
    return new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]))
  }

  function getWidth() {
    const base = chartEl?.clientWidth ?? hostEl?.clientWidth ?? 0
    return Math.max(Math.floor(base), 320)
  }

  function placeValueLabel(idx: number) {
    if (!chart || idx < 0 || idx >= labels.length) return
    const gap = 14
    const anchor = (chartEl?.offsetLeft ?? 0) + chart.valToPos(idx, 'x')
    const labelW = valueLabelEl?.offsetWidth ?? 50
    const right = anchor + gap
    valueLabelX = right + labelW <= (hostEl?.clientWidth ?? width) ? right : Math.max(anchor - gap - labelW, 0)
    valueLabelY = chartEl?.offsetTop ?? 0
  }

  function updateHoverIndex(u: uPlot) {
    let idx = u.cursor.idx
    if (idx == null) {
      const cursorLeft = u.cursor.left
      if (typeof cursorLeft === 'number' && Number.isFinite(cursorLeft)) {
        const fromPos = Math.round(u.posToVal(cursorLeft, 'x'))
        idx = Number.isFinite(fromPos) ? fromPos : null
      }
    }

    if (idx == null || idx < 0 || idx >= labels.length) {
      if (!applyingExternalSync) onHoverIndex?.(null)
      return
    }

    if (!applyingExternalSync) {
      placeValueLabel(idx)
      onHoverIndex?.(idx)
    }
  }

  function createChart() {
    if (!chartEl) return
    const nextWidth = getWidth()
    if (nextWidth <= 0) return

    chart?.destroy()
    chart = null

    const opts: uPlot.Options = {
      width: nextWidth,
      height,
      legend: { show: false },
      scales: {
        x: { time: false, range: () => [-0.5, Math.max(labels.length, 1) - 0.5] },
        y: {
          range: (_, min, max) => {
            if (destroyed) return [min, max]
            if (unit === 'rank') {
              const lower = Number.isFinite(min) && min >= 0 ? min : 0
              const upper = Number.isFinite(max) && max > lower ? max : Math.max(lower + 1, 1)
              return [upper, lower]
            }

            if (negativeBarColor) return [Math.min(min ?? 0, 0), Math.max(max ?? 0, 0) || 1]

            const upper = Number.isFinite(max) && max > 0 ? max : 1
            return [0, upper]
          },
        },
        total: { range: (_, _min, max) => [0, Number.isFinite(max) && max > 0 ? max : 1] },
      },
      axes: [
        {
          show: true,
          grid: { show: true, stroke: 'rgba(120, 120, 120, 0.14)', width: 1 },
          values: (_, vals) => vals.map(() => ''),
          splits: () => {
            if (destroyed) return []
            const len = labels.length
            if (len <= 0) return []
            if (len === 1) return [0]
            // A grid line per slot, except for 10-minute slots (hourly k8s, 288 slots): one per hour.
            const hourly = selectedLabelMode === 'hour' && len > 48
            const ticks: number[] = []
            for (let i = 0; i < len; i += 1) {
              if (!hourly || new Date(labels[i] ?? '').getUTCMinutes() === 0) ticks.push(i)
            }
            return ticks
          },
          size: 0,
          ticks: { show: false },
        },
        {
          show: false,
          size: 0,
          ticks: { show: false },
        },
      ],
      bands: Array.from({ length: Math.max(stackCount - 1, 0) }, (_, i) => ({ series: [i + 2, i + 1] as [number, number] })),
      series: [
        {},
        ...renderedSeries.map((line, lineIdx) => {
          const colorToken = line.color ?? color
          const seriesColor = resolveCanvasColor(colorToken)
          return {
            stroke: lineIdx < stackCount ? 'transparent' : seriesColor,
            fill:
              lineIdx < stackCount ? fillColor(colorToken, 0.8) : (line.area ?? fillArea) ? resolveCanvasFill(colorToken) : 'transparent',
            fillTo: (_u: uPlot, _seriesIdx: number, min: number, max: number) => {
              if (destroyed) return 0
              return unit === 'rank' ? max : 0
            },
            width: lineIdx < stackCount ? 0 : stackCount > 0 ? 1.5 : 2.2,
            points: { show: false, size: 6, stroke: seriesColor, fill: seriesColor, filter: isolatedPoints },
          }
        }),
        ...(totals
          ? [
              {
                scale: 'total',
                stroke: TOTAL_COLOR,
                width: 1.5,
                points: { show: false, size: 5, stroke: TOTAL_COLOR, fill: TOTAL_COLOR, filter: isolatedPoints },
              },
            ]
          : []),
      ],
      cursor: {
        drag: { x: false, y: false },
        points: { show: false },
      },
      hooks: {
        drawClear: [
          (u) => {
            if (destroyed) return
            drawWeekendBands(u)
            drawPeriodBands(u)
            drawBars(u)
            drawZeroLine(u)
          },
        ],
        draw: [
          (u) => {
            if (destroyed) return
            drawMarkers(u)
          },
        ],
        setCursor: [
          (u) => {
            if (destroyed) return
            updateHoverIndex(u)
          },
        ],
      },
      padding: [8, 2, 8, 2],
    }

    chart = new uPlot(opts, buildData(), chartEl)
    renderedSignature = structureSignature
  }

  onMount(() => {
    width = getWidth()
    createChart()

    if (chartEl) {
      resizeObserver = new ResizeObserver(() => {
        if (destroyed) return
        const next = getWidth()
        if (next <= 0 || next === width) return
        width = next
        if (chart) chart.setSize({ width, height })
        else createChart()
      })
      resizeObserver.observe(chartEl)
    }

    themeObserver = new MutationObserver(() => {
      if (!destroyed) createChart()
    })
    themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
  })

  onDestroy(() => {
    destroyed = true
    resizeObserver?.disconnect()
    themeObserver?.disconnect()
    chart?.destroy()
    chart = null
  })

  $effect(() => {
    if (!chart) return
    if (renderedSignature !== structureSignature) {
      createChart()
      return
    }
    chart.setData(buildData())
  })

  $effect(() => {
    void markers
    void partial
    void observed
    chart?.redraw(false)
  })

  $effect(() => {
    if (!chart) return
    if (hoveredIndex == null) {
      applyingExternalSync = true
      chart.setCursor({ left: -10, top: -10 }, false)
      applyingExternalSync = false
      return
    }
    if (hoveredIndex < 0 || hoveredIndex >= labels.length) return

    const left = chart.valToPos(hoveredIndex, 'x')
    const top = chart.cursor.top ?? Math.floor(height * 0.25)

    applyingExternalSync = true
    chart.setCursor({ left, top }, false)
    applyingExternalSync = false
    placeValueLabel(hoveredIndex)
  })
</script>

{#snippet swatch({ line, change }: ValueRow)}
  <span
    class={[
      'inline-block shrink-0',
      change || (stacked && line.layer === 'main') ? 'size-2 rounded-xs' : 'h-0.5 w-3',
      change && 'opacity-45',
    ]}
    style={`background:${line.color ?? color}`}
  ></span>
{/snippet}

<div class="relative" bind:this={hostEl}>
  <span class="hidden text-a-gray-300" bind:this={grayStrokeProbeEl}></span>
  <span class="hidden text-a-gray-300/16" bind:this={grayFillProbeEl}></span>
  <div
    bind:this={chartEl}
    class="relative"
    aria-label={`${title} line chart`}
    role="img"
    onmouseenter={() => {
      pointerInside = true
    }}
    onmouseleave={() => {
      pointerInside = false
      onHoverIndex?.(null)
    }}
  ></div>

  {#if valueLabelVisible}
    <div
      bind:this={valueLabelEl}
      class="pointer-events-none absolute z-20 min-w-[78px] whitespace-nowrap rounded border border-a-gray-200 bg-background/70 px-2 py-1.5 text-[15px] font-semibold leading-[1.2] shadow-sm"
      style={`left:${valueLabelX}px; top:${valueLabelY}px;`}
    >
      <span class="mr-1.5 font-medium text-a-gray-500"
        >{selectedLabel}{#if selectedStatus}
          <span class="ml-1 text-[0.75rem]">({selectedStatus})</span>{/if}</span
      >
      {#if listRows.length > 0 && !summary}{:else if tooltipRows.length === 1}
        <span>{formatHoverValue(tooltipRows[0]?.value ?? null)}</span>
      {:else}
        <span>{formatHoverValue(tooltipRows[0]?.value ?? null)}</span>
        <span class="ml-1 text-[0.85rem] font-medium text-a-gray-500">
          {#if tooltipRows[1]?.line.currency}
            ({formatHoverValue(tooltipRows[1].value, tooltipRows[1].line.currency)})
          {:else}
            {showRatioPercent ? '/' : '·'} {formatHoverValue(tooltipRows[1]?.value ?? null)}
          {/if}
          {#if showRatioPercent}
            ({formatRatioPercent(tooltipRows[0]?.value ?? null, tooltipRows[1]?.value ?? null)})
          {/if}
        </span>
      {/if}
      {#if selectedDailyAvg}
        <div class="text-[0.8rem] font-medium text-a-gray-500">≈ {selectedDailyAvg}</div>
      {/if}
      {#if selectedMarker}
        <div class="text-[0.8rem] font-medium text-a-gray-500">변경: {selectedMarker}</div>
      {/if}
      {#if selectedNote}
        <div class="text-[0.8rem] font-medium text-a-gray-500">{selectedNote}</div>
      {/if}
      {#if listRows.length > 0}
        <ul class="m-0 mt-1 list-none p-0 text-[0.8rem] font-medium">
          {#each listRows as row (row.line.label)}
            <li class="m-0 flex items-center gap-1.5">
              {@render swatch(row)}
              <span class="text-a-gray-500">{row.line.label}</span>
              <span class="ml-auto pl-3 tabular-nums"
                >{row.change ? signed(row.value, formatHoverValue(row.value)) : formatHoverValue(row.value)}</span
              >
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}

  {#if hasAnyData && hasLegend}
    <ul class="m-0 flex list-none flex-wrap gap-x-3 p-0 text-[0.75rem] text-a-gray-500">
      {#each legendRows as row, i (row.line.label)}
        <li class="m-0 flex items-center gap-1">
          {@render swatch(row)}
          {row.line.label}
          <span class="font-medium tabular-nums text-a-gray-900" style={`min-width:${legendWidths[i] ?? 0}ch`}>{legendValue(row)}</span>
        </li>
      {/each}
    </ul>
  {/if}

  {#if !hasAnyData}
    <div class="py-2 text-center text-sm text-a-gray-500">No Data</div>
  {/if}
</div>

<style>
  div :global(.uplot) {
    width: 100%;
  }
</style>

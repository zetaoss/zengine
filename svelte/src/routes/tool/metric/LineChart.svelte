<svelte:options runes={true} />

<script lang="ts">
  import 'uplot/dist/uPlot.min.css'

  import { onDestroy, onMount } from 'svelte'
  import uPlot from 'uplot'

  type Unit = 'count' | 'bytes' | 'cores' | 'percent' | 'rank'

  interface LineSeries {
    label: string
    color?: string
    area?: boolean
    layer?: 'main' | 'sub'
    values: Array<number | null>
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
    color?: string
    fillArea?: boolean
    showRatioPercent?: boolean
    valueMode?: 'compact' | 'exact'
    height?: number
    hoveredIndex?: number | null
    onHoverIndex?: (index: number | null) => void
    selectedLabelMode?: 'date' | 'hour'
    markers?: Marker[]
    // Draws the main series on top of each other, in order, with the others as lines above them.
    stacked?: boolean
    // What the hover label shows instead of the series; the series are listed in the legend.
    summary?: LineSeries[] | null
    notes?: Array<string | null>
  }

  const {
    title,
    labels,
    unit,
    series,
    barValues = null,
    barColor = '#0891b2',
    color = '#0891b2',
    fillArea = true,
    showRatioPercent = false,
    valueMode = 'compact',
    height = 80,
    hoveredIndex = null,
    onHoverIndex,
    selectedLabelMode = 'date',
    markers = [],
    stacked = false,
    summary = null,
    notes = [],
  }: Props = $props()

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
  let valueLabelX = $state(0)
  let valueLabelY = $state(0)
  let destroyed = false

  const renderedSeries = $derived.by(() =>
    [...series].sort((a, b) => (Number(a.layer === 'main') - Number(b.layer === 'main')) * (stacked ? -1 : 1)),
  )
  const stackCount = $derived.by(() => (stacked ? series.filter((line) => line.layer === 'main').length : 0))

  const structureSignature = $derived.by(
    () =>
      `${unit}::${renderedSeries.map((s) => `${s.label}:${s.color ?? color}:${s.area ?? fillArea}:${s.layer ?? ''}`).join('|')}::${barColor}::${barValues ? barValues.length : 0}::${stackCount}`,
  )

  const hasAnyData = $derived.by(() => series.some((line) => line.values.some((v) => typeof v === 'number' && Number.isFinite(v))))

  const selectedIdx = $derived.by(() => {
    if (hoveredIndex == null) return null
    if (hoveredIndex < 0 || hoveredIndex >= labels.length) return null
    return hoveredIndex
  })

  const valueLabelVisible = $derived.by(() => {
    if (selectedIdx == null) return false
    return series.some((line) => toNumber(line.values[selectedIdx] ?? null) !== null)
  })

  const selectedLabel = $derived.by(() => {
    if (selectedIdx == null) return '-'
    const label = labels[selectedIdx]
    return selectedLabelMode === 'hour' ? formatHourLabel(label) : formatDateLabel(label)
  })

  const selectedMarker = $derived.by(() => (selectedIdx == null ? null : (markers.find((m) => m.index === selectedIdx)?.label ?? null)))

  const tooltipRows = $derived.by(() => {
    if (selectedIdx == null) return [] as Array<{ line: LineSeries; value: number | null }>
    return (summary ?? series).map((line) => ({
      line,
      value: toNumber(line.values[selectedIdx] ?? null),
    }))
  })

  // The legend shows the hovered slot, else the last slot with data.
  const legendRows = $derived.by(() => {
    if (series.length <= 2) return []
    let idx = selectedIdx ?? labels.length - 1
    if (selectedIdx == null) while (idx > 0 && series.every((line) => toNumber(line.values[idx] ?? null) == null)) idx -= 1
    return series.map((line) => ({ line, value: toNumber(line.values[idx] ?? null) }))
  })

  const selectedNote = $derived.by(() => (selectedIdx == null ? null : (notes[selectedIdx] ?? null)))

  function formatValue(value: number | null) {
    if (value == null) return '-'

    if (unit === 'cores') return `${Math.round(value * 1000)}m`

    if (valueMode === 'exact') {
      if (unit === 'percent') {
        return `${formatExactNumber(value, 4)}%`
      }

      if (unit === 'bytes') {
        return `${formatExactNumber(value)} B`
      }

      if (unit === 'rank') {
        return formatExactNumber(value, 2)
      }

      return formatExactNumber(value)
    }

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

  function formatExactNumber(value: number, maxFractionDigits = 4) {
    return value.toLocaleString('en-US', {
      maximumFractionDigits: maxFractionDigits,
    })
  }

  function formatRatioPercent(usage: number | null, limit: number | null) {
    if (usage == null || limit == null || limit <= 0) return '-'
    const percentage = (usage / limit) * 100
    return `${percentage.toFixed(1)}%`
  }

  function stripZero(value: string) {
    return value.replace(/\.?0+$/, '')
  }

  function formatDateLabel(value: string | undefined) {
    if (!value) return '-'
    const dayPart = value.trim().slice(0, 10)
    const compact = dayPart.replace(/[^0-9]/g, '')
    if (compact.length >= 8) {
      const m = Number(compact.slice(4, 6))
      const d = Number(compact.slice(6, 8))
      if (!Number.isFinite(m) || !Number.isFinite(d)) return '-'
      return `${m}.${d}`
    }
    return '-'
  }

  function formatHourLabel(value: string | undefined) {
    if (!value) return '-'
    const d = new Date(value)
    if (Number.isNaN(d.getTime())) return '-'
    return d.toLocaleTimeString(undefined, {
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    })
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

  function buildData(): uPlot.AlignedData {
    const x = labels.map((_, i) => i)
    const ys = renderedSeries.map((line) => line.values.map((v) => toNumber(v)))
    for (let s = 1; s < stackCount; s += 1) {
      ys[s] = ys[s].map((v, i) => {
        const below = ys[s - 1][i]
        return v == null || below == null ? null : v + below
      })
    }
    return [x, ...ys]
  }

  function drawBars(u: uPlot) {
    if (!barValues) return

    const ctx = u.ctx
    const { left, top, width: plotWidth, height: plotHeight } = u.bbox
    const count = labels.length
    if (count === 0) return

    const barWidth = Math.max(4, Math.min(18, plotWidth / Math.max(count * 1.8, 1)))

    ctx.save()
    ctx.beginPath()
    ctx.rect(left, top, plotWidth, plotHeight)
    ctx.clip()
    ctx.fillStyle = fillColor(barColor, 0.32)

    for (let i = 0; i < count; i += 1) {
      const value = toNumber(barValues[i] ?? null)
      if (value == null || value < 0) continue

      const xCenter = u.valToPos(i, 'x', true)
      const yTop = u.valToPos(value, 'y', true)
      const yBase = u.valToPos(0, 'y', true)
      const barHeight = yBase - yTop

      if (!Number.isFinite(xCenter) || !Number.isFinite(yTop) || !Number.isFinite(yBase) || barHeight < 0) continue

      ctx.fillRect(xCenter - barWidth / 2, yTop, barWidth, Math.max(barHeight, 1))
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

  function placeValueLabel(anchorLeft: number, anchorTop: number) {
    const chartH = chartEl?.clientHeight ?? height
    const chartOffsetLeft = chartEl?.offsetLeft ?? 0
    const chartOffsetTop = chartEl?.offsetTop ?? 0
    const containerW = hostEl?.clientWidth ?? width
    const containerH = chartOffsetTop + chartH
    const labelW = valueLabelEl?.offsetWidth ?? 50
    const labelH = valueLabelEl?.offsetHeight ?? 28
    const gap = 14

    let x = chartOffsetLeft + anchorLeft - labelW / 2
    if (x + labelW > containerW - 4) x = containerW - labelW - 4
    if (x < 4) x = 4

    let y = chartOffsetTop + anchorTop - labelH - gap
    if (y < chartOffsetTop + 4) y = chartOffsetTop + anchorTop + gap
    if (y + labelH > containerH - 4) y = Math.max(chartOffsetTop + 4, containerH - labelH - 4)

    valueLabelX = x
    valueLabelY = y
  }

  function placeValueLabelForIndex(idx: number) {
    if (!chart) return
    if (idx < 0 || idx >= labels.length) return

    const anchorValue = (summary ?? series).map((line) => toNumber(line.values[idx] ?? null)).find((v): v is number => v !== null) ?? 0

    const x = chart.valToPos(idx, 'x')
    const y = chart.valToPos(anchorValue, 'y')
    placeValueLabel(x, y)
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
      placeValueLabelForIndex(idx)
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
        x: { time: false },
        y: {
          range: (_, min, max) => {
            if (destroyed) return [min, max]
            if (unit === 'rank') {
              const lower = Number.isFinite(min) && min >= 0 ? min : 0
              const upper = Number.isFinite(max) && max > lower ? max : Math.max(lower + 1, 1)
              return [upper, lower]
            }

            const upper = Number.isFinite(max) && max > 0 ? max : 1
            return [0, upper]
          },
        },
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
            // A grid line per slot, except for 10-minute slots (48h k8s, 288 slots): one per hour.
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
            points: { show: false },
          }
        }),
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
            drawBars(u)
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
    placeValueLabelForIndex(hoveredIndex)
  })
</script>

<div class="relative" bind:this={hostEl}>
  <span class="hidden text-a-gray-300" bind:this={grayStrokeProbeEl}></span>
  <span class="hidden text-a-gray-300/16" bind:this={grayFillProbeEl}></span>
  <div
    bind:this={chartEl}
    class="relative"
    aria-label={`${title} line chart`}
    role="img"
    onmouseleave={() => {
      onHoverIndex?.(null)
    }}
  ></div>

  {#if valueLabelVisible}
    <div
      bind:this={valueLabelEl}
      class={[
        'pointer-events-none absolute z-15 min-w-[78px] whitespace-nowrap text-center text-[15px] font-semibold leading-[1.2]',
        stackCount > 0 && 'rounded-sm bg-background/85 px-1',
      ]}
      style={`left:${valueLabelX}px; top:${valueLabelY}px;`}
    >
      <span class="mr-1.5 font-medium text-a-gray-500">{selectedLabel}</span>
      {#if tooltipRows.length === 1}
        <span>{formatValue(tooltipRows[0]?.value ?? null)}</span>
      {:else}
        <span>{formatValue(tooltipRows[0]?.value ?? null)}</span>
        <span class="ml-1 text-[0.85rem] font-medium text-a-gray-500">
          / {formatValue(tooltipRows[1]?.value ?? null)}
          {#if showRatioPercent}
            ({formatRatioPercent(tooltipRows[0]?.value ?? null, tooltipRows[1]?.value ?? null)})
          {/if}
        </span>
      {/if}
      {#if selectedMarker}
        <div class="text-[0.8rem] font-medium text-a-gray-500">변경: {selectedMarker}</div>
      {/if}
      {#if selectedNote}
        <div class="text-[0.8rem] font-medium text-a-gray-500">{selectedNote}</div>
      {/if}
    </div>
  {/if}

  {#if hasAnyData && legendRows.length > 0}
    <ul class="m-0 flex list-none flex-wrap gap-x-3 p-0 text-[0.75rem] text-a-gray-500">
      {#each legendRows as row (row.line.label)}
        <li class="m-0 flex items-center gap-1">
          <span
            class={row.line.layer === 'main' ? 'inline-block size-2 rounded-xs' : 'inline-block h-0.5 w-3'}
            style={`background:${row.line.color ?? color}`}
          ></span>
          {row.line.label}
          <span class="font-medium tabular-nums text-a-gray-900">{formatValue(row.value)}</span>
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

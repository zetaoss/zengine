<svelte:options customElement={{ tag: 'toc-apex', shadow: 'none' }} />

<script lang="ts">
  import { onDestroy, onMount } from 'svelte'

  import type { DataToc, Section } from '#lib/types/toc.ts'
  import getRLCONF from '#lib/utils/rlconf.ts'
  import { siteSettings } from '#shared/utils/siteSettings.ts'

  import TocTree from './TocTree.svelte'

  export let headerOffset: number | string = 64
  export let side: boolean | string = false
  export let contained: boolean | string = false

  let tocRef: HTMLElement | null = null
  let isTocPast = false
  let activeIds: string[] = []
  let raf = 0
  let needsMeasure = true
  let sectionBounds: Array<{ id: string; top: number; bottom: number }> = []

  const coerceBool = (value: boolean | string) => value === true || value === '' || value === 'true'

  const coerceNumber = (value: number | string, fallback: number) => {
    if (typeof value === 'number') return value
    const n = Number(value)
    return Number.isFinite(n) ? n : fallback
  }

  $: isSide = coerceBool(side)
  $: isContained = coerceBool(contained)
  $: headerOffsetNum = coerceNumber(headerOffset, 64)

  const flattenAnchors = (root?: DataToc | null): string[] => {
    if (!root) return []
    const out: string[] = []
    const walk = (n: Section) => {
      if (n.anchor) out.push(n.anchor)
      ;(n['array-sections'] ?? []).forEach(walk)
    }
    ;(root['array-sections'] ?? []).forEach(walk)
    return out
  }

  const buildChains = (root?: DataToc | null) => {
    const chains = new Map<string, string[]>()
    const walk = (n: Section, parent: string[]) => {
      const chain = n.anchor ? [...parent, n.anchor] : parent
      if (n.anchor) chains.set(n.anchor, chain)
      ;(n['array-sections'] ?? []).forEach((c) => walk(c, chain))
    }
    ;(root?.['array-sections'] ?? []).forEach((n) => walk(n, []))
    return chains
  }

  const { dataToc } = getRLCONF()
  const anchors = flattenAnchors(dataToc)
  const chains = buildChains(dataToc)

  const limitToDepth = (ids: string[], depth: number) => [...new Set(ids.map((id) => chains.get(id)?.[depth - 1] ?? id))]
  $: isDrawerMode = !isSide && isTocPast
  $: enableScrollSpy = isSide || isDrawerMode

  const measureSections = () => {
    sectionBounds = anchors
      .map((id) => {
        const el = document.getElementById(id)
        if (!el) return null
        const rect = el.getBoundingClientRect()
        const top = rect.top + window.scrollY
        const bottom = rect.bottom + window.scrollY
        return { id, top, bottom }
      })
      .filter((x): x is { id: string; top: number; bottom: number } => !!x)
      .sort((a, b) => a.top - b.top)
  }

  const computeActiveIds = () => {
    if (!enableScrollSpy) {
      activeIds = []
      return
    }

    const list = sectionBounds
    if (!list.length) {
      activeIds = []
      return
    }

    const viewportTop = window.scrollY + headerOffsetNum
    const viewportBottom = window.scrollY + window.innerHeight

    const visible = list.filter((s) => s.bottom > viewportTop && s.top < viewportBottom)

    if (visible.length) {
      activeIds = visible.map((s) => s.id)
    } else {
      let current: string | null = null
      for (const s of list) {
        if (s.top <= viewportTop) current = s.id
        else break
      }
      if (!current) current = list[0]?.id ?? null
      if (!current) {
        activeIds = []
        return
      }
      activeIds = [current]
    }
  }

  const scheduleRecalc = () => {
    if (!enableScrollSpy) return
    if (raf) return
    raf = requestAnimationFrame(() => {
      raf = 0
      if (needsMeasure) {
        measureSections()
        needsMeasure = false
      }
      computeActiveIds()
    })
  }

  const scheduleMeasureRecalc = () => {
    needsMeasure = true
    scheduleRecalc()
  }

  $: if (enableScrollSpy) {
    scheduleRecalc()
  } else {
    activeIds = []
  }

  $: shownIds = limitToDepth(activeIds, $siteSettings.tocDepth)

  $: if (enableScrollSpy) {
    scheduleRecalcForAnchors(anchors)
  }

  function scheduleRecalcForAnchors(anchorIds: string[]) {
    if (!anchorIds.length) {
      sectionBounds = []
      activeIds = []
      return
    }
    scheduleMeasureRecalc()
  }

  let observer: IntersectionObserver | null = null

  const observeToc = () => {
    if (observer) observer.disconnect()
    if (!tocRef) return
    observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry) return
        isTocPast = entry.boundingClientRect.bottom <= headerOffsetNum
      },
      { rootMargin: `-${headerOffsetNum}px 0px 0px 0px`, threshold: 0 },
    )
    observer.observe(tocRef)
  }

  $: if (!isSide && typeof window !== 'undefined' && 'IntersectionObserver' in window && tocRef) {
    observeToc()
  }

  $: if (isSide && observer) {
    observer.disconnect()
    observer = null
  }

  onMount(() => {
    scheduleMeasureRecalc()
    window.addEventListener('scroll', scheduleRecalc, { passive: true })
    window.addEventListener('resize', scheduleMeasureRecalc)
    window.addEventListener('load', scheduleMeasureRecalc)

    return () => {
      if (raf) cancelAnimationFrame(raf)
      window.removeEventListener('scroll', scheduleRecalc)
      window.removeEventListener('resize', scheduleMeasureRecalc)
      window.removeEventListener('load', scheduleMeasureRecalc)
    }
  })

  onDestroy(() => {
    if (raf) cancelAnimationFrame(raf)
    if (observer) observer.disconnect()
  })

  const marginY = 16
  const stickyStyle = [
    `margin-top:${marginY}px`,
    `top:calc(var(--navbar-visible-height) + ${marginY}px)`,
    `height:calc(100vh - (var(--navbar-visible-height) + var(--footer-visible-height) + ${marginY * 2}px))`,
  ].join(';')
</script>

{#if dataToc}
  {#if isSide}
    {#if isContained}
      <TocTree {dataToc} activeIds={shownIds} headerOffset={headerOffsetNum} />
    {:else}
      <div class="flex-none shrink-0 z-30 transition-[width] sticky" style={stickyStyle}>
        <div class="z-scrollbar h-full w-full overflow-y-auto">
          <TocTree {dataToc} activeIds={shownIds} headerOffset={headerOffsetNum} />
        </div>
      </div>
    {/if}
  {:else}
    <div bind:this={tocRef}>
      <div class="inline-block rounded w-full border border-[#9995] p-3 my-3">
        <TocTree {dataToc} activeIds={shownIds} headerOffset={headerOffsetNum} showRail={false} />
      </div>
    </div>
  {/if}
{/if}

<style>
  :global(toc-apex) {
    display: contents;
  }
</style>

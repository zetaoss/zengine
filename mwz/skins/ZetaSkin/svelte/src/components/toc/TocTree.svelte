<script lang="ts">
  import type { DataToc } from '#lib/types/toc.ts'
  import { scrollToTop } from '#shared/utils/scroll.ts'

  import TocNode from './TocNode.svelte'

  export let dataToc: DataToc
  export let activeIds: string[] = []
  export let headerOffset = 64
  export let showRail = true

  $: sections = dataToc?.['array-sections'] ?? []

  const scrollToAnchor = (id: string) => {
    const el = document.getElementById(id)
    if (!el) return
    const top = el.getBoundingClientRect().top + window.scrollY - headerOffset
    window.scrollTo({ top, behavior: 'smooth' })
  }

  const onNavigate = (id: string) => {
    if (!id) return
    scrollToAnchor(id)
    const nextHash = `#${id}`
    if (window.location.hash !== nextHash) {
      // Keep back-button history clean for in-page TOC jumps.
      history.replaceState(null, '', nextHash)
    }
  }
</script>

<nav>
  <ul class="text-sm tracking-tight list-none m-0 p-0 text-foreground/80">
    <li class="m-0 mb-3 flex items-center gap-2 font-bold">
      <button type="button" on:click={scrollToTop}>목차</button>
    </li>
    {#each sections as s (s.index ?? s.anchor)}
      <li class="m-0">
        <TocNode section={s} targetIds={activeIds} depth={0} {showRail} {onNavigate} />
      </li>
    {/each}
  </ul>
</nav>

<script lang="ts">
  import type { Section } from '#lib/types/toc.ts'
  import tocLabel from '#lib/utils/tocLabel.ts'

  import TocNode from './TocNode.svelte'

  export let section: Section
  export let targetIds: string[] = []
  export let depth = 0
  export let showRail = true
  export let onNavigate: (id: string) => void = () => {}

  $: anchor = section?.anchor ?? ''
  $: children = section?.['array-sections'] ?? []
  $: label = tocLabel(section?.line ?? '')
  $: number = section?.number ?? ''
  $: isInView = !!anchor && targetIds.includes(anchor)
  $: isPrimary = !!anchor && targetIds[0] === anchor

  const onClick = (e: MouseEvent) => {
    e.preventDefault()
    if (!anchor) return
    if (onNavigate) onNavigate(anchor)
  }
</script>

<a
  href={anchor ? `#${anchor}` : '#'}
  class={`flex w-full items-start gap-1 hover:no-underline ${showRail ? 'border-l-2' : ''} ${isPrimary ? 'font-bold text-foreground' : 'text-foreground/80'}`}
  style={`padding-left: calc((${depth} + 1) * 0.75rem); ${showRail ? `border-color: ${isInView ? '#999' : '#9993'};` : ''}`}
  aria-current={isPrimary ? 'location' : isInView ? 'true' : undefined}
  on:click={onClick}
>
  <span class={`toc-number shrink-0 ${isPrimary ? 'text-foreground' : 'text-muted-foreground/70'}`}>
    <span>{number}</span>
    {#if depth === 0}
      <span>.</span>
    {/if}
  </span>
  <span class="flex-1 hover:underline">{label}</span>
</a>

{#if children?.length > 0}
  <ul class="p-0 list-none" role="list" data-toc-level={depth + 2}>
    {#each children as s (s.index ?? s.anchor)}
      <li class="m-0">
        <TocNode section={s} {targetIds} depth={depth + 1} {showRail} {onNavigate} />
      </li>
    {/each}
  </ul>
{/if}

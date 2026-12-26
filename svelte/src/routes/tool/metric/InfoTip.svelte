<svelte:options runes={true} />

<script lang="ts">
  import { mdiInformationOutline } from '@mdi/js'

  import ZIcon from '#shared/ui/ZIcon.svelte'

  const { text }: { text: string } = $props()
  const id = $props.id()

  let peeking = $state(false)
  let pinned = $state(false)
  const open = $derived(peeking || pinned)
  let root = $state<HTMLSpanElement | null>(null)

  function close() {
    peeking = false
    pinned = false
  }
</script>

<svelte:document
  onpointerdown={(event) => {
    if (open && !root?.contains(event.target as Node)) close()
  }}
  onkeydown={(event) => {
    if (event.key === 'Escape') close()
  }}
/>

<span class="inline-flex" bind:this={root}>
  <button
    type="button"
    class={['m-0 inline-flex cursor-pointer border-0 bg-transparent p-0', pinned ? 'text-a-gray-900' : 'text-a-gray-500']}
    aria-label="설명"
    aria-expanded={open}
    aria-describedby={open ? id : undefined}
    onpointerenter={(event) => {
      if (event.pointerType === 'mouse') peeking = true
    }}
    onpointerleave={(event) => {
      if (event.pointerType === 'mouse') peeking = false
    }}
    onfocus={(event) => {
      if (event.currentTarget.matches(':focus-visible')) peeking = true
    }}
    onblur={() => (peeking = false)}
    onclick={() => {
      if (pinned) close()
      else pinned = true
    }}
  >
    <ZIcon path={mdiInformationOutline} size={16} />
  </button>
  {#if open}
    <span
      {id}
      role="tooltip"
      class="absolute left-0 top-full z-20 mt-1 w-64 rounded border border-a-gray-200 bg-background px-3 py-2 text-[0.8rem] font-normal leading-normal text-a-gray-900 shadow-lg"
    >
      {text}
    </span>
  {/if}
</span>

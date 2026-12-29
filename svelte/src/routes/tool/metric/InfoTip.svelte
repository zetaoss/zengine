<svelte:options runes={true} />

<script lang="ts" module>
  let closeActive: (() => void) | null = null
</script>

<script lang="ts">
  const { label, text }: { label: string; text: string } = $props()
  const id = $props.id()

  let peeking = $state(false)
  let pinned = $state(false)
  const open = $derived(peeking || pinned)
  let root = $state<HTMLSpanElement | null>(null)

  function close() {
    peeking = false
    pinned = false
  }

  function activate() {
    if (closeActive !== close) closeActive?.()
    closeActive = close
  }

  function peek() {
    activate()
    peeking = true
  }

  function togglePin() {
    if (pinned) return close()
    activate()
    pinned = true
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

<span
  class="flex min-w-0"
  role="presentation"
  bind:this={root}
  onpointerenter={(event) => {
    if (event.pointerType === 'mouse') peek()
  }}
  onpointerleave={(event) => {
    if (event.pointerType === 'mouse') peeking = false
  }}
  onfocusout={(event) => {
    if (!root?.contains(event.relatedTarget as Node | null)) close()
  }}
>
  <button
    type="button"
    class="m-0 cursor-help truncate border-0 bg-transparent p-0 text-left text-inherit underline decoration-a-gray-300 decoration-dotted underline-offset-4 hover:decoration-a-gray-500"
    aria-expanded={open}
    aria-describedby={open ? id : undefined}
    onfocus={(event) => {
      if (event.currentTarget.matches(':focus-visible')) peek()
    }}
    onclick={togglePin}
  >
    {label}
  </button>
  {#if open}
    <span {id} role="tooltip" tabindex="-1" class="absolute left-0 top-full z-20 -mt-1 w-64 pt-2 outline-none">
      <span
        class="block rounded border border-a-gray-200 bg-background px-3 py-2 text-[0.8rem] font-normal leading-normal text-a-gray-900 shadow-lg"
      >
        {text}
      </span>
    </span>
  {/if}
</span>

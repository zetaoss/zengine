<svelte:options customElement={{ tag: 'c-adsense-slot', shadow: 'none' }} />

<script lang="ts">
  import { onMount, tick } from 'svelte'

  import { getTrackingState, pushAds } from '#shared/stores/trackingStore.ts'
  import { getZConf } from '#shared/utils/zConf.ts'

  export let index: 0 | 1 | 2

  let mounted = false
  let renderSeq = 0
  let adClient = ''
  let adSlot = ''
  let adInsEl: HTMLElement | null = null
  let pushed = false
  let show = false
  let fixedMobileHeight = false
  let rootEl: HTMLElement | null = null

  $: sidebar = Number(index) === 2

  function block() {
    show = false
    adClient = ''
    adSlot = ''
    pushed = false
  }

  async function render() {
    if (!mounted) return
    const seq = ++renderSeq
    if (!getTrackingState().canShowAds) return block()
    if (sidebar && (!rootEl || rootEl.getBoundingClientRect().width === 0)) return

    const zConf = getZConf()
    const client = zConf.adClient || ''
    const slot = zConf.adSlots[index]
    if (!client || !slot) return block()

    const changed = adClient !== client || adSlot !== slot

    adClient = client
    adSlot = slot
    if (changed) pushed = false
    show = true
    await tick()

    if (seq !== renderSeq) return
    if (!adInsEl) return block()

    const status = adInsEl.getAttribute('data-adsbygoogle-status')
    if (pushed || status === 'done' || status === 'filled') return

    if (!pushAds()) {
      if (seq !== renderSeq) return
      return block()
    }

    if (seq !== renderSeq) return
    pushed = true
  }

  onMount(() => {
    fixedMobileHeight = Number(index) === 0 && !window.matchMedia('(min-width: 48rem)').matches
    mounted = true
    void render()
    const onAdsenseReady = () => {
      void render()
    }
    window.addEventListener('adsense:ready', onAdsenseReady)
    const observer = sidebar && rootEl && typeof ResizeObserver !== 'undefined' ? new ResizeObserver(onAdsenseReady) : null
    if (observer && rootEl) observer.observe(rootEl)
    if (sidebar && !observer) window.addEventListener('resize', onAdsenseReady)
    return () => {
      mounted = false
      window.removeEventListener('adsense:ready', onAdsenseReady)
      if (sidebar && !observer) window.removeEventListener('resize', onAdsenseReady)
      observer?.disconnect()
      block()
    }
  })

  $: {
    void index
    if (mounted) void render()
  }
</script>

<div bind:this={rootEl}>
  {#if show}
    <div class={sidebar ? 'w-full pt-4' : 'mx-auto w-full max-w-180'}>
      <ins
        bind:this={adInsEl}
        class="adsbygoogle block"
        style={fixedMobileHeight ? 'display:block;width:100%;height:100px' : undefined}
        data-ad-client={adClient}
        data-ad-slot={adSlot}
        data-ad-format={fixedMobileHeight ? undefined : sidebar ? 'rectangle' : 'horizontal'}
        data-full-width-responsive={fixedMobileHeight ? undefined : sidebar ? 'false' : 'true'}
      ></ins>
    </div>
  {/if}
</div>

<style>
  :global(c-adsense-slot) {
    display: block;
    width: 100%;
  }
</style>

<svelte:options customElement={{ tag: 'c-site-remocon', shadow: 'none' }} />

<script lang="ts">
  import { mdiChevronDown, mdiChevronUp, mdiCog } from '@mdi/js'
  import { onMount } from 'svelte'

  import CButton from '#shared/ui/CButton.svelte'
  import ZIcon from '#shared/ui/ZIcon.svelte'
  import { scrollToBottom, scrollToTop } from '#shared/utils/scroll.ts'
  import { watchSiteSettings } from '#shared/utils/siteSettings.ts'

  import CSiteSettings from './CSiteSettings.svelte'

  let showSettings = false

  onMount(watchSiteSettings)
</script>

<div class="fixed bottom-0 right-0 z-40 print:hidden p-2 text-white">
  <div class="z-50 flex gap-1 opacity-60">
    <CButton
      size="icon-lg"
      class="bg-[#8888]! border-0! text-white!"
      title="설정"
      cooldown={0}
      onclick={() => {
        showSettings = true
      }}
    >
      <ZIcon path={mdiCog} class="size-6" />
    </CButton>
    <CButton size="icon-lg" class="bg-[#8888]! border-0! text-white!" onclick={scrollToTop}>
      <ZIcon path={mdiChevronUp} class="size-6" />
    </CButton>
    <CButton size="icon-lg" class="bg-[#8888]! border-0! text-white!" onclick={scrollToBottom}>
      <ZIcon path={mdiChevronDown} class="size-6" />
    </CButton>
  </div>
</div>

<CSiteSettings
  show={showSettings}
  onClose={() => {
    showSettings = false
  }}
/>

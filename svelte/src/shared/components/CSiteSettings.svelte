<script lang="ts">
  import { mdiMonitor, mdiWeatherNight, mdiWhiteBalanceSunny } from '@mdi/js'

  import ZIcon from '#shared/ui/ZIcon.svelte'
  import ZModal from '#shared/ui/ZModal.svelte'
  import ZToggle from '#shared/ui/ZToggle.svelte'
  import {
    setHeadingNumbers,
    setTheme,
    setTocDepth,
    siteSettings,
    type Theme,
    TOC_DEPTHS,
    type TocDepth,
  } from '#shared/utils/siteSettings.ts'

  export let show = false
  export let onClose: () => void

  const themes: Array<{ value: Theme; label: string; icon: string }> = [
    { value: 'light', label: '밝게', icon: mdiWhiteBalanceSunny },
    { value: 'dark', label: '어둡게', icon: mdiWeatherNight },
    { value: 'system', label: '시스템', icon: mdiMonitor },
  ]
</script>

<ZModal {show} title="설정" showFooter={false} panelClass="mx-4 max-w-sm" onCancel={onClose}>
  <div class="flex flex-col gap-5 text-sm">
    <div role="radiogroup" aria-label="테마" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
      <span>테마</span>
      <span class="inline-flex overflow-hidden rounded-md border border-border">
        {#each themes as { value, label, icon } (value)}
          <label
            title={label}
            class="relative flex h-8 w-10 cursor-pointer items-center justify-center border-l border-border text-muted-foreground first:border-l-0 not-has-checked:hover:bg-accent has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:outline-2 has-focus-visible:-outline-offset-4 has-focus-visible:outline-current"
          >
            <input
              type="radio"
              name="site-theme"
              class="sr-only"
              aria-label={label}
              {value}
              checked={$siteSettings.theme === value}
              onchange={() => setTheme(value)}
            />
            <ZIcon path={icon} size={18} />
          </label>
        {/each}
      </span>
    </div>
    <div class="flex items-center justify-between gap-4">
      <span>문단 번호 표시</span>
      <ZToggle label="문단 번호 표시" checked={$siteSettings.headingNumbers} onchange={({ checked }) => setHeadingNumbers(checked)} />
    </div>
    <div class="flex items-center justify-between gap-4">
      <label for="site-toc-depth">목차 깊이</label>
      <select
        id="site-toc-depth"
        class="z-select w-auto!"
        value={$siteSettings.tocDepth}
        onchange={(e) => setTocDepth(Number(e.currentTarget.value) as TocDepth)}
      >
        {#each TOC_DEPTHS as depth (depth)}
          <option value={depth}>{depth === 6 ? '6단계 (기본)' : `${depth}단계`}</option>
        {/each}
      </select>
    </div>
  </div>
</ZModal>

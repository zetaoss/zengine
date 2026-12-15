<script lang="ts">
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

  const themes: Array<{ value: Theme; label: string }> = [
    { value: 'system', label: '시스템' },
    { value: 'light', label: '밝게' },
    { value: 'dark', label: '어둡게' },
  ]
</script>

<ZModal {show} title="설정" showFooter={false} panelClass="mx-4 max-w-sm" onCancel={onClose}>
  <div class="flex flex-col gap-5 text-sm">
    <div role="radiogroup" aria-label="테마" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
      <span>테마</span>
      <span class="flex gap-4">
        {#each themes as { value, label } (value)}
          <label class="flex cursor-pointer items-center gap-1.5">
            <input type="radio" name="site-theme" {value} checked={$siteSettings.theme === value} onchange={() => setTheme(value)} />
            {label}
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

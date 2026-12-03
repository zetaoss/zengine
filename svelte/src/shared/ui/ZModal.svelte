<script lang="ts">
  import { mdiClose } from '@mdi/js'
  import { onMount } from 'svelte'

  import CButton, { type ButtonVariant } from '#shared/ui/CButton.svelte'
  import ZIcon from '#shared/ui/ZIcon.svelte'

  type ModalCallback = () => void | Promise<void>

  export let show = false
  export let title = ''
  export let okText = '확인'
  export let okVariant: ButtonVariant = 'destructive'
  export let okDisabled = false
  export let cancelText = '취소'
  export let showCancel = true
  export let showFooter = true
  export let closable = true
  export let backdropClosable = true
  export let panelClass = 'max-w-[60vw] md:max-w-[40vw]'
  export let sectionClass = 'min-h-0 flex-1 overflow-y-auto p-5'
  export let onOk: ModalCallback | undefined = undefined
  export let onCancel: ModalCallback | undefined = undefined

  // Moves focus into the dialog, keeps Tab inside it and gives focus back on close.
  function holdFocus(panel: HTMLElement) {
    const opener = document.activeElement
    if (!panel.contains(opener)) panel.focus()

    function onKeydown(e: KeyboardEvent) {
      if (e.key !== 'Tab') return
      const items = [...panel.querySelectorAll<HTMLElement>('a[href], button, input, select, textarea, [tabindex]')].filter(
        (el) => el.tabIndex >= 0 && !el.matches(':disabled') && el.getClientRects().length > 0,
      )
      const edge = e.shiftKey ? items[0] : items[items.length - 1]
      const active = document.activeElement
      if (items.length === 0) e.preventDefault()
      else if (active === edge || active === panel) {
        if (active === panel && !e.shiftKey) return
        e.preventDefault()
        ;(e.shiftKey ? items[items.length - 1] : items[0]).focus()
      }
    }

    panel.addEventListener('keydown', onKeydown)
    return {
      destroy() {
        panel.removeEventListener('keydown', onKeydown)
        if (opener instanceof HTMLElement && opener.isConnected) opener.focus({ preventScroll: true })
      },
    }
  }

  onMount(() => {
    function onKeyup(e: KeyboardEvent) {
      if (e.key === 'Escape' && show && closable) void onCancel?.()
    }

    document.addEventListener('keyup', onKeyup)
    return () => {
      document.removeEventListener('keyup', onKeyup)
    }
  })
</script>

{#if show}
  <div class="fixed inset-0 z-40 flex items-center justify-center bg-foreground/40">
    {#if backdropClosable}
      <button type="button" tabindex="-1" class="absolute inset-0 cursor-default bg-transparent" aria-label="닫기" onclick={() => void onCancel?.()}
      ></button>
    {/if}

    <div
      use:holdFocus
      role="dialog"
      aria-modal="true"
      aria-label={title || undefined}
      tabindex="-1"
      class={`relative flex max-h-[calc(100dvh-2rem)] w-full min-h-0 flex-col overflow-hidden rounded-md border bg-background outline-none ${panelClass}`}
    >
      {#if title || $$slots.title}
        <header class="flex min-h-12 items-stretch justify-between gap-2 border-b pl-5">
          <div role="heading" aria-level="2" class="m-0 flex min-w-0 items-center gap-2 py-3 text-base font-semibold leading-tight">
            <slot name="title"><span>{title}</span></slot>
          </div>
          {#if closable}
            <CButton variant="ghost" title="닫기" class="self-stretch rounded-none px-4 py-0" onclick={() => void onCancel?.()}>
              <ZIcon path={mdiClose} />
            </CButton>
          {/if}
        </header>
      {:else if closable}
        <div class="flex justify-end border-b px-3 py-2">
          <CButton variant="ghost" title="닫기" onclick={() => void onCancel?.()}>
            <ZIcon path={mdiClose} />
          </CButton>
        </div>
      {/if}

      <section class={sectionClass}>
        <slot />
      </section>

      {#if showFooter}
        <footer class="flex justify-center gap-3 border-t px-4 py-3">
          <CButton variant={okVariant} disabled={okDisabled} onclick={() => !okDisabled && void onOk?.()}>
            {okText}
          </CButton>
          {#if showCancel}
            <CButton variant="outline" onclick={() => void onCancel?.()}>{cancelText}</CButton>
          {/if}
        </footer>
      {/if}
    </div>
  </div>
{/if}

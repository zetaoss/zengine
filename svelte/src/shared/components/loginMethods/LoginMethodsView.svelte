<svelte:options runes={true} />

<script lang="ts">
  import { onMount } from 'svelte'
  import { SvelteURL } from 'svelte/reactivity'

  import CButton from '#shared/ui/CButton.svelte'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'

  import {
    errorMessage,
    pendingAccount,
    type PendingLink,
    PROVIDERS,
    providerLabel,
    reauthHref,
    unusableNote,
    type Methods,
  } from './loginMethods.ts'

  let { embedded = false }: { embedded?: boolean } = $props()
  const RETURNTO = $derived(embedded ? 'Special:Preferences' : ':/account/login-methods')

  let loading = $state(true)
  let busy = $state(false)
  let methods = $state<Methods | null>(null)
  let message = $state('')
  let confirmPasswordRemove = $state(false)
  let pending = $state<PendingLink | null>(null)

  const usableCount = $derived(methods ? (methods.has_password ? 1 : 0) + methods.socials.filter((s) => s.usable).length : 0)

  async function load() {
    const res = await fetch('/w/rest.php/social/methods', { credentials: 'same-origin', cache: 'no-store' })
    if (res.status === 401) {
      window.location.href = `/login?returnto=${encodeURIComponent(RETURNTO)}`
      return
    }
    const data = (await res.json()) as Methods & { code?: string }
    if (!res.ok) {
      message = errorMessage(data.code)
      return
    }
    methods = data
  }

  async function csrfToken(): Promise<string> {
    const res = await fetch('/w/api.php?action=query&meta=tokens&type=csrf&format=json', {
      credentials: 'same-origin',
      cache: 'no-store',
    })
    const data = (await res.json()) as { query?: { tokens?: { csrftoken?: string } } }
    return data.query?.tokens?.csrftoken ?? ''
  }

  async function post(path: string, body: Record<string, unknown> = {}) {
    const token = await csrfToken()
    const res = await fetch(`/w/rest.php/social/${path}`, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...body, token }),
    })
    return { ok: res.ok, data: (await res.json()) as unknown }
  }

  function showLoginMethodsTab(url: URL) {
    url.hash = ''
    window.history.replaceState(window.history.state, '', url)
    window.location.hash = 'mw-prefsection-loginmethods'
  }

  function closePending() {
    pending = null
    const url = new SvelteURL(window.location.href)
    url.searchParams.delete('zeta-pending')
    window.history.replaceState(window.history.state, '', url)
  }

  async function confirmPending() {
    const { ok, data } = await post('pending/confirm')
    if (ok) {
      pending = data as PendingLink
      return
    }
    message = errorMessage((data as { code?: string }).code)
    closePending()
  }

  async function linkPending() {
    if (!pending) return
    const code = await change('link', { pending: true, confirm_id: pending.confirm_id })
    if (code === 'reauth_required' || code === 'failed') return
    if (code === 'stale_confirmation') {
      try {
        await confirmPending()
      } catch (e) {
        console.error(e)
        message = errorMessage()
      }
      return
    }
    closePending()
  }

  // Returns the error code, or undefined when the change was made.
  async function change(path: 'link' | 'unlink' | 'password-remove', body: Record<string, unknown> = {}): Promise<string | undefined> {
    busy = true
    message = ''
    try {
      const result = await post(path, body)
      const data = result.data as Methods & { code?: string }
      if (!result.ok) {
        message = errorMessage(data.code)
        if (data.code === 'reauth_required') await load()
        return data.code ?? 'failed'
      }
      methods = data
      message =
        path === 'link' ? '소셜 계정을 연결했습니다.' : path === 'unlink' ? '소셜 계정 연결을 해제했습니다.' : '비밀번호를 제거했습니다.'
      confirmPasswordRemove = false
    } catch (e) {
      console.error(e)
      message = errorMessage()
      return 'failed'
    } finally {
      busy = false
    }
  }

  function socialOf(provider: string) {
    return methods?.socials.find((s) => s.provider === provider)
  }

  function formatTime(iso: string) {
    return new Date(iso).toLocaleString('ko-KR')
  }

  onMount(async () => {
    try {
      const url = new SvelteURL(window.location.href)
      const linkToken = embedded ? url.searchParams.get('zeta-link') : null
      if (linkToken) {
        url.searchParams.delete('zeta-link')
        showLoginMethodsTab(url)
        await change('link', { link_token: linkToken })
      }
      await load()
      if (embedded && methods && url.searchParams.has('zeta-pending')) {
        showLoginMethodsTab(url)
        await confirmPending()
      }
    } catch (e) {
      console.error(e)
      message = errorMessage()
    } finally {
      loading = false
    }
  })
</script>

<div class={embedded ? 'w-full' : 'z-card mx-auto my-6 w-full rounded border p-4 md:my-10 md:w-[50vw] md:min-w-100 md:p-7'}>
  {#if !embedded}
    <div class="py-3 text-lg font-bold">로그인 수단</div>
    <hr />
  {/if}

  {#if loading}
    <div class="inline-flex items-center gap-2 py-5"><ZSpinner /> 불러오는 중...</div>
  {:else if methods}
    <p class="py-4 text-sm">
      {methods.user_name} 계정에 로그인하는 방법입니다. 로그인 수단은 최소 하나가 남아 있어야 합니다.
    </p>

    {#if pending}
      <div class="mb-4 rounded border p-3 text-sm">
        <p class="mb-2">
          <strong>{pendingAccount(pending)}</strong>을(를) 위키 계정 <strong>{pending.user_name}</strong>에 연결합니다.
          {#if !methods.reauth_ok}연결하려면 먼저 다시 인증해야 합니다.{/if}
        </p>
        <div class="flex gap-2">
          {#if methods.reauth_ok}
            <CButton disabled={busy} onclick={() => void linkPending()}>연결</CButton>
          {:else}
            <CButton href={reauthHref(RETURNTO, 'zeta-pending=1')}>재인증</CButton>
          {/if}
          <CButton variant="outline" disabled={busy} onclick={closePending}>취소</CButton>
        </div>
      </div>
    {:else if !methods.reauth_ok}
      <div class="mb-4 flex items-center justify-between gap-3 rounded border p-3 text-sm">
        <span>로그인 수단을 바꾸려면 먼저 다시 인증해야 합니다.</span>
        <CButton href={reauthHref(RETURNTO, embedded ? 'zeta-loginmethods=1' : undefined)}>재인증</CButton>
      </div>
    {/if}

    {#if message}
      <div class="mb-4 rounded bg-a-gray-100 p-3 text-sm" role="status">{message}</div>
    {/if}

    <ul class="m-0 list-none divide-y rounded border p-0">
      <li class="flex items-center justify-between gap-3 p-3">
        <div>
          <div class="font-bold">비밀번호</div>
          <div class="text-sm text-a-gray-500">{methods.has_password ? '설정됨' : '없음'}</div>
        </div>
        {#if methods.has_password}
          <CButton
            variant="outline"
            disabled={busy || !methods.reauth_ok || usableCount < 2 || !methods.socials.some((s) => s.usable)}
            onclick={() => (confirmPasswordRemove = true)}>제거</CButton
          >
        {:else}
          <CButton variant="outline" href="/wiki/특수:비밀번호바꾸기">설정</CButton>
        {/if}
      </li>
      {#if confirmPasswordRemove}
        <li class="p-3 text-sm">
          <p class="mb-2">비밀번호를 제거하면 연결된 소셜 계정으로만 로그인합니다. 이 계정의 봇 비밀번호도 모두 무효가 됩니다.</p>
          <div class="flex gap-2">
            <CButton disabled={busy} onclick={() => void change('password-remove')}>비밀번호 제거</CButton>
            <CButton variant="outline" onclick={() => (confirmPasswordRemove = false)}>취소</CButton>
          </div>
        </li>
      {/if}
      {#each PROVIDERS as provider (provider)}
        {@const social = socialOf(provider)}
        <li class="flex items-center justify-between gap-3 p-3">
          <div>
            <div class="font-bold">{providerLabel(provider)}</div>
            <div class="text-sm text-a-gray-500">
              {#if !social}
                연결 안 됨
              {:else if social.usable}
                연결됨
              {:else}
                {unusableNote(provider, social.reason)}
              {/if}
            </div>
          </div>
          {#if social}
            <CButton
              variant="outline"
              disabled={busy || !methods.reauth_ok || (social.usable && usableCount < 2)}
              onclick={() => void change('unlink', { id: social.id })}>연결 해제</CButton
            >
          {:else if methods.enabled_providers.includes(provider)}
            <CButton variant="outline" disabled={busy || !methods.reauth_ok} href={`/auth/redirect/${provider}?mode=link`}>연결</CButton>
          {/if}
        </li>
      {/each}
    </ul>

    {#if !methods.email_confirmed}
      <p class="mt-4 text-sm">
        {methods.email_set ? '이메일을 인증하면' : '이메일을 등록하면'} 소셜 계정을 쓸 수 없게 되어도 비밀번호 재설정으로 계정을 되찾을 수 있습니다.
        <a class="underline" href="/wiki/특수:환경설정">환경 설정</a>
      </p>
    {/if}

    {#if methods.history.length > 0}
      <div class="mt-6 text-sm">
        <div class="mb-1 font-bold">최근 변경</div>
        <ul>
          {#each methods.history as h, i (i)}
            <li>
              {formatTime(h.timestamp)} · {h.action === 'link'
                ? `${providerLabel(h.provider)} 연결`
                : h.action === 'unlink'
                  ? `${providerLabel(h.provider)} 연결 해제`
                  : h.action === 'password-remove'
                    ? '비밀번호 제거'
                    : h.action}
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  {:else if message}
    <div class="my-4 rounded bg-a-gray-100 p-3 text-sm">{message}</div>
  {/if}
</div>

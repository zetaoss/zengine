<svelte:options runes={true} />

<script lang="ts">
  import { onMount } from 'svelte'
  import { SvelteURL } from 'svelte/reactivity'

  import CButton from '#shared/ui/CButton.svelte'
  import { showConfirm } from '#shared/ui/confirm/confirm.ts'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'
  import { getLoginHref } from '#shared/utils/login.ts'

  import {
    errorMessage,
    PROVIDERS,
    providerLabel,
    reauthHref,
    reauthReturnQuery,
    unusableNote,
    type Methods,
    type SocialLink,
  } from './loginMethods.ts'

  let { embedded = false }: { embedded?: boolean } = $props()
  const RETURNTO = $derived(embedded ? 'Special:Preferences' : ':/account/login-methods')

  let loading = $state(true)
  let busy = $state(false)
  let methods = $state<Methods | null>(null)
  let message = $state('')
  let pendingLink = $state('')

  const usableCount = $derived(methods ? (methods.has_password ? 1 : 0) + methods.socials.filter((s) => s.usable).length : 0)

  async function load() {
    const res = await fetch('/w/rest.php/social/methods', { credentials: 'same-origin', cache: 'no-store' })
    if (res.status === 401) {
      window.location.href = getLoginHref(RETURNTO)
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

  async function change(path: 'link' | 'unlink' | 'password-remove', body: Record<string, unknown> = {}) {
    busy = true
    message = ''
    try {
      const token = await csrfToken()
      const res = await fetch(`/w/rest.php/social/${path}`, {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...body, token }),
      })
      const data = (await res.json()) as Methods & { code?: string }
      if (!res.ok) {
        message = errorMessage(data.code)
        if (data.code === 'reauth_required') {
          if (path === 'link') {
            pendingLink = String(body.link_token)
            message = '재인증하면 소셜 계정 연결을 이어서 진행합니다.'
          }
          await load()
        }
        return
      }
      methods = data
      message =
        path === 'link' ? '소셜 계정을 연결했습니다.' : path === 'unlink' ? '소셜 계정 연결을 해제했습니다.' : '비밀번호를 제거했습니다.'
    } catch (e) {
      console.error(e)
      message = errorMessage()
    } finally {
      busy = false
    }
  }

  async function unlink(social: SocialLink) {
    const label = providerLabel(social.provider)
    const ok = await showConfirm(`${label} 연결을 해제하시겠습니까?`, {
      details: ['다른 기기에서 로그아웃됩니다.', `이 ${label} 계정으로 로그인할 수 없습니다.`],
      okText: '연결 해제',
      okVariant: 'destructive',
    })
    if (ok) await change('unlink', { id: social.id })
  }

  async function removePassword() {
    const ok = await showConfirm('비밀번호를 제거하시겠습니까?', {
      details: ['다른 기기에서 로그아웃됩니다.', '봇 비밀번호가 무효화됩니다.', '연결된 소셜 계정으로만 로그인할 수 있습니다.'],
      okText: '제거',
      okVariant: 'destructive',
    })
    if (ok) await change('password-remove')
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
        window.history.replaceState(window.history.state, '', url)
        await change('link', { link_token: linkToken })
      }
      await load()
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
    <div class="py-3 text-lg font-bold">로그인 방법</div>
    <hr />
  {/if}

  {#if loading}
    <div class="inline-flex items-center gap-2 py-5"><ZSpinner /> 불러오는 중...</div>
  {:else if methods}
    <p class="py-4 text-sm">
      {methods.user_name} 계정에 로그인하는 방법입니다. 최소 하나는 남아 있어야 합니다.
    </p>

    {#if !methods.reauth_ok}
      <div class="mb-4 flex items-center justify-between gap-3 rounded border p-3 text-sm">
        <span>비밀번호를 제거하거나 소셜 계정을 연결하려면 재인증이 필요합니다.</span>
        <CButton href={reauthHref(RETURNTO, embedded ? reauthReturnQuery(pendingLink) : undefined)}>재인증</CButton>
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
            variant="destructive"
            disabled={busy || !methods.reauth_ok || usableCount < 2 || !methods.socials.some((s) => s.usable)}
            onclick={() => void removePassword()}>제거</CButton
          >
        {:else}
          <CButton variant="outline" href="/wiki/특수:비밀번호바꾸기">설정</CButton>
        {/if}
      </li>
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
                {unusableNote(provider)}
              {/if}
            </div>
          </div>
          {#if social}
            <CButton variant="destructive" disabled={busy || (social.usable && usableCount < 2)} onclick={() => void unlink(social)}
              >연결 해제</CButton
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

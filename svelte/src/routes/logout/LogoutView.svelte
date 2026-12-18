<svelte:options runes={true} />

<script lang="ts">
  import { getWikiViewHref } from '#shared/utils/wikiLink.ts'
  import { onMount } from 'svelte'

  import { page } from '$app/state'
  import CButton from '#shared/ui/CButton.svelte'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'
  import httpy, { HttpyError } from '#shared/utils/httpy.ts'

  interface MwApiError {
    code?: string
    info?: string
  }

  interface MwTokenResponse {
    error?: MwApiError
    query?: { tokens?: { csrftoken?: string } }
  }

  interface MwLogoutResponse {
    error?: MwApiError
  }

  let loading = $state(true)
  let errorMessage = $state('')

  function getReturnto() {
    const returnto = (page.url.searchParams.get('returnto') ?? '').trim()
    if (returnto.startsWith(':')) {
      const route = returnto.slice(1)
      if (route.startsWith('/') && !route.startsWith('//')) {
        return route
      }
    }

    return returnto.length > 0 ? getWikiViewHref(returnto) : '/'
  }

  async function getCsrfToken(): Promise<[string, HttpyError | null]> {
    const [data, err] = await httpy.get<MwTokenResponse>('/w/api.php', {
      action: 'query',
      meta: 'tokens',
      type: 'csrf',
      format: 'json',
    })
    if (err) return ['', err]

    if (data.error) {
      return ['', new HttpyError(200, 'BAD_DATA', data.error.info ?? data.error.code ?? 'CSRF 토큰 조회에 실패했습니다.')]
    }

    const token = data.query?.tokens?.csrftoken ?? ''
    if (!token) return ['', new HttpyError(200, 'BAD_DATA', 'CSRF 토큰을 받지 못했습니다.')]
    return [token, null]
  }

  async function mwLogout() {
    const [token, tokenErr] = await getCsrfToken()
    if (tokenErr) throw tokenErr

    const form = new FormData()
    form.append('action', 'logout')
    form.append('format', 'json')
    form.append('token', token)

    const [data, logoutErr] = await httpy.post<MwLogoutResponse>('/w/api.php', form)
    if (logoutErr) throw logoutErr

    if (data.error) {
      throw new HttpyError(200, 'BAD_DATA', data.error.info ?? data.error.code ?? '로그아웃 요청이 거부되었습니다.')
    }
  }

  async function runLogout() {
    loading = true
    errorMessage = ''

    try {
      await mwLogout()
      window.location.href = getReturnto()
    } catch (e) {
      console.error(e)
      errorMessage = e instanceof Error && e.message ? e.message : '로그아웃 처리 중 오류가 발생했습니다.'
      loading = false
    }
  }

  onMount(() => {
    void runLogout()
  })
</script>

<div class="mx-auto w-[75%] max-w-xl py-20">
  {#if loading}
    <div class="text-center">
      <div class="inline-flex items-center gap-2">
        <ZSpinner />
        <div>로그아웃 중...</div>
      </div>
    </div>
  {:else if errorMessage}
    <div class="rounded border bg-background p-6">
      <div class="mb-4 rounded bg-a-red-400 p-3 text-sm">
        로그아웃에 실패했습니다: {errorMessage}
      </div>
      <div class="flex gap-2">
        <CButton type="button" onclick={() => void runLogout()}>다시 시도</CButton>
        <CButton href="/" variant="outline">홈으로 이동</CButton>
      </div>
    </div>
  {/if}
</div>

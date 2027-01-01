<svelte:options runes={true} />

<script lang="ts">
  import { mdiAccount, mdiGithub, mdiGoogle, mdiLock } from '@mdi/js'
  import { tick } from 'svelte'

  import { page } from '$app/state'
  import useAuthStore from '#lib/stores/auth.ts'
  import { getReturntoHref, getReturntoRoute } from '#lib/utils/returnto.ts'
  import CButton from '#shared/ui/CButton.svelte'
  import ZIcon from '#shared/ui/ZIcon.svelte'

  import doLogin, { type Captcha, getContinueHref, getFailMessage, getLoginNeeds, getNativeLoginHref } from './login'

  const auth = useAuthStore()

  let message = $state('')
  let username = $state('')
  let password = $state('')
  let loading = $state(false)
  let attempted = $state(false)
  let captcha = $state<Captcha | null>(null)
  let captchaWord = $state('')
  let captchaAgain = $state(false)
  let captchaInput = $state<HTMLInputElement | null>(null)
  let showNativeLink = $state(false)

  let returnto = $derived(page.url.searchParams.get('returnto')?.trim() ?? '')
  let returntoquery = $derived(page.url.searchParams.get('returntoquery')?.trim() ?? '')
  let errorParam = $derived(page.url.searchParams.get('error')?.trim() ?? '')

  function socialErrorMessage(code: string): string {
    const byCode: Record<string, string> = {
      social_auth_failed: '소셜 인증에 실패했습니다.',
      invalid_social_id: '소셜 계정 식별값이 올바르지 않습니다.',
      social_link_failed: '소셜 계정 연결에 실패했습니다.',
      social_reauth_mismatch: '로그인한 계정에 연결된 소셜 계정으로 다시 인증하세요.',
    }
    return byCode[code] ?? `로그인 오류: ${code}`
  }

  function redirectAfterLogin() {
    window.location.href = getReturntoHref(returnto, window.location.origin, returntoquery)
  }

  function socialHref(provider: 'google' | 'github') {
    let href = `/auth/redirect/${provider}`

    if (returnto) {
      href += `?returnto=${encodeURIComponent(getReturntoRoute(returnto, returntoquery))}`
    }

    return href
  }

  async function login() {
    if (!username || !password || loading || (captcha && !captchaWord.trim())) return

    message = ''
    attempted = true
    showNativeLink = false
    loading = true

    const sent = captcha ? { id: captcha.id, word: captchaWord.trim() } : undefined
    const [clientLogin, err] = await doLogin(username, password, window.location.origin, sent)
    if (err) {
      message = err.message
      loading = false
      return
    }

    if (!clientLogin) {
      message = 'Login failed (empty response).'
      loading = false
      return
    }

    if (clientLogin.status === 'PASS') {
      await auth.update()
      redirectAfterLogin()
      return
    }

    if (clientLogin.status === 'UI') {
      window.location.href = getContinueHref(returnto, returntoquery)
      return
    }

    const [needs, needsErr] = await getLoginNeeds()
    if (needs?.kind === 'unsupported') {
      window.location.href = getNativeLoginHref(returnto, returntoquery)
      return
    }

    message = getFailMessage(clientLogin, needs, sent !== undefined)
    showNativeLink = needsErr !== null
    captcha = needs?.kind === 'captcha' ? needs.captcha : null
    captchaWord = ''
    captchaAgain = sent !== undefined
    loading = false

    await tick()
    captchaInput?.focus()
  }

  $effect(() => {
    if (attempted || message.length > 0) return
    if (!errorParam) return

    message = socialErrorMessage(errorParam)
  })
</script>

<div class="mx-auto w-[75%] max-w-xl pb-20 pt-10">
  <div class="rounded border bg-background p-6">
    <div class="py-3">소셜 로그인</div>

    <div class="flex flex-col gap-2">
      <CButton class="py-5 w-full" size="lg" href={socialHref('google')} rel="external" data-sveltekit-reload>
        <ZIcon path={mdiGoogle} />
        Login with Google
      </CButton>

      <CButton class="py-5 w-full" size="lg" href={socialHref('github')} rel="external" data-sveltekit-reload>
        <ZIcon path={mdiGithub} />
        Log in with GitHub
      </CButton>
    </div>

    <div class="relative my-6 overflow-hidden text-center text-a-gray-400">
      <span class="relative px-3">
        또는
        <span class="absolute right-full top-2.5 w-250 border-t border-border"></span>
        <span class="absolute left-full top-2.5 w-250 border-t border-border"></span>
      </span>
    </div>

    <div class="py-3">아이디 로그인</div>

    {#if message}
      <div class="rounded bg-a-red-400 p-2 px-4 text-sm">
        {message}
      </div>
    {/if}

    {#if showNativeLink}
      <p class="py-2 text-sm">
        계속 로그인되지 않으면
        <a class="underline" href={getNativeLoginHref(returnto, returntoquery)} rel="external">기본 로그인 화면</a>을 이용해 주세요.
      </p>
    {/if}

    <form
      onsubmit={(e) => {
        e.preventDefault()
        void login()
      }}
    >
      <div class="my-1 flex">
        <span class="inline-flex items-center rounded-l border border-r-0 bg-a-gray-200 px-3 text-a-gray-500">
          <ZIcon path={mdiAccount} size={24} />
        </span>
        <input
          bind:value={username}
          aria-label="username"
          type="text"
          class="block w-full min-w-0 flex-1 rounded-none rounded-r border bg-background p-2.5 text-sm text-foreground focus:border-a-blue-500 focus:outline-none focus:ring"
          placeholder="사용자명"
          required
        />
      </div>

      <div class="my-1 flex">
        <span class="inline-flex items-center rounded-l border border-r-0 bg-a-gray-200 px-3 text-a-gray-500">
          <ZIcon path={mdiLock} size={24} />
        </span>
        <input
          bind:value={password}
          aria-label="password"
          type="password"
          class="block w-full min-w-0 flex-1 rounded-none rounded-r border bg-background p-2.5 text-sm text-foreground focus:border-a-blue-500 focus:outline-none focus:ring"
          placeholder="패스워드"
          required
          autocomplete="on"
        />
      </div>

      {#if captcha}
        <div class="my-3 rounded border p-3">
          <p id="captcha-note" class="text-sm" role="status">
            {captchaAgain ? '새 문제가 나왔습니다. 다시 풀어 주세요.' : '로그인을 계속하려면 아래 문제를 풀어 주세요.'}
          </p>
          <div class="mt-2 flex items-center gap-2">
            <label for="captcha-word" class="whitespace-nowrap">{captcha.question}</label>
            <input
              bind:this={captchaInput}
              bind:value={captchaWord}
              id="captcha-word"
              aria-describedby="captcha-note"
              type="text"
              class="block w-full min-w-0 flex-1 rounded border bg-background p-2.5 text-sm text-foreground focus:border-a-blue-500 focus:outline-none focus:ring"
              placeholder="정답"
              required
              autocomplete="off"
            />
          </div>
        </div>
      {/if}

      <CButton
        type="submit"
        size="lg"
        class="py-5 w-full h-auto"
        disabled={loading || username === '' || password === '' || (captcha !== null && captchaWord.trim() === '')}
      >
        {#if loading}
          로그인 중...
        {:else}
          로그인
        {/if}
      </CButton>
    </form>

    <div class="py-6">
      <div class="float-left">
        <a class="hover:no-underline" href="/wiki/특수:비밀번호재설정" rel="external">패스워드를 잊으셨나요?</a>
      </div>
      <div class="float-right">
        <a class="hover:no-underline" href="/wiki/특수:계정만들기" rel="external">새 계정 만들기</a>
      </div>
    </div>
  </div>
</div>

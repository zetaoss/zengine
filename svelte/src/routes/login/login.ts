import httpy, { HttpyError } from '#shared/utils/httpy.ts'

interface LoginTokenData {
  query: {
    tokens: {
      logintoken: string
    }
  }
}

export interface ClientLogin {
  status: string
  message?: string
  messagecode?: string
  username?: string
  redirecturl?: string
}

interface ClientLoginData {
  clientlogin: ClientLogin
}

export interface Captcha {
  id: string
  question: string
}

export type LoginNeeds = { kind: 'password' } | { kind: 'captcha'; captcha: Captcha } | { kind: 'unsupported' }

export interface AuthRequest {
  id: string
  required: string
  metadata?: { type?: string }
  fields?: Record<string, { value?: string }>
}

interface AuthRequestsData {
  query?: {
    authmanagerinfo?: {
      requests?: AuthRequest[]
    }
  }
}

export function classifyRequests(requests: AuthRequest[]): LoginNeeds {
  if (!requests.some((r) => r.fields?.username && r.fields.password)) return { kind: 'unsupported' }

  let captcha: Captcha | null = null
  for (const r of requests) {
    if (r.required !== 'required') continue
    const id = r.fields?.captchaId?.value
    const question = r.fields?.captchaInfo?.value
    if (captcha || r.metadata?.type !== 'simple' || !id || !question || !r.fields?.captchaWord) return { kind: 'unsupported' }
    captcha = { id, question }
  }
  return captcha ? { kind: 'captcha', captcha } : { kind: 'password' }
}

export async function getLoginNeeds(): Promise<[LoginNeeds | null, HttpyError | null]> {
  const form = new FormData()
  Object.entries({
    format: 'json',
    formatversion: '2',
    action: 'query',
    meta: 'authmanagerinfo',
    amirequestsfor: 'login',
  }).forEach(([k, v]) => form.append(k, v))

  const [data, err] = await httpy.post<AuthRequestsData>('/w/api.php', form)
  if (err) return [null, err]

  const requests = data?.query?.authmanagerinfo?.requests
  if (!Array.isArray(requests)) return [null, new HttpyError(0, 'BAD_DATA', 'missing login requests')]

  return [classifyRequests(requests), null]
}

async function getLogintoken(): Promise<[string, HttpyError | null]> {
  const [data, err] = await httpy.get<LoginTokenData>('/w/api.php', {
    format: 'json',
    action: 'query',
    meta: 'tokens',
    type: 'login',
  })

  if (err) return ['', err]

  const token = data.query?.tokens?.logintoken ?? ''
  if (token.length === 0) {
    return ['', new HttpyError(0, 'BAD_DATA', 'missing login token')]
  }

  return [token, null]
}

export default async function doLogin(
  username: string,
  password: string,
  loginreturnurl: string,
  captcha?: { id: string; word: string },
): Promise<[ClientLogin | null, HttpyError | null]> {
  const [logintoken, err] = await getLogintoken()
  if (err) return [null, err]

  const params = {
    format: 'json',
    action: 'clientlogin',
    loginreturnurl,
    logintoken,
    username,
    password,
    rememberMe: '1',
    captchaId: captcha?.id,
    captchaWord: captcha?.word,
  }

  const form = new FormData()
  Object.entries(params).forEach(([k, v]) => {
    if (v != null) form.append(k, String(v))
  })

  const [data, err2] = await httpy.post<ClientLoginData>('/w/api.php', form)
  if (err2) return [null, err2]
  if (!data?.clientlogin) return [null, new HttpyError(0, 'BAD_DATA', 'empty login response')]

  return [data.clientlogin, null]
}

export function getFailMessage(result: ClientLogin, needs: LoginNeeds | null, captchaSent: boolean): string {
  if (result.messagecode === 'captcha-login-required' && needs?.kind === 'captcha') return ''
  if (result.messagecode === 'wrongpassword' && captchaSent) return '로그인하지 못했습니다. 비밀번호와 문제의 답을 확인해 주세요.'
  return result.message || `Login failed: ${result.status}`
}

function getMediaWikiLoginHref(params: Record<string, string>, returnto: string, returntoquery: string): string {
  const q = new URLSearchParams({ title: 'Special:UserLogin', ...params, returnto: returnto || ':/' })
  if (returnto && returntoquery) q.set('returntoquery', returntoquery)
  return `/w/index.php?${q}`
}

export function getContinueHref(returnto: string, returntoquery = ''): string {
  return getMediaWikiLoginHref({ authAction: 'login-continue' }, returnto, returntoquery)
}

export function getNativeLoginHref(returnto: string, returntoquery = ''): string {
  return getMediaWikiLoginHref({ force: '1' }, returnto, returntoquery)
}

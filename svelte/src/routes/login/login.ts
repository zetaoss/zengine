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
  username?: string
  redirecturl?: string
}

interface ClientLoginData {
  clientlogin: ClientLogin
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

// MediaWiki's own login page finishes a login that needs another step, such as a two-factor code.
export function getContinueHref(returnto: string): string {
  const q = new URLSearchParams({ title: 'Special:UserLogin', authAction: 'login-continue' })
  if (returnto) q.set('returnto', returnto)
  return `/w/index.php?${q}`
}

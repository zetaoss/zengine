export interface SocialLink {
  id: number
  provider: string
  usable: boolean
  reason: 'deauthorized' | 'disabled' | null
}

export interface HistoryEntry {
  action: string
  timestamp: string
  provider: string
}

export interface Methods {
  user_name: string
  has_password: boolean
  socials: SocialLink[]
  enabled_providers: string[]
  email_set: boolean
  email_confirmed: boolean
  reauth_ok: boolean
  history: HistoryEntry[]
}

export const PROVIDERS = ['google', 'github', 'facebook'] as const

const LABELS: Record<string, string> = { google: 'Google', github: 'GitHub', facebook: 'Facebook' }

export function providerLabel(provider: string): string {
  return LABELS[provider] ?? provider
}

const MESSAGES: Record<string, string> = {
  reauth_required: '재인증이 필요합니다. 재인증한 뒤 다시 시도하세요.',
  last_method: '로그인 방법은 최소 하나가 남아 있어야 합니다.',
  no_password: '비밀번호가 설정되어 있지 않습니다.',
  not_found: '연결을 찾을 수 없습니다. 새로 고친 뒤 다시 시도하세요.',
  not_allowed: '이 계정에서는 비밀번호를 제거할 수 없습니다.',
  linked_elsewhere: '이미 다른 계정에 연결된 소셜 계정입니다.',
  provider_already_linked: '이 제공자의 다른 계정이 이미 연결되어 있습니다.',
  provider_disabled: '이 소셜 로그인은 현재 사용할 수 없습니다.',
  invalid_token: '연결 요청이 만료되었거나 유효하지 않습니다. 다시 시도하세요.',
}

export function errorMessage(code?: string): string {
  return (code && MESSAGES[code]) || '처리하지 못했습니다. 잠시 뒤 다시 시도하세요.'
}

export function unusableNote(provider: string, reason: SocialLink['reason']): string {
  if (reason === 'disabled') return `연결됨, 사용할 수 없음 (지금은 ${providerLabel(provider)} 로그인을 지원하지 않음)`
  return `연결됨, 사용할 수 없음 (${providerLabel(provider)}로 다시 로그인하면 복구)`
}

// Coming back with the link token resumes a connection that was refused for lack of reauthentication.
export function reauthReturnQuery(pendingLink: string): string {
  return pendingLink ? `zeta-link=${encodeURIComponent(pendingLink)}` : 'zeta-loginmethods=1'
}

export function reauthHref(returnto: string, returntoquery?: string): string {
  const q = new URLSearchParams({ title: 'Special:UserLogin', force: 'ZetaLoginMethods', returnto })
  if (returntoquery) q.set('returntoquery', returntoquery)
  return `/w/index.php?${q.toString()}`
}

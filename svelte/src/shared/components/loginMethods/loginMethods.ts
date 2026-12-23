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

export interface PendingLink {
  user_name: string
  provider: string
  display_label: string
  confirm_id: string
}

// Where the login sends the browser to finish connecting a social account from the signup page.
export const PENDING_RETURNTO = ':/w/index.php?title=Special:Preferences&zeta-pending=1'

export const PROVIDERS = ['google', 'github', 'facebook'] as const

const LABELS: Record<string, string> = { google: 'Google', github: 'GitHub', facebook: 'Facebook' }

export function providerLabel(provider: string): string {
  return LABELS[provider] ?? provider
}

const MESSAGES: Record<string, string> = {
  reauth_required: '다시 인증해야 합니다. 재인증 뒤 다시 시도하세요.',
  last_method: '로그인 수단은 최소 하나가 남아 있어야 합니다.',
  no_password: '비밀번호가 설정되어 있지 않습니다.',
  not_found: '연결을 찾을 수 없습니다. 새로 고친 뒤 다시 시도하세요.',
  not_allowed: '이 계정에서는 비밀번호를 제거할 수 없습니다.',
  linked_elsewhere: '이미 다른 계정에 연결된 소셜 계정입니다.',
  provider_already_linked: '이 제공자의 다른 계정이 이미 연결되어 있습니다.',
  provider_disabled: '이 소셜 로그인은 현재 사용할 수 없습니다.',
  pending_expired: '연결 요청이 만료되었습니다. 연결할 소셜 계정으로 다시 로그인해 처음부터 진행하세요.',
  pending_user_mismatch: '진행 중에 로그인한 계정이 바뀌어 연결을 취소했습니다. 처음부터 다시 진행하세요.',
  stale_confirmation: '다른 탭에서 연결 요청이 바뀌었습니다. 아래 내용을 다시 확인하세요.',
  invalid_token: '연결 요청이 만료되었거나 유효하지 않습니다. 다시 시도하세요.',
}

export function pendingAccount(pending: PendingLink): string {
  const provider = `${providerLabel(pending.provider)} 계정`
  return pending.display_label ? `${provider} ${pending.display_label}` : provider
}

export function errorMessage(code?: string): string {
  return (code && MESSAGES[code]) || '처리하지 못했습니다. 잠시 뒤 다시 시도하세요.'
}

export function unusableNote(provider: string, reason: SocialLink['reason']): string {
  if (reason === 'disabled') return `연결됨, 사용할 수 없음 (지금은 ${providerLabel(provider)} 로그인을 지원하지 않음)`
  return `연결됨, 사용할 수 없음 (${providerLabel(provider)}로 다시 로그인하면 복구)`
}

export function reauthHref(returnto: string, returntoquery?: string): string {
  const q = new URLSearchParams({ title: 'Special:UserLogin', force: 'ZetaLoginMethods', returnto })
  if (returntoquery) q.set('returntoquery', returntoquery)
  return `/w/index.php?${q.toString()}`
}

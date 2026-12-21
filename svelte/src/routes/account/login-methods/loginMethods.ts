export interface SocialLink {
  id: number
  provider: string
  usable: boolean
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
  reauth_required: '다시 인증해야 합니다. 재인증 뒤 다시 시도하세요.',
  last_method: '로그인 수단은 최소 하나가 남아 있어야 합니다.',
  no_password: '비밀번호가 설정되어 있지 않습니다.',
  not_found: '연결을 찾을 수 없습니다. 새로 고친 뒤 다시 시도하세요.',
  not_allowed: '이 계정에서는 비밀번호를 제거할 수 없습니다.',
}

export function errorMessage(code?: string): string {
  return (code && MESSAGES[code]) || '처리하지 못했습니다. 잠시 뒤 다시 시도하세요.'
}

export function reauthHref(returnto: string): string {
  const q = new URLSearchParams({ title: 'Special:UserLogin', force: 'ZetaLoginMethods', returnto })
  return `/w/index.php?${q.toString()}`
}

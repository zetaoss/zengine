import { describe, expect, it } from 'vitest'

import { errorMessage, pendingAccount, providerLabel, reauthHref, unusableNote } from './loginMethods.ts'

describe('loginMethods', () => {
  it('builds the core reauthentication link for this page', () => {
    const u = new URL(reauthHref(':/account/login-methods'), 'https://example.org')
    expect(u.pathname).toBe('/w/index.php')
    expect(u.searchParams.get('title')).toBe('Special:UserLogin')
    expect(u.searchParams.get('force')).toBe('ZetaLoginMethods')
    expect(u.searchParams.get('returnto')).toBe(':/account/login-methods')
  })

  it('returns to the preferences login methods tab after reauthentication', () => {
    const u = new URL(reauthHref('Special:Preferences', 'zeta-loginmethods=1'), 'https://example.org')
    expect(u.searchParams.get('returnto')).toBe('Special:Preferences')
    expect(u.searchParams.get('returntoquery')).toBe('zeta-loginmethods=1')
  })

  it('maps error codes and falls back for unknown ones', () => {
    expect(errorMessage('last_method')).toContain('최소 하나')
    expect(errorMessage('nope')).toContain('다시 시도')
    expect(errorMessage()).toContain('다시 시도')
  })

  it('tells a disabled provider from a deauthorized link', () => {
    expect(unusableNote('facebook', 'deauthorized')).toContain('다시 로그인하면 복구')
    expect(unusableNote('facebook', 'disabled')).toContain('지원하지 않음')
  })

  it('names the pending social account, with or without a label', () => {
    const pending = { user_name: 'U', provider: 'google', display_label: 'ab***@example.com', confirm_id: 'x' }
    expect(pendingAccount(pending)).toBe('Google 계정 ab***@example.com')
    expect(pendingAccount({ ...pending, display_label: '' })).toBe('Google 계정')
  })

  it('labels providers', () => {
    expect(providerLabel('github')).toBe('GitHub')
    expect(providerLabel('x')).toBe('x')
  })
})

import { describe, expect, it } from 'vitest'

import { type AuthRequest, classifyRequests, getContinueHref, getFailMessage, getNativeLoginHref } from './login'

describe('getContinueHref', () => {
  it('continues the pending login on the MediaWiki login page', () => {
    const u = new URL(getContinueHref(''), 'https://example.org')
    expect(u.pathname).toBe('/w/index.php')
    expect(Object.fromEntries(u.searchParams)).toEqual({ title: 'Special:UserLogin', authAction: 'login-continue', returnto: ':/' })
  })

  it('keeps the return address', () => {
    for (const returnto of ['대문', ':/forum?page=2&q=a']) {
      const u = new URL(getContinueHref(returnto), 'https://example.org')
      expect(u.searchParams.get('returnto')).toBe(returnto)
    }
  })
})

describe('getNativeLoginHref', () => {
  it('opens the MediaWiki form with the return address and its query', () => {
    const u = new URL(getNativeLoginHref('대문', 'oldid=1&a=b'), 'https://example.org')
    expect(Object.fromEntries(u.searchParams)).toEqual({ title: 'Special:UserLogin', force: '1', returnto: '대문', returntoquery: 'oldid=1&a=b' })
  })
})

describe('classifyRequests', () => {
  const password: AuthRequest = { id: 'Password', required: 'primary-required', fields: { username: {}, password: {} } }
  const remember: AuthRequest = { id: 'RememberMe', required: 'optional', fields: {} }
  const captcha = (type: string): AuthRequest => ({
    id: 'CaptchaAuthenticationRequest',
    required: 'required',
    metadata: { type },
    fields: { captchaId: { value: '12' }, captchaInfo: { value: '48−7 =' }, captchaWord: {} },
  })
  const other: AuthRequest = { id: 'Other', required: 'required', fields: { code: {} } }

  it('needs only the password', () => {
    expect(classifyRequests([password, remember])).toEqual({ kind: 'password' })
    expect(classifyRequests([password, { ...other, required: 'optional' }])).toEqual({ kind: 'password' })
  })

  it('shows a text captcha', () => {
    expect(classifyRequests([captcha('simple'), password, remember])).toEqual({ kind: 'captcha', captcha: { id: '12', question: '48−7 =' } })
  })

  it('does not support other required input, also next to a text captcha', () => {
    for (const requests of [[captcha('image'), password], [password, other], [captcha('simple'), password, other], [other, captcha('simple'), password], [remember], []]) {
      expect(classifyRequests(requests)).toEqual({ kind: 'unsupported' })
    }
  })
})

describe('getFailMessage', () => {
  const needs = { kind: 'captcha', captcha: { id: '1', question: '1+1 =' } } as const

  it('leaves the captcha note alone when only the captcha was missing', () => {
    const result = { status: 'FAIL', message: 'step', messagecode: 'captcha-login-required' }
    expect(getFailMessage(result, needs, false)).toBe('')
    expect(getFailMessage(result, null, false)).toBe('step')
  })

  it('does not blame the password when a captcha answer was sent', () => {
    const result = { status: 'FAIL', message: 'wrong password', messagecode: 'wrongpassword' }
    expect(getFailMessage(result, needs, false)).toBe('wrong password')
    expect(getFailMessage(result, needs, true)).toContain('비밀번호와 문제의 답')
  })

  it('keeps other messages', () => {
    expect(getFailMessage({ status: 'FAIL', message: 'blocked', messagecode: 'login-throttled' }, needs, true)).toBe('blocked')
    expect(getFailMessage({ status: 'FAIL' }, null, false)).toBe('Login failed: FAIL')
  })
})

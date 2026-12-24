import { describe, expect, it } from 'vitest'

import { getContinueHref } from './login'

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

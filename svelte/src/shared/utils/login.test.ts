import { describe, expect, it } from 'vitest'

import { getLoginHref } from './login'

describe('getLoginHref', () => {
  it('opens the MediaWiki login page with the return address', () => {
    for (const returnto of ['대문', ':/forum?page=2&q=a']) {
      const u = new URL(getLoginHref(returnto), 'https://example.org')
      expect(u.pathname).toBe('/w/index.php')
      expect(Object.fromEntries(u.searchParams)).toEqual({ title: '특수:로그인', returnto })
    }
    expect(new URL(getLoginHref(), 'https://example.org').searchParams.has('returnto')).toBe(false)
  })
})

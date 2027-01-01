import { describe, expect, it } from 'vitest'

import { getReturntoHref, getReturntoRoute } from './returnto'

const O = 'https://example.org'

describe('getReturntoHref', () => {
  it('returns to a page of this site', () => {
    expect(getReturntoHref(':/forum?page=2&q=a#x', O)).toBe(O + '/forum?page=2&q=a#x')
    expect(getReturntoHref(':/', O)).toBe(O + '/')
  })

  it('treats other values as wiki titles', () => {
    expect(getReturntoHref('', O)).toBe('/')
    expect(getReturntoHref('A b', O)).toBe('/wiki/A_b')
    expect(getReturntoHref('https://evil.example', O)).toBe('/wiki/https%3A//evil.example')
  })

  it('adds the query to a title but not to a route', () => {
    expect(getReturntoHref('A b', O, 'action=history&limit=5')).toBe('/wiki/A_b?action=history&limit=5')
    expect(getReturntoHref(':/forum?page=2', O, 'a=b')).toBe(O + '/forum?page=2')
    expect(getReturntoHref('', O, 'a=b')).toBe('/')
  })

  it('never leaves this site', () => {
    for (const bad of ['://evil.example', ':/\\evil.example', ':/\t/evil.example', ':/\n\\evil.example', ':/.//evil.example', ':\\\\evil.example']) {
      expect(new URL(getReturntoHref(bad, O), O).origin, bad).toBe(O)
    }
  })
})

describe('getReturntoRoute', () => {
  it('turns a title with a query into a route', () => {
    expect(getReturntoRoute('가/A b', 'oldid=1')).toBe(':/wiki/%EA%B0%80/A_b?oldid=1')
  })

  it('leaves other values alone', () => {
    expect(getReturntoRoute('가', '')).toBe('가')
    expect(getReturntoRoute('', 'oldid=1')).toBe('')
    expect(getReturntoRoute(':/forum', 'a=b')).toBe(':/forum')
  })
})

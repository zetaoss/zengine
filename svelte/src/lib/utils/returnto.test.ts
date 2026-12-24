import { describe, expect, it } from 'vitest'

import { getReturntoHref } from './returnto'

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

  it('never leaves this site', () => {
    for (const bad of ['://evil.example', ':/\\evil.example', ':/\t/evil.example', ':/\n\\evil.example', ':/.//evil.example', ':\\\\evil.example']) {
      expect(new URL(getReturntoHref(bad, O), O).origin, bad).toBe(O)
    }
  })
})

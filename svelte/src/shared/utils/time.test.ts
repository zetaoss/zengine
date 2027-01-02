import { afterEach, describe, expect, it, vi } from 'vitest'

import { formatDate, getAge, parseMwTimestamp } from './time'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('formatDate', () => {
  it.each([
    ['Asia/Seoul', '2026-12-31T14:59:59Z', '2026-12-31'],
    ['Asia/Seoul', '2026-12-31T15:00:00Z', '2027-01-01'],
    ['Asia/Seoul', '2027-01-01T13:48:14Z', '2027-01-01'],
    ['Asia/Seoul', '2027-01-01T06:30:00Z', '2027-01-01'],
    ['UTC', '2026-12-31T15:00:00Z', '2026-12-31'],
    ['America/New_York', '2027-01-01T04:59:59Z', '2026-12-31'],
  ])('in %s shows %s as %s', (tz, value, expected) => {
    vi.stubEnv('TZ', tz)
    expect(formatDate(value)).toBe(expected)
  })

  it.each([null, undefined, '', 'not a date'])('returns an empty string for %s', (value) => {
    expect(formatDate(value)).toBe('')
  })
})

describe('getAge', () => {
  it('shows the local date after a day', () => {
    vi.stubEnv('TZ', 'Asia/Seoul')
    const now = Date.parse('2027-01-03T00:00:00Z')
    expect(getAge('2027-01-02T22:00:00Z', now)).toBe('2시간 전')
    expect(getAge('2026-12-31T15:00:00Z', now)).toBe('2027-01-01')
  })
})

describe('parseMwTimestamp', () => {
  it('reads a MediaWiki timestamp as UTC', () => {
    expect(parseMwTimestamp('20261215163931')?.toISOString()).toBe('2026-12-15T16:39:31.000Z')
  })

  it.each([null, undefined, '', '20261215', '99999999999999', '2026-12-15T16:39:31Z'])('returns null for %s', (value) => {
    expect(parseMwTimestamp(value)).toBeNull()
  })
})

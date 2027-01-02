import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { formatShortDate } from './shortDate'

describe.each([
  { tz: 'Asia/Seoul', offset: '+09:00' },
  { tz: 'UTC', offset: 'Z' },
  { tz: 'America/New_York', offset: '-05:00' },
])('formatShortDate in $tz', ({ tz, offset }) => {
  const local = (value: string) => new Date(value + offset)
  const format = (value: string, now: string) => formatShortDate(local(value).toISOString(), local(now))

  beforeEach(() => {
    vi.stubEnv('TZ', tz)
  })

  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it('runs in the intended time zone', () => {
    expect(local('2027-01-02T00:00:00').getHours()).toBe(0)
  })

  it('shows the time from midnight to midnight today', () => {
    expect(format('2027-01-02T00:00:00', '2027-01-02T17:30:00')).toBe('00:00')
    expect(format('2027-01-02T14:05:00', '2027-01-02T17:30:00')).toBe('14:05')
    expect(format('2027-01-02T23:59:59', '2027-01-02T23:59:59')).toBe('23:59')
  })

  it('shows month and day within this year', () => {
    expect(format('2027-01-01T23:59:59.999', '2027-01-02T00:00:00')).toBe('01.01')
    expect(format('2027-01-02T12:00:00', '2027-02-02T12:00:00')).toBe('01.02')
  })

  it('adds a two-digit year for other years', () => {
    expect(format('2026-12-31T23:59:59.999', '2027-01-01T00:00:00')).toBe('26.12.31')
    expect(format('2026-01-02T12:00:00', '2027-01-02T12:00:00')).toBe('26.01.02')
    expect(format('2000-02-03T12:00:00', '2027-01-02T12:00:00')).toBe('00.02.03')
  })

  it('uses the calendar date for times after now', () => {
    expect(format('2027-01-03T00:00:02', '2027-01-02T23:59:58')).toBe('01.03')
    expect(format('2028-01-01T00:00:02', '2027-12-31T23:59:58')).toBe('28.01.01')
  })
})

describe('formatShortDate with UTC values from the API', () => {
  beforeEach(() => {
    vi.stubEnv('TZ', 'Asia/Seoul')
  })

  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it.each([
    ['2026-12-31T15:00:00Z', '2026-12-31T15:30:00Z', '00:00'],
    ['2026-12-31T14:59:00Z', '2026-12-31T15:30:00Z', '26.12.31'],
    ['2027-01-01T14:59:59Z', '2027-01-01T15:30:00Z', '01.01'],
    ['2027-01-01T15:00:00Z', '2027-01-01T15:30:00Z', '00:00'],
    ['2026-12-31T15:00:00Z', '2027-01-01T15:30:00Z', '01.01'],
  ])('shows %s at %s as %s in Korea', (value, now, expected) => {
    expect(formatShortDate(value, new Date(now))).toBe(expected)
  })
})

describe('formatShortDate without a valid value', () => {
  it.each([null, undefined, '', 'not a date'])('returns an empty string for %s', (value) => {
    expect(formatShortDate(value)).toBe('')
  })
})

import { describe, expect, it } from 'vitest'

import { formatShortDate } from './shortDate'

const now = new Date(2027, 0, 2, 17, 30)
const format = (...args: [number, number, number, number, number]) => formatShortDate(new Date(...args).toISOString(), now)

describe('formatShortDate', () => {
  it('shows the time for today', () => {
    expect(format(2027, 0, 2, 0, 0)).toBe('00:00')
    expect(format(2027, 0, 2, 14, 5)).toBe('14:05')
  })

  it('shows month and day within this year', () => {
    expect(format(2027, 0, 1, 23, 59)).toBe('01.01')
  })

  it('adds a two-digit year for other years', () => {
    expect(format(2026, 11, 31, 23, 59)).toBe('26.12.31')
    expect(format(2026, 0, 2, 14, 5)).toBe('26.01.02')
    expect(format(2009, 4, 3, 1, 2)).toBe('09.05.03')
  })

  it('returns an empty string for missing or invalid values', () => {
    expect(formatShortDate(undefined, now)).toBe('')
    expect(formatShortDate('', now)).toBe('')
    expect(formatShortDate('not a date', now)).toBe('')
  })
})

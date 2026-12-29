import { describe, expect, it } from 'vitest'

import { alignViews, daysInMonth, differences, eitherIncomplete, headline, isProvisional } from './period'

describe('metric calendar slots', () => {
  it('includes the prior hour at 14:05 and excludes the live hour at 14:15', () => {
    expect(headline([12, 13], undefined, false, [false, false]).value).toBe(13)
    expect(headline([13, 14], undefined, false, [false, true]).value).toBe(13)
  })
  it('keeps measured zero and skips open and incomplete slots', () => {
    expect(headline([0, 5, 7], undefined, false, [false, false, true], [0, 2, 0]).value).toBe(0)
    expect(headline([null, 4], undefined, false, [false, true]).value).toBe(4)
    expect(headline([3, 4], undefined, true, [false, true]).value).toBe(4)
  })
  it('aligns calendars by label and waits for both providers to close', () => {
    expect(alignViews(['2026-11', '2026-12'], ['2026-10', '2026-11'], [5, 9], [false, true], [false, true])).toEqual({
      views: [9, null],
      partial: [true, true],
    })
    expect(alignViews(['2026-11'], ['2026-11'], [12], [false], [false], [2]).views).toEqual([null])
  })
  it('never bridges missing observations when computing changes', () => {
    expect(differences([5, null, 2, 0], 0)).toEqual([5, null, null, -2])
  })
  it('uses calendar day counts', () => {
    expect(['2026-02', '2024-02', '2026-04', '2026-12'].map(daysInMonth)).toEqual([28, 29, 30, 31])
  })
  it('marks a slot when either of two series misses days', () => {
    expect(eitherIncomplete([0, 28, 0], [0, 28, 29])).toEqual([0, 28, 29])
    expect(eitherIncomplete(undefined, [0, 2])).toEqual([0, 2])
    expect(eitherIncomplete()).toEqual([])
  })
  it('treats open slots and missing days alike', () => {
    expect([0, 1, 2, 3].map((i) => isProvisional(i, [false, false, true, true], [0, 2, 0, 28]))).toEqual([false, true, true, true])
    expect(isProvisional(0)).toBe(false)
    expect(isProvisional(null, [true])).toBe(false)
  })
})

import { describe, expect, it } from 'vitest'

import { alignViews, coverageLabel, daysInMonth, differences, headline, slotStatus } from './period'

describe('metric calendar slots', () => {
  it('includes the prior hour at 14:05 and excludes the live hour at 14:15', () => {
    expect(headline([12, 13], undefined, false, [false, false]).value).toBe(13)
    expect(headline([13, 14], undefined, false, [false, true]).value).toBe(13)
  })
  it('keeps measured zero and distinguishes a subtotal from an open slot', () => {
    expect(headline([0, 5, 7], undefined, false, [false, false, true], [0, 2, 0]).value).toBe(0)
    expect(headline([null, 4], undefined, false, [false, false], [0, 2]).provisional).toBe(true)
    expect(headline([null, 4], undefined, false, [false, true]).provisional).toBe(true)
    expect(headline([null, 4], undefined, true, [false, true]).provisional).toBe(false)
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
    expect(coverageLabel('2026-11', 2)).toBe('2/30일 관측')
  })
  it('names an open slot and missing observations separately', () => {
    expect(slotStatus('2026-11', false, 0)).toBe('')
    expect(slotStatus('2026-11', false, 2)).toBe('2/30일 관측')
    expect(slotStatus('2026-12', true, 0)).toBe('진행 중')
    expect(slotStatus('2026-12', true, 28)).toBe('진행 중 · 28일 관측')
    expect(slotStatus('2026-12-30', true)).toBe('진행 중')
  })
})

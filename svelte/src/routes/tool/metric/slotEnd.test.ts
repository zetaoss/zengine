import { describe, expect, it } from 'vitest'

import { dateSlotEnded } from './slotEnd'

const at = (iso: string) => Date.parse(iso)

describe('dateSlotEnded', () => {
  it('keeps a day open until it has ended in every time zone', () => {
    expect(dateSlotEnded('2026-12-26', at('2026-12-26T23:59:59Z'))).toBe(false)
    expect(dateSlotEnded('2026-12-26', at('2026-12-27T11:59:59Z'))).toBe(false)
    expect(dateSlotEnded('2026-12-26', at('2026-12-27T12:00:00Z'))).toBe(true)
  })

  it('treats the last stored day as ended when collection is late', () => {
    expect(dateSlotEnded('2026-12-23', at('2026-12-26T17:00:00Z'))).toBe(true)
  })

  it('handles months, including the turn of the year', () => {
    expect(dateSlotEnded('2026-12', at('2026-12-31T23:59:59Z'))).toBe(false)
    expect(dateSlotEnded('2026-12', at('2027-01-01T11:59:59Z'))).toBe(false)
    expect(dateSlotEnded('2026-12', at('2027-01-01T12:00:00Z'))).toBe(true)
    expect(dateSlotEnded('2026-12-31', at('2027-01-01T12:00:00Z'))).toBe(true)
  })

  it('is false without a slot', () => {
    expect(dateSlotEnded(undefined, at('2026-12-26T00:00:00Z'))).toBe(false)
  })
})

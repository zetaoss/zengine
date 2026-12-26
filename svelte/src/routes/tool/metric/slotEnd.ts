const TIME_ZONE_MARGIN = 12 * 60 * 60 * 1000

export function dateSlotEnded(slot: string | undefined, now: number): boolean {
  if (!slot) return false
  const [year, month, day] = slot.split('-').map(Number)
  const end = day ? Date.UTC(year, month - 1, day + 1) : Date.UTC(year, month, 1)
  return now >= end + TIME_ZONE_MARGIN
}

const pad = (n: number) => String(n).padStart(2, '0')

export function formatShortDate(value: string | null | undefined, now = new Date()): string {
  if (!value) return ''
  const d = new Date(value)
  if (isNaN(d.getTime())) return ''

  const monthDay = `${pad(d.getMonth() + 1)}.${pad(d.getDate())}`
  if (d.getFullYear() !== now.getFullYear()) return `${pad(d.getFullYear() % 100)}.${monthDay}`
  if (d.getMonth() !== now.getMonth() || d.getDate() !== now.getDate()) return monthDay
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

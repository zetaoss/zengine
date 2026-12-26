export function formatDateLabel(value: string | undefined) {
  if (!value) return '-'
  const dayPart = value.trim().slice(0, 10)
  const compact = dayPart.replace(/[^0-9]/g, '')
  if (compact.length >= 8) {
    const m = Number(compact.slice(4, 6))
    const d = Number(compact.slice(6, 8))
    if (!Number.isFinite(m) || !Number.isFinite(d)) return '-'
    return `${m}.${d}`
  }
  if (compact.length === 6) return `${compact.slice(2, 4)}.${compact.slice(4)}`
  return '-'
}

export function formatHourLabel(value: string | undefined) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '-'
  return d.toLocaleTimeString(undefined, {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

export function headline(
  values: Array<number | null>,
  secondary?: Array<number | null>,
  live = false,
  partial?: boolean[],
  observed?: number[],
) {
  const known = (v: number | null) => v != null
  let finished = -1
  if (live) {
    finished = values.findLastIndex(known)
  } else if (partial && partial.length === values.length) {
    for (let i = values.length - 1; i >= 0; i -= 1) {
      if (!partial[i] && !observed?.[i] && values[i] != null) {
        finished = i
        break
      }
    }
  } else {
    finished = values.slice(0, -1).findLastIndex(known)
  }
  const restIndex = finished >= 0 ? finished : values.findLastIndex(known)
  return {
    partial,
    observed,
    live,
    value: values[restIndex] ?? null,
    restIndex,
    slotValues: values,
    ...(secondary ? { secondaryValue: secondary[restIndex] ?? null, slotSecondary: secondary } : {}),
  }
}

export function differences(base: Array<number | null>, prevFirst: number | null) {
  return base.map((value, index) => {
    if (value == null) return null
    const prev = index === 0 ? prevFirst : base[index - 1]
    if (prev == null) return null
    const diff = value - prev
    return Number.isFinite(diff) ? diff : null
  })
}

export function daysInMonth(label: string) {
  if (!/^\d{4}-\d{2}$/.test(label)) return 0
  const [year, month] = label.split('-').map(Number)
  return month >= 1 && month <= 12 ? new Date(Date.UTC(year, month, 0)).getUTCDate() : 0
}

export function isProvisional(index: number | null, partial?: boolean[], observed?: number[]) {
  return index != null && Boolean(partial?.[index] || observed?.[index])
}

export function eitherIncomplete(a: number[] = [], b: number[] = []) {
  return Array.from({ length: Math.max(a.length, b.length) }, (_, i) => a[i] || b[i] || 0)
}

export function alignViews(
  ga: string[],
  cf: string[],
  values: Array<number | null>,
  gaPartial?: boolean[],
  cfPartial?: boolean[],
  observed?: number[],
) {
  const indices = new Map(cf.map((key, i) => [key, i]))
  const lookup = ga.map((key) => indices.get(key))
  return {
    views: lookup.map((i) => (i == null || observed?.[i] ? null : (values[i] ?? null))),
    partial: lookup.map((i, j) => Boolean(gaPartial?.[j] || (i != null && cfPartial?.[i]))),
  }
}

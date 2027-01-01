import { getWikiViewHref } from '#shared/utils/wikiLink.ts'

function getTitleHref(title: string, query: string): string {
  const q = new URLSearchParams(query).toString()
  return getWikiViewHref(title) + (q ? `?${q}` : '')
}

export function getReturntoHref(returnto: string, origin: string, returntoquery = ''): string {
  if (!returnto) return '/'
  if (!returnto.startsWith(':/')) return getTitleHref(returnto, returntoquery)
  try {
    const url = new URL(returnto.slice(1), origin)
    return url.origin === origin ? url.href : '/'
  } catch {
    return '/'
  }
}

export function getReturntoRoute(returnto: string, returntoquery: string): string {
  if (!returnto || !returntoquery || returnto.startsWith(':/')) return returnto
  return `:${getTitleHref(returnto, returntoquery)}`
}

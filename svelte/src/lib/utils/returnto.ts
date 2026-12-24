import { getWikiViewHref } from '#shared/utils/wikiLink.ts'

export function getReturntoHref(returnto: string, origin: string): string {
  if (!returnto) return '/'
  if (!returnto.startsWith(':/')) return getWikiViewHref(returnto)
  try {
    const url = new URL(returnto.slice(1), origin)
    return url.origin === origin ? url.href : '/'
  } catch {
    return '/'
  }
}

export function getLoginHref(returnto = ''): string {
  const q = new URLSearchParams({ title: '특수:로그인' })
  if (returnto) q.set('returnto', returnto)
  return `/w/index.php?${q}`
}

import { redirect } from '@sveltejs/kit'

import type { PageLoad } from './$types'

export const load: PageLoad = ({ params }) => {
  if (params.range === '48h' || params.range === '240d') return
  throw redirect(302, params.range.endsWith('d') ? '/tool/metric/240d' : '/tool/metric/48h')
}

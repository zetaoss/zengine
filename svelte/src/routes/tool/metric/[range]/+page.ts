import { error } from '@sveltejs/kit'

import type { PageLoad } from './$types'

export const load: PageLoad = ({ params }) => {
  if (!['hourly', 'daily', 'monthly'].includes(params.range)) error(404, 'Not Found')
}

import type { Handle } from '@sveltejs/kit/hooks'

// A prerendered page has its own title; drop the default one that app.html gives every page.
export const handle: Handle = ({ event, resolve }) =>
  resolve(event, {
    transformPageChunk: ({ html }) =>
      (html.match(/<title>/g)?.length ?? 0) > 1 ? html.replace(/<title>[^<]*<\/title>\s*/, '') : html,
  })

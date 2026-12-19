import adapter from '@sveltejs/adapter-static'
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte'

import { finalizeTrackScript } from './track-script.js'

const outDir = 'dist'
const staticAdapter = adapter({
  pages: outDir,
  assets: outDir,
  fallback: 'index.html',
  strict: false,
})

/** @type {import('@sveltejs/kit/vite').Config} */
const config = {
  preprocess: vitePreprocess(),
  onwarn: (warning, defaultHandler) => {
    if (warning.code === 'css_unused_selector') {
      throw new Error(`[svelte:${warning.code}] ${warning.message}`)
    }
    if (warning.code === 'options_missing_custom_element') return
    defaultHandler(warning)
  },
  // Only the pages that set prerender are rendered; links are not followed, as most lead to MediaWiki.
  prerender: { crawl: false },
  adapter: {
    ...staticAdapter,
    async adapt(builder) {
      await staticAdapter.adapt(builder)
      await finalizeTrackScript(outDir)
    },
  },
}

export default config

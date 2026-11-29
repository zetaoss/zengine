import { createHash } from 'node:crypto'
import { readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'

import { minify } from 'vite'

// Minifies the copied static/track.js in the adapter output and adds a content hash to its
// <script> tag in index.html, so a changed track.js is not served from a stale cache.
/** @param {string} outDir */
export async function finalizeTrackScript(outDir) {
  const trackPath = path.join(outDir, 'track.js')
  const indexPath = path.join(outDir, 'index.html')

  const source = await readFile(trackPath, 'utf8')
  const minified = await minify(trackPath, source, { module: false })
  if (minified.errors.length > 0) {
    throw new Error(`minify ${trackPath}: ${minified.errors.map((e) => e.message).join('; ')}`)
  }
  await writeFile(trackPath, minified.code)

  const tag = '<script src="/track.js" defer></script>'
  const indexHtml = await readFile(indexPath, 'utf8')
  if (!indexHtml.includes(tag)) throw new Error(`${indexPath} has no ${tag}`)
  const version = createHash('sha256').update(minified.code).digest('hex').slice(0, 8)
  await writeFile(indexPath, indexHtml.replace(tag, `<script src="/track.js?v=${version}" defer></script>`))
}

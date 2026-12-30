import { readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { pathToFileURL } from 'node:url'

const placeholder = '<!-- route-preload -->'

const routeApis = {
  '/': ['/api/posts/recent', '/api/onelines/recent', '/api/comments/recent'],
  '/forum': ['/api/posts?page=1'],
}

/**
 * @typedef {{ imports: string[], stylesheets: string[] }} RouteNode
 * @typedef {{ id: string, pattern: RegExp, page: { layouts: (number | undefined)[], errors: (number | undefined)[], leaf: number } | null }} Route
 */

/**
 * @param {Route[]} routes
 * @param {RouteNode[]} nodes
 * @param {string} indexHtml
 */
export function buildRoutePreload(routes, nodes, indexHtml) {
  /** @type {string[]} */
  const files = []
  const indexOf = (/** @type {string} */ file) => {
    const found = files.indexOf(file)
    return found === -1 ? files.push(file) - 1 : found
  }
  const table = routes.flatMap(({ id, pattern, page }) => {
    if (!page) return []
    const extra = [...page.layouts, ...page.errors, page.leaf]
      .filter((i) => i !== undefined)
      .flatMap((i) => [...nodes[i].imports, ...nodes[i].stylesheets])
      .filter((file) => !indexHtml.includes(`"/${file}"`))
    return [
      [
        pattern.source,
        extra.map((file) => indexOf(file.replace('_app/immutable/', ''))),
        /** @type {Record<string, string[]>} */ (routeApis)[id] ?? [],
      ],
    ]
  })
  return `<script>
      ;((files, routes) => {
        const add = (rel, href, as) => {
          const link = document.createElement('link')
          link.rel = rel
          link.href = href
          if (as) link.as = as
          if (as) link.crossOrigin = as === 'fetch' ? 'use-credentials' : 'anonymous'
          document.head.append(link)
        }
        add('preload', '/api/me', 'fetch')
        const route = routes.find((r) => new RegExp(r[0]).test(location.pathname))
        if (!route) return
        for (const i of route[1]) {
          const href = '/_app/immutable/' + files[i]
          if (href.endsWith('.css')) add('preload', href, 'style')
          else add('modulepreload', href)
        }
        if (!location.search) for (const api of route[2]) add('preload', api, 'fetch')
      })(${JSON.stringify(files)}, ${JSON.stringify(table)})
    </script>`
}

/**
 * @param {import('@sveltejs/kit').Builder} builder
 * @param {string} outDir
 */
export async function injectRoutePreload(builder, outDir) {
  const manifestPath = path.resolve(builder.getServerDirectory(), 'manifest-full.js')
  const { manifest } = await import(pathToFileURL(manifestPath).href)
  const nodes = await Promise.all(manifest.nodes.map((/** @type {() => Promise<RouteNode>} */ load) => load()))
  const indexPath = path.join(outDir, 'index.html')
  const indexHtml = await readFile(indexPath, 'utf8')
  if (!indexHtml.includes(placeholder)) throw new Error(`${indexPath} has no ${placeholder}`)
  const script = buildRoutePreload(manifest.routes, nodes, indexHtml)
  await writeFile(
    indexPath,
    indexHtml.replace(placeholder, () => script),
  )
}

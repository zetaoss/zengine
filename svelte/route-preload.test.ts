import { readFileSync } from 'node:fs'

import { beforeEach, describe, expect, it } from 'vitest'

import { buildRoutePreload } from './route-preload.js'

const node = (name: string, stylesheets: string[] = []) => ({ imports: [`_app/immutable/nodes/${name}.js`], stylesheets })
const nodes = [node('0'), node('1'), node('home'), node('forum', ['_app/immutable/assets/forum.css']), node('post')]
const page = (leaf: number) => ({ layouts: [0, undefined], errors: [1, undefined], leaf })
const routes = [
  { id: '/', pattern: /^\/$/, page: page(2) },
  { id: '/forum', pattern: /^\/forum\/?$/, page: page(3) },
  { id: '/forum/[id]', pattern: /^\/forum\/([^/]+?)\/?$/, page: page(4) },
  { id: '/endpoint', pattern: /^\/endpoint\/?$/, page: null },
]
const indexHtml = '<link href="/_app/immutable/nodes/0.js" rel="modulepreload">'

function preloaded(url: string) {
  history.replaceState(null, '', url)
  const script = buildRoutePreload(routes, nodes, indexHtml)
  new Function(script.replace(/<\/?script>/g, ''))()
  return [...document.head.querySelectorAll('link')].map((link) => `${link.getAttribute('rel')} ${link.getAttribute('href')}`)
}

describe('buildRoutePreload', () => {
  beforeEach(() => {
    document.head.innerHTML = ''
  })

  it('preloads the files and first API calls of the current route', () => {
    expect(preloaded('/forum')).toEqual([
      'preload /api/me',
      'modulepreload /_app/immutable/nodes/1.js',
      'modulepreload /_app/immutable/nodes/forum.js',
      'preload /_app/immutable/assets/forum.css',
      'preload /api/posts?page=1',
    ])
  })

  it('matches routes with parameters', () => {
    expect(preloaded('/forum/12')).toContain('modulepreload /_app/immutable/nodes/post.js')
  })

  it('skips the first API calls when the URL has a query', () => {
    expect(preloaded('/forum?page=2')).not.toContain('preload /api/posts?page=1')
  })

  it('preloads only the user on an unknown path', () => {
    expect(preloaded('/no-such-page')).toEqual(['preload /api/me'])
  })
})

describe('app shell', () => {
  it('has the same section links as TheNavbar', () => {
    const shell = readFileSync('src/app.html', 'utf8')
    const navbar = readFileSync('src/lib/components/navbar/TheNavbar.svelte', 'utf8')
    const links = [...navbar.matchAll(/href=\{resolve\('([^']+)'\)\}> (\S+) <\/a>/g)].map((m) => `${m[1]} ${m[2]}`)
    const shellLinks = [...shell.matchAll(/href="([^"]+)" data-shell="\w+"> (\S+) <\/a>/g)].map((m) => `${m[1]} ${m[2]}`)
    expect(links).toHaveLength(3)
    expect(shellLinks).toEqual(links)
  })
})

import { marked } from 'marked'

/**
 * Turns src/content/*.md into a module with its HTML and title (the first heading) at build time,
 * so the Markdown parser is not sent to browsers.
 * @returns {import('vite').Plugin}
 */
export function markdown() {
  return {
    name: 'markdown',
    transform(source, id) {
      if (!id.endsWith('.md')) return
      const title = source.match(/^# (.+)$/m)?.[1]
      if (!title) this.error('a content page needs a "# title" line')
      const html = marked.parse(source, { async: false })
      return { code: `export const title = ${JSON.stringify(title)}\nexport const html = ${JSON.stringify(html)}\n`, map: null }
    },
  }
}

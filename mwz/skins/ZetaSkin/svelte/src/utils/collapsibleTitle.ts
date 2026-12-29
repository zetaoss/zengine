const TITLE = 'table.mw-collapsible.toctitle > tbody > tr:first-child > th'

export default function setupCollapsibleTitle(): void {
  document.addEventListener('click', (event) => {
    if (!(event.target instanceof Element) || event.target.closest('a, button')) return
    if (window.getSelection()?.toString()) return
    event.target.closest(TITLE)?.parentElement?.querySelector<HTMLElement>('.mw-collapsible-toggle')?.click()
  })
}

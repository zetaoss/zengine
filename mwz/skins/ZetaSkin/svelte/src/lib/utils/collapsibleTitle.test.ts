import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'

import setupCollapsibleTitle from './collapsibleTitle'

describe('setupCollapsibleTitle', () => {
  const toggled = vi.fn()
  const click = (selector: string) => document.querySelector<HTMLElement>(selector)!.click()

  beforeAll(() => setupCollapsibleTitle())
  beforeEach(() => {
    toggled.mockClear()
    window.getSelection()?.removeAllRanges()
    document.body.innerHTML = `
      <table class="toctitle mw-collapsible"><tbody>
        <tr><th id="title"><button class="mw-collapsible-toggle"><span id="label">펼치기</span></button><b id="text">제목</b> <a id="link">링크</a></th></tr>
        <tr><td id="body"><table class="wikitable"><tbody><tr><th id="inner">안쪽</th></tr></tbody></table></td></tr>
      </tbody></table>
      <table class="toctitle mw-collapsible"><tbody><tr><th id="first">제목</th><th><button class="mw-collapsible-toggle"></button></th></tr></tbody></table>
      <table class="wikitable mw-collapsible"><tbody><tr><th id="other"><button class="mw-collapsible-toggle"></button>표</th></tr></tbody></table>`
    document.querySelectorAll('button').forEach((button) => button.addEventListener('click', toggled))
  })

  it('toggles once from the title row and from the button', () => {
    for (const selector of ['#title', '#text', '#label', '#first']) {
      toggled.mockClear()
      click(selector)
      expect(toggled, selector).toHaveBeenCalledTimes(1)
    }
  })

  it('ignores links, the body and other collapsible tables', () => {
    for (const selector of ['#link', '#body', '#inner', '#other']) click(selector)
    expect(toggled).not.toHaveBeenCalled()
  })

  it('leaves selected title text alone', () => {
    window.getSelection()!.selectAllChildren(document.querySelector('#text')!)
    click('#text')
    expect(toggled).not.toHaveBeenCalled()
  })
})

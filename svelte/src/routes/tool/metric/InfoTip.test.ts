import { flushSync, mount, unmount } from 'svelte'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import InfoTip from './InfoTip.svelte'

describe('InfoTip', () => {
  let tips: Array<ReturnType<typeof mount>> = []
  const tooltips = () => [...document.querySelectorAll('[role=tooltip]')].map((el) => el.textContent?.trim())
  const button = (index: number) => document.querySelectorAll('button')[index]
  const pointer = (target: Element, type: string) => {
    target.dispatchEvent(Object.assign(new MouseEvent(type), { pointerType: 'mouse' }))
    flushSync()
  }
  const act = (run: () => void) => {
    run()
    flushSync()
  }

  beforeEach(() => {
    tips = ['First', 'Second'].map((label) => mount(InfoTip, { target: document.body, props: { label, text: `${label} info` } }))
    flushSync()
  })
  afterEach(async () => {
    await Promise.all(tips.map((tip) => unmount(tip)))
  })

  it('closes a pinned tip when focus moves to the next title', () => {
    act(() => button(0).focus())
    act(() => button(0).click())
    expect(tooltips()).toEqual(['First info'])
    act(() => button(1).focus())
    act(() => button(1).click())
    expect(tooltips()).toEqual(['Second info'])
  })

  it('stays open while the mouse is on the title or its tip', () => {
    const root = button(0).parentElement!
    pointer(root, 'pointerenter')
    expect(root.contains(document.querySelector('[role=tooltip]'))).toBe(true)
    pointer(button(0), 'pointerleave')
    expect(tooltips()).toEqual(['First info'])
    pointer(root, 'pointerleave')
    expect(tooltips()).toEqual([])
  })

  it('replaces a pinned tip when the mouse moves onto another title', () => {
    act(() => button(0).click())
    const second = button(1).parentElement!
    pointer(second, 'pointerenter')
    expect(tooltips()).toEqual(['Second info'])
    pointer(second, 'pointerleave')
    expect(tooltips()).toEqual([])
    act(() => button(0).click())
    expect(tooltips()).toEqual(['First info'])
  })

  it('closes on Escape', () => {
    act(() => button(0).click())
    act(() => document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })))
    expect(tooltips()).toEqual([])
  })
})

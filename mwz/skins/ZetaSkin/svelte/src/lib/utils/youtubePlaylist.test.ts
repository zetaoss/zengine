import { afterEach, describe, expect, it, vi } from 'vitest'

import { mountYouTubeEmbeds } from './youtubePlaylist'

vi.mock('#shared/ui/CButton.svelte', () => ({ buttonVariants: () => '' }))
vi.mock('#shared/ui/toast/toast.ts', () => ({ showToast: vi.fn() }))

interface MockEvents {
  onReady: (event: { target: MockPlayer }) => void
  onStateChange: (event: { target: MockPlayer, data: number }) => void
}

class MockPlayer {
  static instance: MockPlayer | undefined
  getPlaylist = vi.fn(() => ['t3CFKjPTC5U'])
  getPlaylistIndex = vi.fn(() => 0)
  getVideoUrl = vi.fn(() => 'https://www.youtube.com/watch?v=t3CFKjPTC5U')
  playVideoAt = vi.fn()
  loadPlaylist = vi.fn()

  constructor(_: HTMLIFrameElement, public options: { events: MockEvents }) {
    MockPlayer.instance = this
  }
}

afterEach(() => {
  MockPlayer.instance = undefined
  document.body.replaceChildren()
  vi.unstubAllGlobals()
})

describe('YouTube playlist embed', () => {
  it('keeps the iframe attached when an early selection needs a fresh playlist queue', async () => {
    document.body.innerHTML = `
      <div class="mw-parser-output">
        <figure class="embedvideo" data-service="youtubeplaylist">
          <div class="embedvideo-wrapper">
            <iframe class="embedvideo-player" src="https://www.youtube-nocookie.com/embed/videoseries?list=PLReviewTest"></iframe>
          </div>
        </figure>
      </div>
    `
    vi.stubGlobal('ResizeObserver', class { observe() {} })
    vi.stubGlobal('YT', { Player: MockPlayer, PlayerState: { PLAYING: 1, BUFFERING: 3 } })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({
      title: 'Test playlist',
      owner: 'Test channel',
      items: [
        { title: 'First', videoId: 't3CFKjPTC5U', thumbnailUrl: 'https://i.ytimg.com/first.jpg', durationSeconds: 161 },
        { title: 'Second', videoId: 'agxXqNRWiUo', thumbnailUrl: 'https://i.ytimg.com/second.jpg', durationSeconds: 3723 },
      ],
    })))

    mountYouTubeEmbeds()
    const iframe = document.querySelector('iframe')!
    const src = iframe.src
    expect(new URL(src).searchParams.get('enablejsapi')).toBe('1')
    await vi.waitFor(() => expect(MockPlayer.instance).toBeDefined())

    const player = MockPlayer.instance!
    const buttons = document.querySelectorAll<HTMLButtonElement>('.embedvideo-playlist button')
    buttons[1].click()
    expect(player.loadPlaylist).not.toHaveBeenCalled()
    expect(iframe.src).toBe(src)

    player.options.events.onReady({ target: player })
    expect(player.loadPlaylist).toHaveBeenCalledWith(['t3CFKjPTC5U', 'agxXqNRWiUo'], 1)
    expect(iframe.src).toBe(src)
    expect([...document.querySelectorAll('.embedvideo-playlist-duration')].map(el => el.textContent))
      .toEqual(['2:41', '1:02:03'])

    player.getVideoUrl.mockReturnValue('https://www.youtube.com/watch?v=agxXqNRWiUo')
    player.options.events.onStateChange({ target: player, data: 1 })
    expect(buttons[1].parentElement?.hasAttribute('data-playing')).toBe(true)
  })

  it('falls back to getPlaylist when getVideoUrl has no v query param', async () => {
    document.body.innerHTML = `
      <div class="mw-parser-output">
        <figure class="embedvideo" data-service="youtubeplaylist">
          <div class="embedvideo-wrapper">
            <iframe class="embedvideo-player" src="https://www.youtube-nocookie.com/embed/videoseries?list=PLFallbackUrlTest"></iframe>
          </div>
        </figure>
      </div>
    `
    vi.stubGlobal('ResizeObserver', class { observe() {} })
    vi.stubGlobal('YT', { Player: MockPlayer, PlayerState: { PLAYING: 1, BUFFERING: 3 } })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({
      title: 'Fallback test playlist',
      owner: 'Test channel',
      items: [
        { title: 'First', videoId: 't3CFKjPTC5U' },
        { title: 'Second', videoId: 'agxXqNRWiUo' },
      ],
    })))

    mountYouTubeEmbeds()
    await vi.waitFor(() => expect(MockPlayer.instance).toBeDefined())

    const player = MockPlayer.instance!
    player.getPlaylist.mockReturnValue(['t3CFKjPTC5U', 'agxXqNRWiUo'])
    player.getPlaylistIndex.mockReturnValue(1)
    player.getVideoUrl.mockReturnValue('https://www.youtube.com/watch')
    player.options.events.onReady({ target: player })
    player.options.events.onStateChange({ target: player, data: 1 })

    const rows = document.querySelectorAll('.embedvideo-playlist li')
    expect(rows[1].hasAttribute('data-playing')).toBe(true)

    player.getPlaylistIndex.mockReturnValue(0)
    player.getVideoUrl.mockReturnValue('not a url')
    player.options.events.onStateChange({ target: player, data: 1 })
    expect(rows[0].hasAttribute('data-playing')).toBe(true)
  })

  it('clears selection and position when an out-of-list video plays', async () => {
    document.body.innerHTML = `
      <div class="mw-parser-output">
        <figure class="embedvideo" data-service="youtubeplaylist">
          <div class="embedvideo-wrapper">
            <iframe class="embedvideo-player" src="https://www.youtube-nocookie.com/embed/videoseries?list=PLOutOfListTest"></iframe>
          </div>
        </figure>
      </div>
    `
    vi.stubGlobal('ResizeObserver', class { observe() {} })
    vi.stubGlobal('YT', { Player: MockPlayer, PlayerState: { PLAYING: 1, BUFFERING: 3 } })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({
      title: 'Out of list test',
      owner: 'Test channel',
      items: [
        { title: 'First', videoId: 't3CFKjPTC5U' },
        { title: 'Second', videoId: 'agxXqNRWiUo' },
      ],
    })))

    mountYouTubeEmbeds()
    await vi.waitFor(() => expect(MockPlayer.instance).toBeDefined())

    const player = MockPlayer.instance!
    player.options.events.onReady({ target: player })
    player.options.events.onStateChange({ target: player, data: 1 })
    const rows = document.querySelectorAll('.embedvideo-playlist li')
    expect(rows[0].hasAttribute('data-selected')).toBe(true)

    player.getPlaylist.mockReturnValue([])
    player.getPlaylistIndex.mockReturnValue(-1)
    player.getVideoUrl.mockReturnValue('https://www.youtube.com/watch?v=outsideList1')
    player.options.events.onStateChange({ target: player, data: 1 })

    expect(rows[0].hasAttribute('data-selected')).toBe(false)
    expect(rows[0].firstElementChild?.hasAttribute('aria-current')).toBe(false)
    expect(document.querySelector('.embedvideo-playlist-position')?.textContent).toBe('2개')
  })

  it('retries 503 Retry-After responses before rendering the playlist', async () => {
    document.body.innerHTML = `
      <div class="mw-parser-output">
        <figure class="embedvideo" data-service="youtubeplaylist">
          <div class="embedvideo-wrapper">
            <iframe class="embedvideo-player" src="https://www.youtube-nocookie.com/embed/videoseries?list=PLRetryTest"></iframe>
          </div>
        </figure>
      </div>
    `
    vi.stubGlobal('ResizeObserver', class { observe() {} })
    vi.stubGlobal('YT', { Player: MockPlayer, PlayerState: { PLAYING: 1, BUFFERING: 3 } })
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response('', { status: 503, headers: { 'Retry-After': '0.001' } }))
      .mockResolvedValueOnce(Response.json({
        title: 'Retried playlist',
        owner: 'Test channel',
        items: [{ title: 'First', videoId: 't3CFKjPTC5U' }],
      }))
    vi.stubGlobal('fetch', fetchMock)

    mountYouTubeEmbeds()
    await vi.waitFor(() => expect(document.querySelectorAll('.embedvideo-playlist li')).toHaveLength(1))
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('retries 429 Retry-After responses before rendering the playlist', async () => {
    document.body.innerHTML = `
      <div class="mw-parser-output">
        <figure class="embedvideo" data-service="youtubeplaylist">
          <div class="embedvideo-wrapper">
            <iframe class="embedvideo-player" src="https://www.youtube-nocookie.com/embed/videoseries?list=PLRetry429Test"></iframe>
          </div>
        </figure>
      </div>
    `
    vi.stubGlobal('ResizeObserver', class { observe() {} })
    vi.stubGlobal('YT', { Player: MockPlayer, PlayerState: { PLAYING: 1, BUFFERING: 3 } })
    const fetchMock = vi.fn()
      .mockResolvedValueOnce(new Response('', { status: 429, headers: { 'Retry-After': '0.001' } }))
      .mockResolvedValueOnce(Response.json({
        title: 'Retried 429 playlist',
        owner: 'Test channel',
        items: [{ title: 'First', videoId: 't3CFKjPTC5U' }],
      }))
    vi.stubGlobal('fetch', fetchMock)

    mountYouTubeEmbeds()
    await vi.waitFor(() => expect(document.querySelectorAll('.embedvideo-playlist li')).toHaveLength(1))
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('does not retry 429 responses without Retry-After', async () => {
    document.body.innerHTML = `
      <div class="mw-parser-output">
        <figure class="embedvideo" data-service="youtubeplaylist">
          <div class="embedvideo-wrapper">
            <iframe class="embedvideo-player" src="https://www.youtube-nocookie.com/embed/videoseries?list=PLNoRetry429Test"></iframe>
          </div>
        </figure>
      </div>
    `
    vi.stubGlobal('ResizeObserver', class { observe() {} })
    vi.stubGlobal('YT', { Player: MockPlayer, PlayerState: { PLAYING: 1, BUFFERING: 3 } })
    const fetchMock = vi.fn().mockResolvedValue(new Response('', { status: 429 }))
    vi.stubGlobal('fetch', fetchMock)

    mountYouTubeEmbeds()
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1))
    await new Promise(resolve => setTimeout(resolve, 20))
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(document.querySelector('.embedvideo-playlist')).toBeNull()
  })
})

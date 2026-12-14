import { mdiCheck, mdiContentCopy } from '@mdi/js'

import { buttonVariants } from '#shared/ui/CButton.svelte'
import { showToast } from '#shared/ui/toast/toast.ts'

interface PlaylistItem {
  title: string
  videoId: string
  channelTitle?: string | null
  thumbnailUrl?: string | null
  durationSeconds?: number | null
}

interface PlaylistResponse {
  title: string | null
  owner: string | null
  items: PlaylistItem[]
}

interface YouTubePlayer {
  destroy: () => void
  getPlaylist: () => string[] | undefined
  getPlaylistIndex: () => number
  getVideoUrl: () => string
  loadPlaylist: (videoIds: string[], index: number) => void
  playVideoAt: (index: number) => void
}

interface YouTubeAPI {
  PlayerState: { PLAYING: number, BUFFERING: number }
  Player: new (iframe: HTMLIFrameElement, options: {
    events: {
      onReady: (event: { target: YouTubePlayer }) => void
      onStateChange: (event: { target: YouTubePlayer, data: number }) => void
    }
  }) => YouTubePlayer
}

const youtubeWindow = window as Window & {
  YT?: YouTubeAPI
  onYouTubeIframeAPIReady?: () => void
}
let youtubeAPI: Promise<YouTubeAPI> | undefined

function loadYouTubeAPI() {
  const { YT } = youtubeWindow
  if (YT?.Player) return Promise.resolve(YT)

  youtubeAPI ??= new Promise<YouTubeAPI>((resolve, reject) => {
    const previousReady = youtubeWindow.onYouTubeIframeAPIReady
    youtubeWindow.onYouTubeIframeAPIReady = () => {
      youtubeWindow.onYouTubeIframeAPIReady = previousReady
      if (youtubeWindow.YT?.Player) resolve(youtubeWindow.YT)
      else reject(new Error('YouTube IFrame API did not initialize'))
      previousReady?.()
    }
    const script = document.createElement('script')
    script.src = 'https://www.youtube.com/iframe_api'
    script.addEventListener('error', () => {
      youtubeWindow.onYouTubeIframeAPIReady = previousReady
      script.remove()
      reject(new Error('Could not load the YouTube IFrame API'))
    }, { once: true })
    document.head.append(script)
  }).catch((error: unknown) => {
    youtubeAPI = undefined
    throw error
  })
  return youtubeAPI
}

const playlists = new Map<string, Promise<PlaylistResponse>>()

async function fetchPlaylist(id: string): Promise<PlaylistResponse> {
  const url = `/w/rest.php/youtube/playlist/${encodeURIComponent(id)}`
  for (let attempt = 0; attempt < 3; attempt++) {
    const response = await fetch(url)
    if (response.ok) return await response.json() as PlaylistResponse
    const retryAfterHeader = response.headers.get('Retry-After')
    const retryable = (response.status === 429 || response.status === 503) && retryAfterHeader !== null
    if (!retryable || attempt === 2) throw new Error('YouTube playlist lookup failed')
    const retryAfter = Number.parseFloat(retryAfterHeader)
    const delaySeconds = Number.isFinite(retryAfter) && retryAfter > 0 ? Math.min(retryAfter, 60) : 2
    await new Promise(resolve => window.setTimeout(resolve, delaySeconds * 1000))
  }
  throw new Error('YouTube playlist lookup failed')
}

function getPlaylist(id: string) {
  const existing = playlists.get(id)
  if (existing) return existing

  const request = fetchPlaylist(id)
    .catch((error: unknown) => {
      playlists.delete(id)
      throw error
    })
  playlists.set(id, request)
  return request
}

function parseVideoId(videoUrl: string): string | null {
  try {
    return new URL(videoUrl).searchParams.get('v')
  } catch {
    return null
  }
}

function formatDuration(totalSeconds: number) {
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor(totalSeconds / 60) % 60
  const seconds = String(totalSeconds % 60).padStart(2, '0')
  return hours > 0 ? `${hours}:${String(minutes).padStart(2, '0')}:${seconds}` : `${minutes}:${seconds}`
}

function createIcon(iconPath: string) {
  const svgNamespace = 'http://www.w3.org/2000/svg'
  const icon = document.createElementNS(svgNamespace, 'svg')
  icon.setAttribute('viewBox', '0 0 24 24')
  icon.setAttribute('aria-hidden', 'true')
  const path = document.createElementNS(svgNamespace, 'path')
  path.setAttribute('d', iconPath)
  path.setAttribute('fill', 'currentColor')
  icon.append(path)
  return icon
}

async function addPlaylist(figure: HTMLElement) {
  const iframe = figure.querySelector<HTMLIFrameElement>('.embedvideo-player[src]')
  const player = iframe?.closest('.embedvideo-wrapper')
  if (!iframe || !player) return

  const source = new URL(iframe.src)
  const id = source.searchParams.get('list')
  if (!id || source.hostname !== 'www.youtube-nocookie.com') return

  source.protocol = 'https:'
  source.searchParams.set('enablejsapi', '1')
  source.searchParams.set('origin', window.location.origin)
  if (iframe.src !== source.href) iframe.src = source.href

  const { title, owner, items } = await getPlaylist(id)
  if (!items.length) return

  const panel = document.createElement('div')
  panel.className = 'embedvideo-playlist-panel'

  const header = document.createElement('div')
  header.className = 'embedvideo-playlist-header'
  const heading = document.createElement('strong')
  const playlistLink = document.createElement('a')
  playlistLink.href = `https://www.youtube.com/playlist?list=${encodeURIComponent(id)}`
  playlistLink.target = '_blank'
  playlistLink.rel = 'noopener noreferrer'
  playlistLink.className = 'external'
  playlistLink.textContent = title || 'YouTube 재생목록'
  playlistLink.title = 'YouTube에서 재생목록 열기 (새 창)'
  heading.append(playlistLink)

  const copyLink = document.createElement('button')
  copyLink.type = 'button'
  copyLink.className = `${buttonVariants({ variant: 'ghost', size: 'icon-xs' })} embedvideo-playlist-copy`
  function showCopyState(copied: boolean) {
    const label = copied ? '재생목록 주소 복사됨' : '재생목록 주소 복사'
    copyLink.setAttribute('aria-label', label)
    copyLink.title = label
    const icon = createIcon(copied ? mdiCheck : mdiContentCopy)
    if (copied) icon.classList.add('text-green-700', 'dark:text-green-400')
    copyLink.replaceChildren(icon)
  }

  let copyTimer: number | undefined
  showCopyState(false)
  copyLink.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(playlistLink.href)
      showCopyState(true)
      window.clearTimeout(copyTimer)
      copyTimer = window.setTimeout(() => showCopyState(false), 1500)
    } catch {
      showToast('재생목록 주소를 복사할 수 없습니다.')
    }
  })
  header.append(heading, copyLink)

  const details = document.createElement('div')
  details.className = 'embedvideo-playlist-details'
  if (owner) details.append(`${owner} - `)
  const position = document.createElement('span')
  position.className = 'embedvideo-playlist-position'
  position.setAttribute('aria-hidden', 'true')
  const positionStatus = document.createElement('span')
  positionStatus.className = 'sr-only'
  positionStatus.setAttribute('role', 'status')
  function updatePosition(index: number) {
    const text = `${index + 1}/${items.length}`
    if (position.textContent === text) return
    position.textContent = text
    positionStatus.textContent = `전체 ${items.length}개 동영상 중 ${index + 1}번째`
  }
  updatePosition(0)
  details.append(position, positionStatus)
  header.append(details)

  const list = document.createElement('ol')
  list.className = 'embedvideo-playlist'
  list.setAttribute('aria-label', heading.textContent)

  let activeRow: Element | undefined
  let selectedRow: Element | undefined
  let youtubePlayer: YouTubePlayer | undefined
  let connection: YouTubePlayer | undefined
  let frame = iframe
  let connecting = false
  let pendingTimer: number | undefined
  let pendingTrack: { index: number, videoId: string } | undefined

  function playTrack(index: number, videoId: string) {
    if (youtubePlayer) {
      const order = youtubePlayer.getPlaylist()
      const playingIndex = order?.[index] === videoId ? index : (order?.indexOf(videoId) ?? -1)
      if (playingIndex >= 0) youtubePlayer.playVideoAt(playingIndex)
      else youtubePlayer.loadPlaylist(items.map(item => item.videoId), index)
      return
    }
    if (connecting) {
      pendingTrack = { index, videoId }
      window.clearTimeout(pendingTimer)
      pendingTimer = window.setTimeout(() => {
        if (!pendingTrack || !connecting) return
        const track = pendingTrack
        pendingTrack = undefined
        connecting = false
        const replacement = frame.cloneNode(false) as HTMLIFrameElement
        replacement.removeAttribute('id')
        frame.replaceWith(replacement)
        connection?.destroy()
        frame = replacement
        playTrack(track.index, track.videoId)
      }, 4000)
      return
    }
    const selected = new URL(source)
    selected.pathname = `/embed/${videoId}`
    selected.searchParams.set('autoplay', '1')
    frame.src = selected.href
  }

  function selectRow(row: Element, index: number) {
    selectedRow?.removeAttribute('data-selected')
    selectedRow?.firstElementChild?.removeAttribute('aria-current')
    selectedRow = row
    row.setAttribute('data-selected', '')
    row.firstElementChild?.setAttribute('aria-current', 'true')
    updatePosition(index)
  }

  function clearSelection() {
    selectedRow?.removeAttribute('data-selected')
    selectedRow?.firstElementChild?.removeAttribute('aria-current')
    selectedRow = undefined
    const text = `${items.length}개`
    if (position.textContent === text) return
    position.textContent = text
    positionStatus.textContent = `전체 ${items.length}개 동영상`
  }

  items.forEach(({ title, videoId, channelTitle, thumbnailUrl, durationSeconds }, index) => {
    const row = document.createElement('li')
    const button = document.createElement('button')
    button.type = 'button'
    if (thumbnailUrl) {
      const preview = document.createElement('span')
      preview.className = 'embedvideo-playlist-preview'
      const thumbnail = document.createElement('img')
      thumbnail.src = thumbnailUrl
      thumbnail.alt = ''
      thumbnail.loading = 'lazy'
      thumbnail.width = 64
      thumbnail.height = 36
      thumbnail.addEventListener('error', () => preview.remove(), { once: true })
      preview.append(thumbnail)
      if (durationSeconds) {
        const duration = document.createElement('span')
        duration.className = 'embedvideo-playlist-duration'
        duration.textContent = formatDuration(durationSeconds)
        preview.append(duration)
      }
      button.append(preview)
    }
    const label = document.createElement('span')
    const trackTitle = document.createElement('span')
    trackTitle.textContent = title
    label.append(trackTitle)
    if (channelTitle) {
      const channel = document.createElement('span')
      channel.className = 'embedvideo-playlist-channel'
      channel.textContent = channelTitle
      label.append(channel)
    }
    button.append(label)
    button.addEventListener('click', () => {
      selectRow(row, index)
      if (activeRow !== row) {
        activeRow?.removeAttribute('data-playing')
        activeRow = undefined
      }
      playTrack(index, videoId)
    })
    row.append(button)
    list.append(row)
  })
  panel.append(header, list)
  if (figure.style.width) {
    figure.style.setProperty('--embedvideo-player-width', figure.style.width)
    if (figure.style.width.endsWith('px') && parseFloat(figure.style.width) < 320) {
      figure.setAttribute('data-playlist-narrow-player', '')
    }
  }
  player.after(panel)
  const resizeObserver = new ResizeObserver(() => {
    const videoRect = player.getBoundingClientRect()
    const panelRect = panel.getBoundingClientRect()
    const sameRow = videoRect.width > 0 && panelRect.width > 0 && Math.abs(videoRect.top - panelRect.top) < 2
    figure.toggleAttribute('data-playlist-side-by-side', sameRow)
  })
  resizeObserver.observe(figure)

  const api = await loadYouTubeAPI()

  function findTrackIndex(target: YouTubePlayer) {
    const index = target.getPlaylistIndex()
    const videoId = parseVideoId(target.getVideoUrl()) ?? target.getPlaylist()?.[index]
    if (!videoId) return -1

    return items[index]?.videoId === videoId ? index : items.findIndex(item => item.videoId === videoId)
  }

  connecting = true
  try {
    connection = new api.Player(frame, {
      events: {
        onReady: ({ target }) => {
          if (!connecting) return
          window.clearTimeout(pendingTimer)
          youtubePlayer = target
          connecting = false
          if (pendingTrack) {
            const { index, videoId } = pendingTrack
            pendingTrack = undefined
            playTrack(index, videoId)
          }
          const index = findTrackIndex(target)
          if (!selectedRow && index >= 0) updatePosition(index)
        },
        onStateChange: ({ target, data }) => {
          if (target !== youtubePlayer || data === api.PlayerState.BUFFERING) return

          activeRow?.removeAttribute('data-playing')
          activeRow = undefined
          if (data !== api.PlayerState.PLAYING) return

          const rowIndex = findTrackIndex(target)
          const row = list.children[rowIndex]
          if (!row) {
            clearSelection()
            return
          }

          selectRow(row, rowIndex)
          activeRow = row
          row.setAttribute('data-playing', '')
          const rowRect = row.getBoundingClientRect()
          const listRect = list.getBoundingClientRect()
          if (rowRect.bottom > listRect.bottom) list.scrollTop += rowRect.bottom - listRect.bottom
          else if (rowRect.top < listRect.top) list.scrollTop += rowRect.top - listRect.top
        },
      },
    })
  } catch (error) {
    connecting = false
    throw error
  }
}

export function mountYouTubeEmbeds() {
  document.querySelectorAll<HTMLIFrameElement>(
    '.mw-parser-output figure:not([data-service="youtubeplaylist"]) iframe.embedvideo-player[src^="//www.youtube-nocookie.com/embed/"]',
  ).forEach((iframe) => {
    if (new URL(iframe.src).protocol === 'http:') iframe.src = `https:${iframe.getAttribute('src')}`
  })

  const figures = document.querySelectorAll<HTMLElement>('.mw-parser-output figure.embedvideo[data-service="youtubeplaylist"]')
  if (!figures.length) return

  if (typeof IntersectionObserver === 'undefined') {
    figures.forEach((figure) => {
      void addPlaylist(figure).catch(() => undefined)
    })
    return
  }

  const observer = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue
      const figure = entry.target as HTMLElement
      observer.unobserve(figure)
      void addPlaylist(figure).catch(() => undefined)
    }
  }, { rootMargin: '400px 0px' })
  figures.forEach(figure => observer.observe(figure))
}

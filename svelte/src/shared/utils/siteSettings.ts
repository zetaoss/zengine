import { writable } from 'svelte/store'

export type Theme = 'system' | 'light' | 'dark'

export type SiteSettings = {
  theme: Theme
  headingNumbers: boolean
}

// The head scripts in svelte/src/app.html and SkinZetaSkin.php read the same keys before the first paint.
const THEME_KEY = 'theme'
const HEADING_NUMBERS_KEY = 'headingNumbers'

function load(): SiteSettings {
  try {
    const theme = localStorage.getItem(THEME_KEY)
    return {
      theme: theme === 'light' || theme === 'dark' ? theme : 'system',
      headingNumbers: localStorage.getItem(HEADING_NUMBERS_KEY) !== 'off',
    }
  } catch {
    return { theme: 'system', headingNumbers: true }
  }
}

// A null value removes the key, which means the default. Without storage the choice lasts until the page is left.
function save(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key)
    else localStorage.setItem(key, value)
  } catch {
    return
  }
}

function apply({ theme, headingNumbers }: SiteSettings) {
  const dark = theme === 'dark' || (theme === 'system' && matchMedia('(prefers-color-scheme: dark)').matches)
  const { classList } = document.documentElement
  classList.toggle('dark', dark)
  classList.toggle('skin-theme-clientpref-night', dark)
  classList.toggle('no-heading-numbers', !headingNumbers)
}

let current: SiteSettings = { theme: 'system', headingNumbers: true }

export const siteSettings = writable<SiteSettings>(current)

function update(next: SiteSettings) {
  current = next
  apply(next)
  siteSettings.set(next)
}

export function setTheme(theme: Theme) {
  save(THEME_KEY, theme === 'system' ? null : theme)
  update({ ...current, theme })
}

export function setHeadingNumbers(headingNumbers: boolean) {
  save(HEADING_NUMBERS_KEY, headingNumbers ? null : 'off')
  update({ ...current, headingNumbers })
}

// Keeps the page in step with the stored choice, the device theme, other tabs and pages restored by the back button.
export function watchSiteSettings(): () => void {
  const reload = () => update(load())
  const onStorage = (e: StorageEvent) => {
    if (e.key === null || e.key === THEME_KEY || e.key === HEADING_NUMBERS_KEY) reload()
  }
  const onPageShow = (e: PageTransitionEvent) => {
    if (e.persisted) reload()
  }
  const onDeviceTheme = () => apply(current)
  const media = matchMedia('(prefers-color-scheme: dark)')

  reload()
  window.addEventListener('storage', onStorage)
  window.addEventListener('pageshow', onPageShow)
  media.addEventListener('change', onDeviceTheme)

  return () => {
    window.removeEventListener('storage', onStorage)
    window.removeEventListener('pageshow', onPageShow)
    media.removeEventListener('change', onDeviceTheme)
  }
}

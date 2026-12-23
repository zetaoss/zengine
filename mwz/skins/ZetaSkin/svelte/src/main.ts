import './assets/app.css'
import '#shared/components/navbar/CSearch.svelte'
import '#shared/components/CSiteFooter.svelte'
import '#shared/components/CSiteRemocon.svelte'
import './components/PageMeta.svelte'
import './components/PageMenu.svelte'
import './components/PageFooter.svelte'
import './components/UserMenu.svelte'
import './components/binder/BinderApex.svelte'
import './components/disambig/DisambigApex.svelte'
import './components/editbox/EditBox.svelte'
import './components/toc/TocApex.svelte'
import '#shared/components/CAdsenseSlot.svelte'
import '#shared/ui/confirm/ConfirmHost.svelte'
import '#shared/ui/toast/ToastHost.svelte'
import { mount } from 'svelte'
import LoginMethodsView from '#shared/components/loginMethods/LoginMethodsView.svelte'

import shortcutForPageButtons from '#lib/utils/shortcutForPageButtons.ts'
import wikitableScroll from '#lib/utils/wikitableScroll.ts'
import { mountYouTubeEmbeds } from '#lib/utils/youtubePlaylist.ts'
import setupWikiCompatibility from './utils/wikiCompatibility'
import { setTrackingGate } from '#shared/stores/trackingStore.ts'
import { runVisibleHeightsUpdater } from '#lib/utils/runVisibleHeightsUpdater.ts'

import { mountRunbox } from './components/runbox/runbox'

setTrackingGate(() => window.RLCONF?.wgAction === 'view' && (window.RLCONF?.wgUserId ?? 0) === 0 && (window.RLCONF?.wgArticleId ?? 0) > 0)

const loginMethodsTarget = document.getElementById('zeta-loginmethods')
if (loginMethodsTarget) {
  if (new URLSearchParams(window.location.search).has('zeta-loginmethods')) {
    window.location.hash = 'mw-prefsection-loginmethods'
  }
  mount(LoginMethodsView, { target: loginMethodsTarget, props: { embedded: true } })
}

runVisibleHeightsUpdater()
mountRunbox()
mountYouTubeEmbeds()
shortcutForPageButtons()
wikitableScroll()
setupWikiCompatibility()

if (!document.querySelector('confirm-host')) {
  document.body.appendChild(document.createElement('confirm-host'))
}
if (!document.querySelector('toast-host')) {
  document.body.appendChild(document.createElement('toast-host'))
}

if (!document.querySelector('edit-box')) {
  document.body.appendChild(document.createElement('edit-box'))
}

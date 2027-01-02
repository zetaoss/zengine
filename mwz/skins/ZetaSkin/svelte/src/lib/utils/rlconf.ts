import type { Binder } from '#lib/types/binder.ts'
import type { Contributor } from '#lib/types/contributor.ts'
import type { Disambig } from '#lib/types/disambig.ts'
import type { DataToc } from '#lib/types/toc.ts'
import type { Menu } from '#shared/types/menu.ts'

type DisambigRegistration = {
  baseTitle: string
  exists: boolean
  sourceTitle: string
  targetTitle: string
}

type RLConfig = {
  binders: Binder[]
  contributors: Contributor[]
  dataToc: DataToc
  disambig?: Disambig | null
  disambigRegistration?: DisambigRegistration | null
  lastModified: string | null
  menu: Menu
  wgAction: string
  wgArticleId: number
  wgPageName?: string
  wgTitle?: string
  wgUserGroups: string[]
  wgUserId: number
  wgUserName: string
}

export default function getRLCONF(): RLConfig {
  return (globalThis as unknown as { RLCONF: RLConfig }).RLCONF
}

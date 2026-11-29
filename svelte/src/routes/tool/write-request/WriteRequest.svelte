<svelte:options runes={true} />

<script lang="ts">
  import { getWikiViewHref } from '#shared/utils/wikiLink.ts'
  import { mdiTrashCanOutline } from '@mdi/js'
  import { get } from 'svelte/store'

  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import { page } from '$app/state'
  import { SvelteURLSearchParams } from 'svelte/reactivity'
  import ThePagination from '#lib/components/pagination/ThePagination.svelte'
  import type { PaginateData } from '#lib/components/pagination/types.ts'
  import useAuthStore from '#lib/stores/auth.ts'
  import AvatarUser from '#lib/components/avatar/AvatarUser.svelte'
  import CButton from '#shared/ui/CButton.svelte'
  import { showConfirm } from '#shared/ui/confirm/confirm.ts'
  import { showToast } from '#shared/ui/toast/toast.ts'
  import ZIcon from '#shared/ui/ZIcon.svelte'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'
  import ZTabs from '#lib/ui/ZTabs.svelte'
  import httpy from '#shared/utils/httpy.ts'

  import WriteRequestNew from './WriteRequestNew.svelte'

  interface Row {
    hit: number
    id: number
    user_id: number
    user_name: string
    writer_id: number
    writer_name?: string
    rate: number
    ref: number
    title: string
    writed_at: string
    updated_at: string
  }

  interface RespData {
    current_page: number
    data: Row[]
    last_page: number
  }

  interface Count {
    done: number
    todo: number
  }

  type Mode = 'todo' | 'todo-top' | 'done'

  const auth = useAuthStore()
  const canWrite = auth.canWrite
  const canDelete = auth.canDelete

  let mode = $derived.by((): Mode => {
    const m = page.params.mode
    if (m === 'todo-top' || m === 'done') return m
    return 'todo'
  })

  let respData = $state<RespData>({ current_page: 1, data: [], last_page: 1 })
  let paginateData = $state<PaginateData | null>(null)
  let currentPage = $state(1)
  let showModal = $state(false)
  let count = $state<Count>({ done: 0, todo: 0 })
  let loading = $state(true)

  let observedRoutePage = 0
  let observedRouteMode: string | null = null

  let routePage = $derived.by(() => {
    const p = Number(page.url.searchParams.get('page'))
    return Number.isFinite(p) && p > 0 ? p : 1
  })

  let modeTabs = $derived([
    { value: 'todo', label: '요청', badge: count.todo, href: resolve('/tool/write-request/[mode]', { mode: 'todo' }) },
    { value: 'todo-top', label: '추천', href: resolve('/tool/write-request/[mode]', { mode: 'todo-top' }) },
    { value: 'done', label: '완료', badge: count.done, href: resolve('/tool/write-request/[mode]', { mode: 'done' }) },
  ])

  $effect(() => {
    if (routePage !== observedRoutePage || mode !== observedRouteMode) {
      observedRoutePage = routePage
      observedRouteMode = mode
      currentPage = routePage
      void fetchData()
    }
  })

  async function fetchCount() {
    const [data, err] = await httpy.get<Count>('/api/write-request/count')
    if (err) {
      console.error(err)
      return
    }
    count = data
  }

  async function fetchPage() {
    const [data, err] = await httpy.get<RespData>(`/api/write-request/${mode}`, {
      page: String(currentPage),
    })

    if (err) {
      console.error(err)
      loading = false
      return
    }

    respData = data
    paginateData = {
      current_page: data.current_page,
      last_page: data.last_page,
      path: `/tool/write-request/${mode}`,
    }

    loading = false
  }

  async function fetchData() {
    loading = true
    await fetchCount()
    if (typeof window !== 'undefined') {
      window.scrollTo(0, 0)
    }
    await fetchPage()
  }

  async function requireAuthConfirm(actionMsg: string) {
    if (get(canWrite)) return true

    if (
      await showConfirm(`${actionMsg}하려면 로그인이 필요합니다. 로그인하시겠습니까?`, {
        okText: '로그인',
      })
    ) {
      await goto(resolve(loginPath() as '/login'))
    }
    return false
  }

  async function openModal() {
    if (!(await requireAuthConfirm('작성요청을 등록'))) return

    showModal = true
  }

  function loginPath() {
    const searchParams = new URLSearchParams({
      returnto: `:${page.url.pathname}${page.url.search}`,
    })

    return `/login?${searchParams}`
  }

  function closeModal() {
    showModal = false
    void fetchData()
  }

  function setMode(nextMode: Mode) {
    const searchParams = new SvelteURLSearchParams(page.url.search)
    searchParams.delete('page')
    const search = searchParams.size ? `?${searchParams}` : ''
    void goto(`${resolve('/tool/write-request/[mode]', { mode: nextMode })}${search}`, { replace: true, reset: false })
  }

  async function del(row: Row) {
    const ok = await showConfirm(`'${row.title}' 건을 삭제하시겠습니까 ? `, { okVariant: 'destructive' })
    if (!ok) return

    const [, err] = await httpy.delete(`/api/write-request/${row.id}`)
    if (err) {
      console.error(err)
      showToast(err.message || '삭제 실패')
      return
    }

    await fetchData()
    showToast('삭제 완료')
  }

  async function recommend(row: Row) {
    if (!(await requireAuthConfirm('추천'))) return

    const [data, err] = await httpy.post<{ ok: boolean; rate: number }>(`/api/write-request/${row.id}/recommend`)
    if (err) {
      console.error(err)
      return
    }

    row.rate = data.rate
  }

  function getTitleHref(row: Row) {
    if (mode === 'done') return getWikiViewHref(row.title)
    return `/w/index.php?search=${encodeURIComponent(row.title)}`
  }

  function getDateText(row: Row) {
    return row.updated_at.substring(0, 10)
  }

  function getWrittenDateText(row: Row) {
    const writedAt = (row.writed_at || '').trim()
    if (writedAt) return writedAt.substring(0, 10)
    return row.updated_at.substring(0, 10)
  }

  function getRequestUser(row: Row) {
    return { id: row.user_id, name: row.user_name }
  }

  function getDisplayUser(row: Row) {
    return {
      id: row.writer_id > 0 ? row.writer_id : 0,
      name: row.writer_name || (row.writer_id === 0 ? 'Unknown' : ''),
    }
  }

</script>

<div class="p-3 md:p-5">
  <h2 class="my-5 text-2xl font-bold">작성 요청</h2>
  <WriteRequestNew show={showModal} onClose={closeModal} />

  <ZTabs tabs={modeTabs} selected={mode} onChange={(value) => setMode(value as Mode)} />

  <div class="flex justify-end py-3">
    <CButton variant="outline" onclick={openModal}>등록</CButton>
  </div>

  <div class="overflow-x-auto">
    <table class="z-table">
      <thead>
        <tr>
          <th class="hidden md:table-cell">번호</th>
          <th>제목</th>
          <th>추천</th>
          <th>검색</th>
          <th>역링크</th>
          {#if mode === 'done'}
            <th>요청</th>
            <th>작성</th>
          {:else}
            <th class="hidden md:table-cell">요청자</th>
            <th>
              <span class="md:hidden">요청</span>
              <span class="hidden md:inline">요청일</span>
            </th>
          {/if}
        </tr>
        {#if loading}
          <tr>
            <th colspan={7} class="p-0!">
              <div class="progress-wrap">
                <div class="progress-bar"></div>
              </div>
              {#if !respData.data.length}
                <div class="flex h-32 items-center justify-center">
                  <ZSpinner />
                </div>
              {/if}
            </th>
          </tr>
        {/if}
      </thead>

      <tbody>
        {#each respData.data as row (row.id)}
          <tr>
            <td class="hidden text-center md:table-cell">{row.id}</td>
            <td class="w-[35%]">
              <span class="text-xs shrink-0 md:hidden">{row.id}</span>
              <br class="md:hidden" />
              <div class="flex items-center gap-2">
                <a href={getTitleHref(row)} rel="external" class={mode === 'done' ? '' : 'new'}>{row.title}</a>
                {#if $canDelete(row.user_id)}
                  <CButton variant="ghost" size="small" title="삭제" onclick={() => del(row)}>
                    <ZIcon path={mdiTrashCanOutline} />
                  </CButton>
                {/if}
              </div>
            </td>
            <td class="text-center">
              {#if mode === 'done'}
                {row.rate}
              {:else}
                <CButton variant="outline" class="min-w-10 px-2 py-1" onclick={() => recommend(row)}>{row.rate}</CButton>
              {/if}
            </td>
            <td class="text-center">{row.hit}</td>
            <td class="text-center">
              <a href={`/wiki/특수:가리키는문서/${row.title}`} rel="external" class="btn">{row.ref}</a>
            </td>
            {#if mode === 'done'}
              <td class="text-center">
                <div>{getDateText(row)}</div>
                <div class="mt-1">
                  <AvatarUser user={getRequestUser(row)} />
                </div>
              </td>
              <td class="text-center">
                <div>{getWrittenDateText(row)}</div>
                <div class="mt-1">
                  <AvatarUser user={getDisplayUser(row)} />
                </div>
              </td>
            {:else}
              <td class="hidden md:table-cell">
                <AvatarUser user={getRequestUser(row)} />
              </td>
              <td class="text-center">
                <div class="md:hidden">
                  <AvatarUser user={getRequestUser(row)} />
                  <br />
                  <span class="text-xs">{getDateText(row)}</span>
                </div>
                <div class="hidden md:block">{getDateText(row)}</div>
              </td>
            {/if}
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  <div class="py-4 text-right">
    <CButton variant="outline" onclick={openModal}>등록</CButton>
  </div>

  {#if paginateData}
    <div class="pb-4">
      <ThePagination {paginateData} />
    </div>
  {/if}
</div>

<style>
  .progress-wrap {
    overflow: hidden;
    width: 100%;
    height: 4px;
    background: var(--background-color-progressive-subtle);
  }

  .progress-bar {
    width: 100%;
    height: 100%;
    animation: write-request-progress 1s infinite linear;
    background: var(--color-progressive);
    transform-origin: 0% 50%;
  }

  @keyframes write-request-progress {
    0% {
      transform: translateX(0) scaleX(0);
    }

    40% {
      transform: translateX(0) scaleX(0.4);
    }

    100% {
      transform: translateX(100%) scaleX(0.5);
    }
  }
</style>

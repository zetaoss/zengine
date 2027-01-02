<svelte:options runes={true} />

<script lang="ts">
  import { mdiTrashCanOutline } from '@mdi/js'

  import { page } from '$app/state'
  import ThePagination from '#lib/components/pagination/ThePagination.svelte'
  import type { PaginateData } from '#lib/components/pagination/types.ts'
  import { useOnelineDelete } from '#lib/composables/useOnelineDelete.ts'
  import AvatarUser from '#lib/components/avatar/AvatarUser.svelte'
  import ShortDate from '#lib/components/ShortDate.svelte'
  import CButton from '#shared/ui/CButton.svelte'
  import ZIcon from '#shared/ui/ZIcon.svelte'
  import ZSpinner from '#shared/ui/ZSpinner.svelte'
  import httpy from '#shared/utils/httpy.ts'
  import linkifyText from '#shared/utils/linkifyText.ts'

  interface Row {
    id: number
    user_id: number
    user_name: string
    created: string
    message: string
  }

  let rows = $state<Row[]>([])
  let paginateData = $state<PaginateData | null>(null)
  let isLoading = $state(false)
  let loadError = $state<string | null>(null)

  const { del, canDelete } = useOnelineDelete({
    onSuccess: () => {
      fetchList()
    },
  })

  let pageNumber = $derived.by(() => {
    const p = Number(page.url.searchParams.get('page'))
    return Number.isFinite(p) && p > 0 ? p : 1
  })

  let lastPage = 0

  async function fetchList() {
    isLoading = true
    loadError = null

    const [data, err] = await httpy.get<{
      data: Row[]
      current_page: number
      last_page: number
    }>('/api/onelines', { page: pageNumber })

    if (err) {
      console.error(err)
      rows = []
      paginateData = null
      loadError = '목록을 불러오지 못했습니다.'
      isLoading = false
      return
    }

    const messages = await linkifyText(data.data.map((r) => r.message || ''))
    rows = data.data.map((r, i) => ({
      ...r,
      message: messages[i] ?? '',
    }))
    paginateData = {
      current_page: data.current_page,
      last_page: data.last_page,
      path: '/onelines',
    }
    isLoading = false
  }

  $effect(() => {
    if (pageNumber !== lastPage) {
      lastPage = pageNumber
      void fetchList()
    }
  })
</script>

<div class="p-5">
  <h2 class="my-5 text-2xl font-bold">한줄잡담</h2>

  <div class="z-card">
    {#if isLoading}
      <div class="flex items-center justify-center py-10 text-a-gray-500">
        <ZSpinner />
      </div>
    {:else if loadError}
      <div class="py-10 text-center text-a-red-500">
        {loadError}
      </div>
    {:else if rows.length === 0}
      <div class="py-10 text-center text-a-gray-500">아직 등록된 한줄잡담이 없습니다.</div>
    {:else}
      {#each rows as r (r.id)}
        <div class="border-b px-3 py-3 last:border-b-0">
          <AvatarUser user={{ id: r.user_id, name: r.user_name }} />
          <!-- eslint-disable-next-line svelte/no-at-html-tags -->
          <span class="ml-1">{@html r.message}</span>
          <ShortDate value={r.created} />
          {#if $canDelete(r.user_id)}
            <CButton variant="ghost" class="z-muted3 py-1 align-middle leading-none" onclick={() => del(r)}>
              <ZIcon path={mdiTrashCanOutline} />
            </CButton>
          {/if}
        </div>
      {/each}
    {/if}
  </div>

  {#if !isLoading && !loadError}
    <div class="py-4 text-center">
      {#if paginateData}
        <ThePagination {paginateData} />
      {/if}
    </div>
  {/if}
</div>

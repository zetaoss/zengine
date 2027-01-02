<script lang="ts">
  import { getWikiViewHref } from '#shared/utils/wikiLink.ts'
  import { onMount } from 'svelte'

  import AvatarUser from '#lib/components/avatar/AvatarUser.svelte'
  import { formatShortDate } from '#lib/utils/shortDate.ts'
  import ZSkeleton from '#lib/ui/ZSkeleton.svelte'
  import httpy from '#shared/utils/httpy.ts'
  import linkifyText from '#shared/utils/linkifyText.ts'
  import { formatDateTime } from '#shared/utils/time.ts'

  interface Row {
    id: number
    page_id: number
    page_title: string
    message: string
    created: string

    user_id: number
    user_name: string
    loading?: boolean
  }

  let rows: Row[] = []

  const load = async () => {
    const [data, err] = await httpy.get<Row[]>('/api/comments/recent')
    if (err) {
      console.error('recent comments', err)
      return
    }

    const safeRows = data ?? []
    rows = safeRows.map((x) => ({
      ...x,
      message: '',
      loading: true,
    }))

    const linkedMessages = await linkifyText(safeRows.map((x) => x.message || ''))
    rows = safeRows.map((x, i) => ({
      ...x,
      message: linkedMessages[i] ?? '',
      loading: false,
    }))
  }

  onMount(load)
</script>

<div class="min-h-96">
  {#each rows as r (r.id)}
    <div class="py-2">
      <a href={getWikiViewHref(r.page_title)} rel="external" data-sveltekit-reload>{r.page_title.replace(/_/g, ' ')}</a>
      <span class="ml-3 inline-block">
        <AvatarUser user={{ id: r.user_id, name: r.user_name }} />
        <time class="ml-1 text-xs text-muted-foreground" datetime={r.created} title={formatDateTime(r.created)}
          >{formatShortDate(r.created)}</time
        >
      </span>
      <div class="line-clamp-3 wrap-break-word text-ellipsis">
        {#if r.loading}
          <ZSkeleton width="12rem" height="0.875rem" />
        {:else}
          <!-- eslint-disable-next-line svelte/no-at-html-tags -->
          {@html r.message}
        {/if}
      </div>
    </div>
  {/each}
</div>

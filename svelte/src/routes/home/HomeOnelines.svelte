<script lang="ts">
  import { mdiTrashCanOutline } from '@mdi/js'
  import { onMount } from 'svelte'

  import { useOnelineDelete } from '#lib/composables/useOnelineDelete.ts'
  import useAuthStore from '#lib/stores/auth.ts'
  import AvatarUser from '#lib/components/avatar/AvatarUser.svelte'
  import CButton from '#shared/ui/CButton.svelte'
  import { formatShortDate } from '#lib/utils/shortDate.ts'
  import { showToast } from '#shared/ui/toast/toast.ts'
  import ZIcon from '#shared/ui/ZIcon.svelte'
  import httpy from '#shared/utils/httpy.ts'
  import linkifyText from '#shared/utils/linkifyText.ts'
  import { formatDateTime } from '#shared/utils/time.ts'

  interface Row {
    id: number
    user_id: number
    user_name: string
    created: string
    message: string
  }

  let rows: Row[] = []
  let message = ''
  let isSubmitting = false

  const auth = useAuthStore()
  const canWrite = auth.canWrite
  const canDelete = auth.canDelete

  $: trimmedMessage = message.trim()
  $: canSubmit = trimmedMessage.length > 0 && !isSubmitting

  const { del } = useOnelineDelete({
    onSuccess: (row) => {
      rows = rows.filter((item) => item.id !== row.id)
    },
  })

  const load = async () => {
    const [data, err] = await httpy.get<Row[]>('/api/onelines/recent')
    if (err) {
      console.error(err)
      return
    }

    const safeRows = data ?? []
    const linkedMessages = await linkifyText(safeRows.map((r) => r.message || ''))
    rows = safeRows.map((r, i) => ({
      ...r,
      message: linkedMessages[i] ?? '',
    }))
  }

  const submit = async () => {
    if (!$canWrite) {
      showToast('작성 불가')
      return
    }
    if (!canSubmit) return

    isSubmitting = true
    const [data, err] = await httpy.post<Row>('/api/onelines', {
      message: trimmedMessage,
    })
    if (err) {
      console.error('create oneline', err)
      showToast(err.message || '등록 실패')
      isSubmitting = false
      return
    }

    rows = [
      {
        ...data,
        message: (await linkifyText([data.message]))[0] ?? '',
      },
      ...rows,
    ]
    message = ''
    isSubmitting = false
  }

  const notifyLogin = () => {
    if (!$canWrite) {
      showToast('로그인하면 글을 쓸 수 있어요.')
    }
  }

  onMount(load)
</script>

<form class="mb-2 flex items-center gap-2" on:submit|preventDefault={submit}>
  <div class="relative flex-1">
    <input
      bind:value={message}
      type="text"
      class="w-full rounded border p-1 px-2"
      placeholder="What’s on your mind?"
      disabled={!$canWrite || isSubmitting}
    />
    {#if !$canWrite}
      <button type="button" aria-label="login required" class="absolute inset-0 z-10 cursor-not-allowed" on:click={notifyLogin}></button>
    {/if}
  </div>
  <button type="submit" class="rounded border px-3 py-1 text-sm disabled:opacity-40" disabled={!$canWrite || !canSubmit}> 등록 </button>
</form>

<div class="min-h-96">
  {#each rows as r (r.id)}
    <div class="py-2">
      <AvatarUser user={{ id: r.user_id, name: r.user_name }} />
      <!-- eslint-disable-next-line svelte/no-at-html-tags -->
      <span class="ml-1">{@html r.message}</span>
      <time class="ml-1 text-xs text-muted-foreground" datetime={r.created} title={formatDateTime(r.created)}
        >{formatShortDate(r.created)}</time
      >
      {#if $canDelete(r.user_id)}
        <CButton variant="ghost" class="z-muted3 py-1 align-middle leading-none" onclick={() => del(r)}>
          <ZIcon path={mdiTrashCanOutline} />
        </CButton>
      {/if}
    </div>
  {/each}
</div>

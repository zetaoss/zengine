<script lang="ts">
  import { formatShortDate } from '#lib/utils/shortDate.ts'
  import { formatDateTime } from '#shared/utils/time.ts'

  export let value: string | null | undefined

  $: text = formatShortDate(value)
</script>

{#if text}
  <time class="ml-1 shrink-0 text-xs whitespace-nowrap text-muted-foreground" datetime={value} title={formatDateTime(value)}>{text}</time>
{/if}

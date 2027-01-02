<svelte:options customElement={{ tag: 'page-meta', shadow: 'none' }} />

<script lang="ts">
  import { mdiClockOutline } from '@mdi/js'

  import getRLCONF from '#lib/utils/rlconf.ts'
  import AvatarIcon from '#shared/components/avatar/AvatarIcon.svelte'
  import ZIcon from '#shared/ui/ZIcon.svelte'
  import { formatDate, parseMwTimestamp } from '#shared/utils/time.ts'

  const { contributors, menu, lastModified } = getRLCONF()
  const historyHref = menu?.views?.history?.href ?? null
  const lastMod = formatDate(parseMwTimestamp(lastModified)?.toISOString())
</script>

{#if contributors?.length}
  {#if historyHref}
    <a href={historyHref} class="text-foreground/80 inline-flex items-center gap-1">
      <ZIcon path={mdiClockOutline} class="h-4 w-4" />
      {lastMod}
    </a>
  {/if}
  <span class="pl-3 -space-x-0.5">
    {#each contributors as u (u.id)}
      <a href={`/user/${u.name}`}>
        <AvatarIcon user={u} showBorder={true} />
      </a>
    {/each}
  </span>
{/if}

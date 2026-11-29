<script lang="ts">
  import { getWikiViewHref } from '#shared/utils/wikiLink.ts'
  import { onMount } from 'svelte'

  import httpy from '#shared/utils/httpy.ts'

  interface Row {
    title: string
  }

  interface Data {
    query?: {
      recentchanges: Row[]
    }
  }

  let rows: Row[] = []

  const load = async () => {
    const [data, err] = await httpy.get<Data>('/w/api.php', {
      format: 'json',
      action: 'query',
      list: 'recentchanges',
      rcprop: 'title',
      rcnamespace: 0,
      rctype: 'new',
      rcshow: '!bot|!anon',
      rclimit: 25,
    })
    if (err) {
      console.error('recentchanges', err)
      return
    }
    rows = data?.query?.recentchanges ?? []
  }

  onMount(load)
</script>

<ul>
  {#each rows as r (r.title)}
    <li>
      <a href={getWikiViewHref(r.title)} data-sveltekit-reload>{r.title}</a>
    </li>
  {/each}
</ul>

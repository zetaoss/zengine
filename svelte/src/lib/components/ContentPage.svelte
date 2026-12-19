<svelte:options runes={true} />

<script lang="ts">
  import { onMount } from 'svelte'

  let { title, html }: { title: string; html: string } = $props()

  onMount(() => () => {
    document.title = '제타위키'
  })
</script>

<svelte:head>
  <title>{title} - 제타위키</title>
</svelte:head>

<!-- eslint-disable-next-line svelte/no-at-html-tags -- built from src/content/*.md in this repository -->
<article class="content mx-auto max-w-3xl px-4 pb-12">{@html html}</article>

<style>
  .content {
    line-height: 1.75;

    :global(h1) {
      margin: 1.25rem 0;
      font-size: 1.5rem;
      font-weight: 700;
    }

    :global(h2) {
      margin: 2rem 0 0.5rem;
      font-size: 1.125rem;
      font-weight: 700;
    }

    :global(p),
    :global(ul) {
      margin: 0.75rem 0;
    }

    :global(ul) {
      padding-left: 1.5rem;
      list-style: disc;
    }
  }
</style>

<script lang="ts">
    import type { Snippet } from 'svelte';

    interface Props {
        /** The name of the page, in the tab and above the title. */
        name: string;
        title: string;
        description: string;
        children?: Snippet;
    }

    const { name, title, description, children }: Props = $props();
</script>

<svelte:head>
    <title>{name} | EVcore</title>
    <meta name="description" content={description} />
    <meta property="og:title" content="{name} | EVcore" />
    <meta property="og:description" content={description} />
</svelte:head>

<section class="top">
    <div class="inner">
        <p class="label mark">{name}</p>
        <h1>{title}</h1>
        <p class="lede">{description}</p>
        {#if children}<div class="actions">{@render children()}</div>{/if}
    </div>
</section>

<style>
    .top {
        padding-block: clamp(3.5rem, 8vw, 6.5rem) clamp(3rem, 6vw, 5rem);
    }

    h1 {
        max-width: 18ch;
        font-size: clamp(2.75rem, 6.5vw, 5rem);
    }
</style>

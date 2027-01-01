<script lang="ts">
    import type { Snippet } from 'svelte';
    import type { HTMLAnchorAttributes } from 'svelte/elements';
    import { resolve } from '$app/paths';

    interface Props extends HTMLAnchorAttributes {
        /** A path of this site, such as /platform/, or a whole address. */
        href: string;
        children: Snippet;
    }

    const { href, children, ...rest }: Props = $props();

    // "/" is the name of a route. The build fails on a path that has no page.
    const address = $derived(
        href.startsWith('/') ? resolve('/') + href.slice(1) : href,
    );
</script>

<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
<a href={address} {...rest}>{@render children()}</a>

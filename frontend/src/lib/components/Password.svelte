<script lang="ts">
    import type { Snippet } from 'svelte';

    interface Props {
        password: string;
        /** What to do with it. */
        children: Snippet;
    }

    const { password, children }: Props = $props();
</script>

<p>{@render children()} EVCore does not show it again:</p>
<pre><code>{password}</code></pre>

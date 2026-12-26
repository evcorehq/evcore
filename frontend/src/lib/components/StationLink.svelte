<script lang="ts">
    import { resolve } from '$app/paths';

    const { id }: { id: string } = $props();
</script>

<a href={resolve(`/station?id=${encodeURIComponent(id)}`)}>{id}</a>

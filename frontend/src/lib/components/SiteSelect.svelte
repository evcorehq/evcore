<script lang="ts" module>
    import type { Site } from '#lib/api.ts';
    import { session } from '#lib/session.svelte.ts';

    /** Returns the sites where the user may put a station. */
    export function usable(sites: Site[]): Site[] {
        return sites.filter(({ id }) => session.mayAt('stations.write', id));
    }
</script>

<script lang="ts">
    interface Props {
        id: string;
        sites: Site[];
        siteId: number | null;
    }

    let { id, sites, siteId = $bindable() }: Props = $props();
</script>

<select {id} bind:value={siteId}>
    {#if session.mayAt('stations.write', null)}
        <option value={null}>No site</option>
    {/if}
    {#each usable(sites) as site (site.id)}
        <option value={site.id}>{site.name}</option>
    {/each}
</select>

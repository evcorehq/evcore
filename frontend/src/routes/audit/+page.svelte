<script lang="ts">
    import { onMount } from 'svelte';
    import { api, dataOf, type Entry } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import { moment } from '#lib/format.ts';
    import { Listing, live } from '#lib/listing.svelte.ts';

    const entries = new Listing<Entry>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/audit', { params: { query: { pageToken } } }),
        );
        return { items: page.entries, nextPageToken: page.nextPageToken };
    });

    onMount(() => live(entries.refresh));

    /** Returns the words of an operation: Create station for createStation. */
    function words(operation: string): string {
        const text = operation.replace(/[A-Z]/g, (c) => ` ${c.toLowerCase()}`);
        return text.charAt(0).toUpperCase() + text.slice(1);
    }

    function result(status: number | null): string {
        if (status === null) return 'No answer';
        return status < 400 ? 'Done' : `Failed (${String(status)})`;
    }

    /** Returns a target for people: without the escapes of an address. */
    function plain(target: string): string {
        try {
            return decodeURIComponent(target);
        } catch {
            return target;
        }
    }
</script>

<svelte:head><title>Audit log – EVCore</title></svelte:head>

<div class="heading"><h1>Audit log</h1></div>
<p class="hint">
    Every change through this site and the API. The commands on the host are not
    in it.
</p>

<DataTable
    name="Changes"
    columns={['Time', 'User', 'Change', 'Target', 'Result']}
    listing={entries}
    key={(entry) => entry.id}
    empty="Nobody changed anything yet."
>
    {#snippet row(entry)}
        <th scope="row">{moment(entry.at)}</th>
        <td data-label="User">{entry.user.name}</td>
        <td data-label="Change">{words(entry.operation)}</td>
        <td data-label="Target"><code>{plain(entry.target)}</code></td>
        <td data-label="Result">{result(entry.status)}</td>
    {/snippet}
</DataTable>

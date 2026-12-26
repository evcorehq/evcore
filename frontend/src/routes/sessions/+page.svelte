<script lang="ts">
    import { onMount } from 'svelte';
    import { api, dataOf, messageOf, type Charge } from '#lib/api.ts';
    import { send, stop } from '#lib/commands.ts';
    import ChargeTable from '#lib/components/ChargeTable.svelte';
    import { Listing, live } from '#lib/listing.svelte.ts';

    let stationId = $state('');
    let open = $state(false);
    /** The filter in use, which changes with the button only. */
    let filter = { stationId: '', open: false };
    let answer = $state('');
    let refused = $state(false);

    const charges = new Listing<Charge>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/sessions', {
                params: { query: { ...filter, pageToken } },
            }),
        );
        return { items: page.sessions, nextPageToken: page.nextPageToken };
    });

    onMount(() => live(charges.refresh));

    async function search(event: SubmitEvent) {
        event.preventDefault();
        filter = { stationId: stationId.trim(), open };
        await charges.restart();
    }

    async function end(charge: Charge) {
        try {
            const { status } = await send(charge.stationId, stop(charge));
            refused = status !== 'Accepted';
            answer = `${charge.stationId}: ${String(status)}`;
        } catch (error) {
            refused = true;
            answer = `${charge.stationId}: ${messageOf(error)}`;
        }
        await charges.refresh();
    }
</script>

<svelte:head><title>Sessions – EVCore</title></svelte:head>

<div class="heading"><h1>Sessions</h1></div>

<search>
    <form onsubmit={search}>
        <div class="field">
            <label for="station">Station ID</label>
            <input
                id="station"
                type="search"
                bind:value={stationId}
                autocapitalize="none"
                spellcheck="false"
            />
        </div>
        <label class="check">
            <input type="checkbox" bind:checked={open} />
            Only open sessions
        </label>
        <button class="button quiet" type="submit">Filter</button>
    </form>
</search>

<p role="status" class={{ problem: refused }}>{answer}</p>
<ChargeTable {charges} onstop={end} />

<style>
    form {
        display: flex;
        flex-wrap: wrap;
        align-items: end;
        gap: 0.75rem 1rem;
        margin-block-end: 1rem;
    }

    .field {
        margin: 0;
    }

    [role='status']:empty {
        display: none;
    }
</style>

<script lang="ts">
    import type { Charge } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import StationLink from '#lib/components/StationLink.svelte';
    import { connector, energy, moment, unknown } from '#lib/format.ts';
    import type { Listing } from '#lib/listing.svelte.ts';
    import { session } from '#lib/session.svelte.ts';

    interface Props {
        charges: Listing<Charge>;
        onstop: (charge: Charge) => Promise<void>;
        withStation?: boolean;
    }

    const { charges, onstop, withStation = true }: Props = $props();

    /** The charges with a stop on its way. */
    let stopping = $state<number[]>([]);

    async function end(charge: Charge) {
        stopping.push(charge.id);
        await onstop(charge);
        stopping = stopping.filter((id) => id !== charge.id);
    }
</script>

<DataTable
    name="Sessions"
    columns={[
        'Start',
        ...(withStation ? ['Station'] : []),
        'Connector',
        'Token',
        'Energy',
        'End',
        'Reason',
    ]}
    listing={charges}
    key={(charge) => charge.id}
    empty="There are no sessions here."
>
    {#snippet row(charge)}
        <th scope="row">{moment(charge.startedAt)}</th>
        {#if withStation}
            <td data-label="Station"><StationLink id={charge.stationId} /></td>
        {/if}
        <td data-label="Connector">
            {connector(charge.evseId, charge.connectorId)}
        </td>
        <td data-label="Token">{charge.token ?? unknown}</td>
        <td data-label="Energy">{energy(charge.energyWh)}</td>
        <td data-label="End">
            {#if charge.endedAt !== null}
                {moment(charge.endedAt)}
            {:else if session.mayAt('charging.control', charge.siteId)}
                <button
                    class="button quiet"
                    type="button"
                    disabled={stopping.includes(charge.id)}
                    onclick={() => end(charge)}
                >
                    Stop the charge
                </button>
            {:else}
                Open
            {/if}
        </td>
        <td data-label="Reason">{charge.stopReason ?? unknown}</td>
    {/snippet}
</DataTable>

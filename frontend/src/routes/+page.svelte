<script lang="ts">
    import { onMount } from 'svelte';
    import {
        allSites,
        api,
        dataOf,
        messageOf,
        type Site,
        type Station,
    } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import StationLink from '#lib/components/StationLink.svelte';
    import { unknown, version } from '#lib/format.ts';
    import { Listing, live } from '#lib/listing.svelte.ts';
    import { session } from '#lib/session.svelte.ts';

    const profiles = [
        'No password and no TLS',
        'Password',
        'Password and TLS',
        'Certificate of the station',
    ];
    /** The profile that needs a certificate of the station. */
    const withCertificate = 3;

    const stations = new Listing<Station>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/stations', { params: { query: { pageToken } } }),
        );
        return { items: page.stations, nextPageToken: page.nextPageToken };
    });

    let sites = $state.raw<Site[]>([]);

    function siteName(station: Station): string {
        if (station.siteId === null) return unknown;
        return sites.find(({ id }) => id === station.siteId)?.name ?? '…';
    }

    onMount(() =>
        live(async () => {
            await stations.refresh();
            // The list is useful without the names of the sites.
            sites = await allSites().catch(() => sites);
        }),
    );

    /** Returns how many connectors have each status. */
    function connectors(station: Station): string {
        const counts = {} as Record<string, number>;
        for (const { connectorId, evseId, status } of station.connectors) {
            // Connector 0 of OCPP 1.6 is the whole station.
            if (evseId === null && connectorId === 0) continue;
            counts[status] = (counts[status] ?? 0) + 1;
        }
        return (
            Object.entries(counts)
                .map(([status, count]) => `${String(count)} ${status}`)
                .join(', ') || unknown
        );
    }

    let dialog: Dialog;
    let stationId = $state('');
    let profile = $state(1);
    let serialNumber = $state('');
    let organization = $state('');
    let siteId = $state<number | null>(null);
    /** What the user must know about the new station. */
    let added = $state<{ id: string; key: string | null } | null>(null);
    let siteProblem = $state('');

    async function askForStation() {
        stationId = serialNumber = organization = '';
        profile = 1;
        siteId = null;
        await dialog.show();
    }

    async function add() {
        const answer = dataOf(
            await api.POST('/stations', {
                body: {
                    stationId,
                    securityProfile: profile,
                    certificateSubject:
                        profile === withCertificate
                            ? { serialNumber, organization }
                            : null,
                },
            }),
        );
        // The password comes only once, so show it before anything can fail.
        const id = answer.station.stationId;
        added = { id, key: answer.authorizationKey };
        siteProblem = '';
        if (siteId !== null) {
            try {
                await api.PUT('/stations/{id}/site', {
                    params: { path: { id } },
                    body: { siteId },
                });
            } catch (error) {
                siteProblem = `The station has no site yet: ${messageOf(error)}`;
            }
        }
        await stations.refresh();
    }
</script>

<svelte:head><title>Stations – EVCore</title></svelte:head>

<div class="heading">
    <h1>Stations</h1>
    {#if session.mayChange}
        <button class="button" type="button" onclick={askForStation}>
            Add a station
        </button>
    {/if}
</div>

<div role="status">
    {#if added}
        <div class="added">
            <p>
                <strong>{added.id}</strong> may connect to
                <code>/{added.id}</code> on the port for the stations.
            </p>
            {#if added.key}
                <p>
                    Set this password in the station now. EVCore does not show
                    it again:
                </p>
                <pre><code>{added.key}</code></pre>
            {/if}
            {#if siteProblem}<p class="problem">{siteProblem}</p>{/if}
            <button
                class="button quiet"
                type="button"
                onclick={() => (added = null)}
            >
                Done
            </button>
        </div>
    {/if}
</div>

<DataTable
    name="Stations"
    columns={['Station', 'Site', 'OCPP', 'Connection', 'Connectors']}
    listing={stations}
    key={(station) => station.stationId}
    empty="There are no stations yet."
>
    {#snippet row(station)}
        <th scope="row"><StationLink id={station.stationId} /></th>
        <td data-label="Site">{siteName(station)}</td>
        <td data-label="OCPP">{version(station.protocol)}</td>
        <td data-label="Connection">
            {#if station.connected}
                Online
            {:else if station.protocol === null}
                Never connected
            {:else}
                <strong class="offline">Offline</strong>
            {/if}
        </td>
        <td data-label="Connectors">{connectors(station)}</td>
    {/snippet}
</DataTable>

<Dialog
    bind:this={dialog}
    title="Add a station"
    action="Add the station"
    run={add}
>
    <div class="field">
        <label for="station-id">Station ID</label>
        <!-- svelte-ignore a11y_autofocus -->
        <input
            id="station-id"
            bind:value={stationId}
            required
            autofocus
            maxlength="255"
            pattern="[^\/]+"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="station-id-hint"
        />
        <span class="hint" id="station-id-hint">
            The last part of the address in the station, without a slash.
        </span>
    </div>
    <fieldset>
        <legend>Security profile</legend>
        {#each profiles as name, number (number)}
            <label class="check">
                <input
                    type="radio"
                    name="profile"
                    value={number}
                    bind:group={profile}
                />
                {number}: {name}
            </label>
        {/each}
    </fieldset>
    {#if profile === withCertificate}
        <div class="field">
            <label for="serial-number">
                Serial number, the common name (CN) of the certificate
            </label>
            <input
                id="serial-number"
                bind:value={serialNumber}
                required
                maxlength="64"
            />
        </div>
        <div class="field">
            <label for="organization">
                Organization (O) of the certificate
            </label>
            <input
                id="organization"
                bind:value={organization}
                required
                maxlength="64"
            />
        </div>
    {/if}
    <div class="field">
        <label for="station-site">Site</label>
        <select id="station-site" bind:value={siteId}>
            <option value={null}>No site</option>
            {#each sites as site (site.id)}
                <option value={site.id}>{site.name}</option>
            {/each}
        </select>
    </div>
</Dialog>

<style>
    .added {
        margin-block-end: 1.5rem;
        padding: 0.5rem 1rem 1rem;
        border: 1px solid var(--accent);
        border-radius: 0.5rem;
    }

    .offline {
        color: var(--warning);
    }
</style>

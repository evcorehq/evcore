<script lang="ts">
    import { onMount } from 'svelte';
    import { api, dataOf, type Site } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import { Listing } from '#lib/listing.svelte.ts';
    import { session } from '#lib/session.svelte.ts';

    const zones = Intl.supportedValuesOf('timeZone');

    const sites = new Listing<Site>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/sites', { params: { query: { pageToken } } }),
        );
        return { items: page.sites, nextPageToken: page.nextPageToken };
    });

    onMount(() => {
        void sites.refresh();
    });

    let dialog: Dialog;
    let removeDialog: Dialog;
    /** The site in the dialog. Null for a new one. */
    let selected = $state.raw<Site | null>(null);
    let name = $state('');
    let address = $state('');
    let postalCode = $state('');
    let city = $state('');
    let country = $state('');
    // An empty input of the type number is null.
    let latitude = $state<number | null>(null);
    let longitude = $state<number | null>(null);
    let timeZone = $state('');

    async function edit(site: Site | null) {
        selected = site;
        name = site?.name ?? '';
        address = site?.address ?? '';
        postalCode = site?.postalCode ?? '';
        city = site?.city ?? '';
        country = site?.country ?? '';
        latitude = site?.latitude ?? null;
        longitude = site?.longitude ?? null;
        timeZone =
            site?.timeZone ?? Intl.DateTimeFormat().resolvedOptions().timeZone;
        await dialog.show();
    }

    async function save() {
        // The form requires both.
        if (latitude === null || longitude === null) return;
        const body = {
            name,
            address,
            postalCode,
            city,
            country: country.toUpperCase(),
            latitude,
            longitude,
            timeZone,
        };
        if (selected === null) {
            await api.POST('/sites', { body });
        } else {
            await api.PUT('/sites/{id}', {
                params: { path: { id: selected.id } },
                body,
            });
        }
        await sites.refresh();
    }

    async function remove() {
        if (selected === null) return;
        await api.DELETE('/sites/{id}', {
            params: { path: { id: selected.id } },
        });
        await sites.refresh();
    }
</script>

<svelte:head><title>Sites – EVCore</title></svelte:head>

<div class="heading">
    <h1>Sites</h1>
    {#if session.mayAt('sites.write', null)}
        <button class="button" type="button" onclick={() => edit(null)}>
            Add a site
        </button>
    {/if}
</div>

<DataTable
    name="Sites"
    columns={[
        'Site',
        'Address',
        'Coordinates',
        'Time zone',
        ...(session.may('sites.write') ? ['Changes'] : []),
    ]}
    listing={sites}
    key={(site) => site.id}
    empty="There are no sites yet."
>
    {#snippet row(site)}
        <th scope="row">{site.name}</th>
        <td data-label="Address">
            {site.address}, {site.postalCode}
            {site.city}, {site.country}
        </td>
        <td data-label="Coordinates">{site.latitude}, {site.longitude}</td>
        <td data-label="Time zone">{site.timeZone}</td>
        {#if session.may('sites.write')}
            <td>
                <div class="actions">
                    {#if session.mayAt('sites.write', site.id)}
                        <button
                            class="button quiet"
                            type="button"
                            aria-label="Edit {site.name}"
                            onclick={() => edit(site)}
                        >
                            Edit
                        </button>
                    {/if}
                    {#if session.mayAt('sites.write', null)}
                        <button
                            class="button quiet danger"
                            type="button"
                            aria-label="Delete {site.name}"
                            onclick={() => {
                                selected = site;
                                void removeDialog.show();
                            }}
                        >
                            Delete
                        </button>
                    {/if}
                </div>
            </td>
        {/if}
    {/snippet}
</DataTable>

<Dialog
    bind:this={dialog}
    title={selected ? `Edit ${selected.name}` : 'Add a site'}
    action="Save the site"
    run={save}
>
    <div class="field">
        <label for="name">Name</label>
        <!-- svelte-ignore a11y_autofocus -->
        <input
            id="name"
            bind:value={name}
            required
            autofocus
            maxlength="255"
            autocomplete="off"
        />
    </div>
    <div class="field">
        <label for="address">Address</label>
        <input id="address" bind:value={address} required maxlength="255" />
    </div>
    <div class="field">
        <label for="postal-code">Postal code (optional)</label>
        <input id="postal-code" bind:value={postalCode} maxlength="255" />
    </div>
    <div class="field">
        <label for="city">City</label>
        <input id="city" bind:value={city} required maxlength="255" />
    </div>
    <div class="field">
        <label for="country">Country, in three letters</label>
        <input
            id="country"
            bind:value={country}
            required
            pattern="[A-Za-z]{'{3}'}"
            maxlength="3"
            autocapitalize="characters"
            aria-describedby="country-hint"
        />
        <span class="hint" id="country-hint">
            Its code in ISO 3166-1 alpha-3, such as ESP.
        </span>
    </div>
    <div class="field">
        <label for="latitude">Latitude, from -90 to 90</label>
        <input
            id="latitude"
            type="number"
            bind:value={latitude}
            required
            min="-90"
            max="90"
            step="any"
        />
    </div>
    <div class="field">
        <label for="longitude">Longitude, from -180 to 180</label>
        <input
            id="longitude"
            type="number"
            bind:value={longitude}
            required
            min="-180"
            max="180"
            step="any"
        />
    </div>
    <div class="field">
        <label for="time-zone">Time zone</label>
        <input
            id="time-zone"
            bind:value={timeZone}
            required
            list="time-zones"
            autocomplete="off"
        />
        <datalist id="time-zones">
            {#each zones as zone (zone)}<option value={zone}></option>{/each}
        </datalist>
    </div>
</Dialog>

<Dialog
    bind:this={removeDialog}
    title="Delete {selected?.name ?? ''}?"
    action="Delete the site"
    danger
    run={remove}
>
    <p>Its stations stay, without a site.</p>
</Dialog>

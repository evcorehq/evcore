<script lang="ts">
    import { onMount } from 'svelte';
    import { goto } from '$app/navigation';
    import { resolve } from '$app/paths';
    import { page } from '$app/state';
    import {
        allSites,
        api,
        ApiError,
        dataOf,
        messageOf,
        type Charge,
        type Site,
        type Station,
    } from '#lib/api.ts';
    import {
        renewCertificate,
        reset,
        resetTypes,
        send,
        start,
        stop,
        unlock,
        type Command,
        type Target,
    } from '#lib/commands.ts';
    import ChargeTable from '#lib/components/ChargeTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import Password from '#lib/components/Password.svelte';
    import SecurityFields, {
        subjectIn,
    } from '#lib/components/SecurityFields.svelte';
    import SiteSelect from '#lib/components/SiteSelect.svelte';
    import { connector, moment, unknown, version } from '#lib/format.ts';
    import { Listing, live } from '#lib/listing.svelte.ts';
    import { session, type Permission } from '#lib/session.svelte.ts';

    const id = $derived(page.url.searchParams.get('id') ?? '');

    let station = $state.raw<Station | null>(null);
    let sites = $state.raw<Site[]>([]);
    let error = $state('');
    /** What the station answered to the last command. */
    let answer = $state('');
    let refused = $state(false);

    const siteName = $derived(
        sites.find((site) => site.id === station?.siteId)?.name ?? unknown,
    );
    const charges = new Listing<Charge>(async (pageToken) => {
        const found = dataOf(
            await api.GET('/sessions', {
                params: { query: { stationId: id, pageSize: 10, pageToken } },
            }),
        );
        return { items: found.sessions, nextPageToken: found.nextPageToken };
    });

    /** Whether this is connector 0 of OCPP 1.6: the whole station. */
    function isWhole({ evseId, connectorId }: Target): boolean {
        return evseId === null && connectorId === 0;
    }

    function nameOf(item: Target): string {
        return isWhole(item)
            ? 'Whole station'
            : `Connector ${connector(item.evseId, item.connectorId)}`;
    }

    /** Whether the user has a permission at the site of this station. */
    function mayHere(permission: Permission): boolean {
        return session.mayAt(permission, station?.siteId ?? null);
    }

    async function load() {
        try {
            station = dataOf(
                await api.GET('/stations/{id}', { params: { path: { id } } }),
            );
            error = '';
        } catch (failure) {
            error = messageOf(failure);
            if (failure instanceof ApiError && failure.status === 404) {
                station = null;
            }
        }
        if (session.may('sessions.read')) await charges.refresh();
    }

    onMount(() => {
        allSites().then(
            (found) => (sites = found),
            // The page is useful without the names of the sites.
            () => undefined,
        );
        return live(load);
    });

    /** Sends a command, and says what the station answered. */
    async function command(wanted: Command) {
        answer = `${wanted.action}: waiting for the station…`;
        refused = false;
        customAnswer = '';
        try {
            const { status } = await send(id, wanted);
            const text = typeof status === 'string' ? status : 'answered';
            refused = !['Accepted', 'Unlocked', 'Scheduled'].includes(text);
            answer = `${wanted.action}: ${text}`;
        } catch (failure) {
            refused = true;
            answer = `${wanted.action}: ${messageOf(failure)}`;
        }
        await load();
    }

    let resetDialog: Dialog;
    let resetType = $state('');
    let startDialog: Dialog;
    let target = $state.raw<Target | null>(null);
    let token = $state('');
    let siteDialog: Dialog;
    let siteId = $state<number | null>(null);
    let securityDialog: Dialog;
    let profile = $state(0);
    let serialNumber = $state('');
    let organization = $state('');
    let newPassword = $state(false);
    /** The new password, which the API tells only once. */
    let password = $state<{
        authorizationKey: string;
        basicAuthPassword: string;
    } | null>(null);
    let deleteDialog: Dialog;
    let customDialog: Dialog;
    let customAction = $state('');
    let customPayload = $state('{}');
    let customAnswer = $state('');

    async function moveToSite() {
        station = dataOf(
            await api.PUT('/stations/{id}/site', {
                params: { path: { id } },
                body: { siteId },
            }),
        );
    }

    /** Whether a station with this security profile has a password. */
    function hasPassword(number: number): boolean {
        return number === 1 || number === 2;
    }

    async function askForSecurity() {
        if (!station) return;
        profile = station.securityProfile;
        serialNumber = station.certificateSubject?.serialNumber ?? '';
        organization = station.certificateSubject?.organization ?? '';
        newPassword = !hasPassword(profile);
        await securityDialog.show();
    }

    async function secure() {
        const changed = dataOf(
            await api.PUT('/stations/{id}/security', {
                params: { path: { id } },
                body: {
                    securityProfile: profile,
                    // The API keeps the subject when there is none here.
                    certificateSubject: subjectIn(
                        profile,
                        serialNumber,
                        organization,
                    ),
                    newPassword: newPassword && hasPassword(profile),
                },
            }),
        );
        station = changed.station;
        password =
            changed.authorizationKey && changed.basicAuthPassword
                ? {
                      authorizationKey: changed.authorizationKey,
                      basicAuthPassword: changed.basicAuthPassword,
                  }
                : null;
    }

    async function remove() {
        await api.DELETE('/stations/{id}', { params: { path: { id } } });
        await goto(resolve('/'));
    }

    async function sendCustom() {
        let payload: unknown;
        try {
            payload = JSON.parse(customPayload);
        } catch {
            throw new Error('The payload is not valid JSON.');
        }
        const wanted = {
            action: customAction,
            payload: payload as Command['payload'],
        };
        customAnswer = JSON.stringify(await send(id, wanted), null, 4);
        answer = `${customAction}: answered`;
        refused = false;
    }
</script>

<svelte:head><title>{id || 'Station'} – EVCore</title></svelte:head>

<div class="heading">
    <h1>{id}</h1>
    {#if station}
        <div class="actions">
            {#if mayHere('stations.command')}<button
                    class="button quiet"
                    type="button"
                    onclick={() => {
                        if (station)
                            resetType = resetTypes(station)[0]?.[0] ?? '';
                        void resetDialog.show();
                    }}
                >
                    Reset
                </button>
                <button
                    class="button quiet"
                    type="button"
                    onclick={() => customDialog.show()}
                >
                    Send another command
                </button>{/if}
            {#if mayHere('stations.write') && session.may('sites.read')}
                <button
                    class="button quiet"
                    type="button"
                    onclick={() => {
                        siteId = station?.siteId ?? null;
                        void siteDialog.show();
                    }}
                >
                    Change the site
                </button>{/if}
            {#if mayHere('stations.secure')}
                <button
                    class="button quiet"
                    type="button"
                    onclick={askForSecurity}
                >
                    Change the security
                </button>{/if}
            {#if station.certificateSubject && mayHere('stations.command')}
                <button
                    class="button quiet"
                    type="button"
                    onclick={() => command(renewCertificate())}
                >
                    {station.certificateExpiresAt
                        ? 'Renew the certificate'
                        : 'Ask for a certificate'}
                </button>
            {/if}
            {#if mayHere('stations.write')}
                <button
                    class="button quiet danger"
                    type="button"
                    onclick={() => deleteDialog.show()}
                >
                    Delete
                </button>{/if}
        </div>
    {/if}
</div>

<p class="problem" role="alert">{error}</p>
<p role="status" class={{ problem: refused }}>{answer}</p>
{#if customAnswer}
    <pre><code>{customAnswer}</code></pre>
{/if}

{#if password}
    <Password {...password} />
    <button
        class="button quiet"
        type="button"
        onclick={() => (password = null)}
    >
        Done
    </button>
{/if}

{#if station}
    <dl>
        <div>
            <dt>Connection</dt>
            <dd>
                {station.connected
                    ? 'Online'
                    : station.protocol === null
                      ? 'Never connected'
                      : 'Offline'}
            </dd>
        </div>
        <div>
            <dt>OCPP</dt>
            <dd>{version(station.protocol)}</dd>
        </div>
        <div>
            <dt>Site</dt>
            <dd>{siteName}</dd>
        </div>
        <div>
            <dt>Security profile</dt>
            <dd>{station.securityProfile}</dd>
        </div>
        {#if station.certificateSubject}
            <div>
                <dt>Certificate</dt>
                <dd>
                    {station.certificateSubject.serialNumber},
                    {station.certificateSubject.organization}
                </dd>
            </div>
            <div>
                <dt>Certificate ends</dt>
                <dd>{moment(station.certificateExpiresAt)}</dd>
            </div>
        {/if}
        <div>
            <dt>Vendor and model</dt>
            <dd>
                {station.boot
                    ? `${station.boot.vendor} ${station.boot.model}`
                    : unknown}
            </dd>
        </div>
        <div>
            <dt>Serial number</dt>
            <dd>{station.boot?.serialNumber ?? unknown}</dd>
        </div>
        <div>
            <dt>Firmware</dt>
            <dd>{station.boot?.firmware ?? unknown}</dd>
        </div>
    </dl>

    <h2>Connectors</h2>
    {#if station.connectors.length === 0}
        <p>The station did not report a connector yet.</p>
    {:else}
        <ul class="connectors">
            {#each station.connectors as item (connector(item.evseId, item.connectorId))}
                <li aria-label={nameOf(item)}>
                    <div>
                        <strong>{nameOf(item)}: {item.status}</strong>
                        <div class="hint">
                            reported {moment(item.reportedAt)}
                        </div>
                    </div>
                    {#if mayHere('charging.control') && !isWhole(item)}
                        <div class="actions">
                            <button
                                class="button quiet"
                                type="button"
                                onclick={() => {
                                    target = item;
                                    void startDialog.show();
                                }}
                            >
                                Start a charge
                            </button>
                            <button
                                class="button quiet"
                                type="button"
                                onclick={() => command(unlock(item))}
                            >
                                Unlock
                            </button>
                        </div>
                    {/if}
                </li>
            {/each}
        </ul>
    {/if}
{/if}

{#if session.may('sessions.read')}
    <h2>Sessions</h2>
    <ChargeTable
        {charges}
        onstop={(charge) => command(stop(charge))}
        withStation={false}
    />
{/if}

<Dialog
    bind:this={resetDialog}
    title="Reset {id}"
    action="Reset the station"
    run={() => command(reset(resetType))}
>
    <fieldset>
        <legend>How</legend>
        {#each station ? resetTypes(station) : [] as [type, text] (type)}
            <label class="check">
                <input
                    type="radio"
                    name="reset"
                    value={type}
                    bind:group={resetType}
                />
                {text}
            </label>
        {/each}
    </fieldset>
</Dialog>

<Dialog
    bind:this={startDialog}
    title="Start a charge"
    action="Start the charge"
    run={async () => {
        if (target) await command(start(target, token));
    }}
>
    <div class="field">
        <label for="start-token">Token</label>
        <!-- svelte-ignore a11y_autofocus -->
        <input
            id="start-token"
            bind:value={token}
            required
            autofocus
            maxlength="36"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="start-token-hint"
        />
        <span class="hint" id="start-token-hint">
            The ID of a token that may charge.
        </span>
    </div>
</Dialog>

<Dialog
    bind:this={siteDialog}
    title="Change the site of {id}"
    action="Save the site"
    run={moveToSite}
>
    <div class="field">
        <label for="site">Site</label>
        <SiteSelect id="site" {sites} bind:siteId />
    </div>
</Dialog>

<Dialog
    bind:this={securityDialog}
    title="Change the security of {id}"
    action="Save the security"
    run={secure}
>
    <SecurityFields bind:profile bind:serialNumber bind:organization />
    {#if hasPassword(profile)}
        <label class="check">
            <input type="checkbox" bind:checked={newPassword} />
            Make a new password
        </label>
    {/if}
    <p class="hint">
        This counts from the next connection on. Change the station too: until
        both agree, it cannot connect.
    </p>
</Dialog>

<Dialog
    bind:this={customDialog}
    title="Send a command to {id}"
    action="Send the command"
    run={sendCustom}
>
    <div class="field">
        <label for="action">Operation</label>
        <!-- svelte-ignore a11y_autofocus -->
        <input
            id="action"
            bind:value={customAction}
            required
            autofocus
            pattern="[A-Za-z]+"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="action-hint"
        />
        <span class="hint" id="action-hint">
            Its name in OCPP 2.1, such as TriggerMessage, for a station of every
            version.
        </span>
    </div>
    <div class="field">
        <label for="payload">Payload, as JSON</label>
        <textarea
            id="payload"
            bind:value={customPayload}
            required
            rows="6"
            spellcheck="false"></textarea>
    </div>
</Dialog>

<Dialog
    bind:this={deleteDialog}
    title="Delete {id}?"
    action="Delete the station"
    danger
    run={remove}
>
    <p>
        The station disconnects and may not connect again. The engine removes
        the personal data of its past transactions. You cannot undo this.
    </p>
</Dialog>

<style>
    dl {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(12rem, 1fr));
        gap: 1rem;
        margin: 0;
    }

    dt {
        color: var(--quiet);
    }

    dd {
        margin: 0;
        overflow-wrap: anywhere;
    }

    .connectors {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .connectors li {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: 0.5rem 1rem;
        padding-block: 0.75rem;
        border-block-end: 1px solid var(--line);
    }

    [role]:empty {
        display: none;
    }
</style>

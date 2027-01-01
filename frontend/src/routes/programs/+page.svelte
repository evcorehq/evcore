<script lang="ts">
    import { onMount } from 'svelte';
    import {
        allRoles,
        api,
        dataOf,
        type Program,
        type Role,
    } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import Password from '#lib/components/Password.svelte';
    import { fromInput, known, moment, namePattern } from '#lib/format.ts';
    import { Listing } from '#lib/listing.svelte.ts';
    import { session } from '#lib/session.svelte.ts';

    const programs = new Listing<Program>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/programs', { params: { query: { pageToken } } }),
        );
        return { items: page.programs, nextPageToken: page.nextPageToken };
    });

    let roles = $state.raw<Role[]>([]);

    onMount(() => {
        void programs.refresh();
        allRoles().then(
            (found) => (roles = found),
            // The list of the programs then shows the error too.
            () => undefined,
        );
    });

    let dialog: Dialog;
    let removeDialog: Dialog;
    let selected = $state.raw<Program | null>(null);
    let name = $state('');
    let expires = $state('');
    let chosen = $state<string[]>([]);
    /** A new token, which the API tells only once. */
    let secret = $state.raw<{ name: string; token: string } | null>(null);

    /** Whether the user may do all that the program may. */
    function covered(program: Program): boolean {
        return roles
            .filter(({ name }) => program.roles.includes(name))
            .every((role) => session.covers(role));
    }

    async function add() {
        name = expires = '';
        chosen = [];
        await dialog.show();
    }

    async function save() {
        const added = dataOf(
            await api.POST('/programs', {
                body: { name, roles: chosen, expiresAt: fromInput(expires) },
            }),
        );
        secret = { name: added.program.name, token: added.token };
        await programs.refresh();
    }

    async function remove() {
        if (selected === null) return;
        await api.DELETE('/programs/{id}', {
            params: { path: { id: selected.id } },
        });
        await programs.refresh();
    }
</script>

<svelte:head><title>Programs – EVCore</title></svelte:head>

<div class="heading">
    <h1>Programs</h1>
    {#if session.may('users.write')}
        <button class="button" type="button" onclick={add}>
            Add a program
        </button>
    {/if}
</div>

<p>Each program that calls the API of EVCore has a token of its own.</p>

<div role="status">
    {#if secret}
        <Password password={secret.token}>
            Put this token in {secret.name}, which sends it in the header
            <code>Authorization: Bearer</code>.
        </Password>
        <button
            class="button quiet"
            type="button"
            onclick={() => (secret = null)}
        >
            Done
        </button>
    {/if}
</div>

<DataTable
    name="Programs"
    columns={[
        'Program',
        'Roles',
        'Added',
        'Expires',
        ...(session.may('users.write') ? ['Changes'] : []),
    ]}
    listing={programs}
    key={(program) => program.id}
    empty="No other program calls the API yet."
>
    {#snippet row(program)}
        <th scope="row">{program.name}</th>
        <td data-label="Roles">{known(program.roles.join(', '))}</td>
        <td data-label="Added">{moment(program.createdAt)}</td>
        <td data-label="Expires">
            {program.expiresAt === null ? 'Never' : moment(program.expiresAt)}
        </td>
        {#if session.may('users.write')}
            <td>
                {#if covered(program)}
                    <button
                        class="button quiet danger"
                        type="button"
                        aria-label="Delete {program.name}"
                        onclick={() => {
                            selected = program;
                            void removeDialog.show();
                        }}
                    >
                        Delete
                    </button>
                {:else}
                    <span class="hint">May do more than you</span>
                {/if}
            </td>
        {/if}
    {/snippet}
</DataTable>

<Dialog
    bind:this={dialog}
    title="Add a program"
    action="Save the program"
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
            pattern={namePattern}
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="name-hint"
        />
        <span class="hint" id="name-hint">
            Letters a to z, digits, and . _ @ + -. The audit log shows it.
        </span>
    </div>
    <fieldset>
        <legend>Roles</legend>
        {#each roles as role (role.name)}
            <label class="check">
                <input
                    type="checkbox"
                    value={role.name}
                    bind:group={chosen}
                    disabled={!session.covers(role)}
                />
                <span>
                    {role.name}
                    <span class="hint">{role.description}</span>
                </span>
            </label>
        {/each}
    </fieldset>
    <div class="field">
        <label for="expires">Expires (optional)</label>
        <input id="expires" type="datetime-local" bind:value={expires} />
    </div>
</Dialog>

<Dialog
    bind:this={removeDialog}
    title="Delete {selected?.name ?? ''}?"
    action="Delete the program"
    danger
    run={remove}
>
    <p>Its token stops working at once. The audit log keeps its changes.</p>
</Dialog>

<style>
    [role='status']:not(:empty) {
        margin-block-end: 1rem;
    }
</style>

<script lang="ts">
    import { onMount } from 'svelte';
    import { allRoles, allSites, api, type Role, type Site } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import { known } from '#lib/format.ts';
    import { Listing } from '#lib/listing.svelte.ts';
    import {
        permissions,
        permissionWords,
        sitePermissions,
    } from '#lib/permissions.ts';
    import { session, type Permission } from '#lib/session.svelte.ts';

    const roles = new Listing<Role>(async () => ({
        items: await allRoles(),
        nextPageToken: '',
    }));

    let sites = $state.raw<Site[]>([]);

    onMount(() => {
        void roles.refresh();
        allSites().then(
            (found) => (sites = found),
            // The page is useful without the names of the sites.
            () => undefined,
        );
    });

    function siteName(id: number): string {
        return (
            sites.find((site) => site.id === id)?.name ?? `Site ${String(id)}`
        );
    }

    let dialog: Dialog;
    let removeDialog: Dialog;
    /** The role in the dialog. Null for a new one. */
    let selected = $state.raw<Role | null>(null);
    let name = $state('');
    let description = $state('');
    let chosen = $state<Permission[]>([]);
    let everySite = $state(true);
    let chosenSites = $state<number[]>([]);

    async function edit(role: Role | null) {
        selected = role;
        name = role?.name ?? '';
        description = role?.description ?? '';
        chosen = [...(role?.permissions ?? [])];
        everySite = role?.everySite ?? session.mayAt('roles.write', null);
        chosenSites = [...(role?.sites ?? [])];
        await dialog.show();
    }

    /** Whether the user may change a role. The API checks it again. */
    function mayChange(role: Role): boolean {
        return !role.builtIn && session.covers(role);
    }

    /** Whether the user may give a permission where the role counts. */
    function mayGive(permission: Permission): boolean {
        if (everySite) return session.mayAt(permission, null);
        return (
            sitePermissions.includes(permission) &&
            session.may(permission) &&
            chosenSites.every((siteId) => session.mayAt(permission, siteId))
        );
    }

    /** Drops what the role cannot have after a change of the sites. */
    function dropPermissions() {
        chosen = chosen.filter(mayGive);
    }

    async function save() {
        // The API would replace the other role.
        if (
            selected === null &&
            (await allRoles()).some((role) => role.name === name)
        ) {
            throw new Error('There is a role with this name already.');
        }
        await api.PUT('/roles/{name}', {
            params: { path: { name } },
            body: {
                description,
                permissions: chosen,
                everySite,
                sites: everySite ? [] : chosenSites,
            },
        });
        await roles.refresh();
    }

    async function remove() {
        if (selected === null) return;
        await api.DELETE('/roles/{name}', {
            params: { path: { name: selected.name } },
        });
        await roles.refresh();
    }
</script>

<svelte:head><title>Roles – EVCore</title></svelte:head>

<div class="heading">
    <h1>Roles</h1>
    {#if session.may('roles.write')}
        <button class="button" type="button" onclick={() => edit(null)}>
            Add a role
        </button>
    {/if}
</div>
<p class="hint">
    A user may do what any of their roles allows. A change counts at once. The
    sign-in provider gives the roles to the users, so add a role with the same
    name there.
</p>

<DataTable
    name="Roles"
    columns={[
        'Role',
        'Description',
        'Permissions',
        'Sites',
        ...(session.may('roles.write') ? ['Changes'] : []),
    ]}
    listing={roles}
    key={(role) => role.name}
    empty="There are no roles."
>
    {#snippet row(role)}
        <th scope="row">{role.name}</th>
        <td data-label="Description">{role.description}</td>
        <td data-label="Permissions">
            {#if role.permissions.length === permissions.length}
                All
            {:else if role.permissions.length === 0}
                None
            {:else}
                <ul>
                    {#each role.permissions as permission (permission)}
                        <li>{permissionWords[permission]}</li>
                    {/each}
                </ul>
            {/if}
        </td>
        <td data-label="Sites">
            {role.everySite
                ? 'Every site'
                : known(role.sites.map(siteName).join(', '))}
        </td>
        {#if session.may('roles.write')}
            <td>
                {#if role.builtIn}
                    <span class="hint">Built in</span>
                {:else if mayChange(role)}
                    <div class="actions">
                        <button
                            class="button quiet"
                            type="button"
                            aria-label="Edit {role.name}"
                            onclick={() => edit(role)}
                        >
                            Edit
                        </button>
                        <button
                            class="button quiet danger"
                            type="button"
                            aria-label="Delete {role.name}"
                            onclick={() => {
                                selected = role;
                                void removeDialog.show();
                            }}
                        >
                            Delete
                        </button>
                    </div>
                {:else}
                    <span class="hint">Allows more than you may do</span>
                {/if}
            </td>
        {/if}
    {/snippet}
</DataTable>

<Dialog
    bind:this={dialog}
    title={selected ? `Edit ${selected.name}` : 'Add a role'}
    action="Save the role"
    run={save}
>
    {#if selected === null}
        <div class="field">
            <label for="name">Name</label>
            <!-- svelte-ignore a11y_autofocus -->
            <input
                id="name"
                bind:value={name}
                required
                autofocus
                pattern="[a-z][a-z0-9\-]{'{1,39}'}"
                autocomplete="off"
                autocapitalize="none"
                spellcheck="false"
                aria-describedby="name-hint"
            />
            <span class="hint" id="name-hint">
                2 to 40 small letters, digits and hyphens, such as night-shift.
            </span>
        </div>
    {/if}
    <div class="field">
        <label for="description">Description (optional)</label>
        <input
            id="description"
            bind:value={description}
            maxlength="255"
            autocomplete="off"
        />
    </div>
    <fieldset>
        <legend>Where the role counts</legend>
        <label class="check">
            <input
                type="radio"
                name="scope"
                value={true}
                bind:group={everySite}
                onchange={dropPermissions}
            />
            Every site, also a new one
        </label>
        <label class="check">
            <input
                type="radio"
                name="scope"
                value={false}
                bind:group={everySite}
                onchange={dropPermissions}
            />
            Some sites only
        </label>
        {#if !everySite}
            <div class="sites" role="group" aria-label="Sites">
                {#each sites as site (site.id)}
                    <label class="check">
                        <input
                            type="checkbox"
                            value={site.id}
                            bind:group={chosenSites}
                            onchange={dropPermissions}
                        />
                        {site.name}
                    </label>
                {:else}
                    <p>There is no site that you may see.</p>
                {/each}
            </div>
        {/if}
    </fieldset>
    <fieldset aria-describedby="permissions-hint">
        <legend>Permissions</legend>
        <span class="hint" id="permissions-hint">
            Who may change something may also see it. You can only give what you
            may do yourself. Tokens, roles and the audit log need a role for
            every site.
        </span>
        {#each permissions as permission (permission)}
            <label class="check">
                <input
                    type="checkbox"
                    value={permission}
                    bind:group={chosen}
                    disabled={!mayGive(permission)}
                />
                {permissionWords[permission]}
            </label>
        {/each}
    </fieldset>
</Dialog>

<Dialog
    bind:this={removeDialog}
    title="Delete {selected?.name ?? ''}?"
    action="Delete the role"
    danger
    run={remove}
>
    <p>
        The users with this role lose what it allows. Remove it at the sign-in
        provider too. If not, they get the rights of a later role with the same
        name. Logins and programs can keep the old role until their login or
        token ends, so wait for that before you use the name again.
    </p>
</Dialog>

<style>
    .sites {
        max-height: 12rem;
        margin-inline-start: 1.75rem;
        overflow-y: auto;
    }

    ul {
        margin: 0;
        padding-inline-start: 1.25rem;
    }
</style>

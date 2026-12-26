<script lang="ts">
    import { onMount } from 'svelte';
    import {
        allRoles,
        api,
        dataOf,
        type Account,
        type AccountFields,
        type Role,
    } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import Password from '#lib/components/Password.svelte';
    import { known } from '#lib/format.ts';
    import { Listing } from '#lib/listing.svelte.ts';
    import { session } from '#lib/session.svelte.ts';

    let search = $state('');
    /** The search in use, which changes with the button only. */
    let filter = '';

    const users = new Listing<Account>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/users', {
                params: { query: { search: filter, pageToken } },
            }),
        );
        return { items: page.users, nextPageToken: page.nextPageToken };
    });

    let roles = $state.raw<Role[]>([]);

    onMount(() => {
        if (!session.user?.managesUsers) return;
        void users.refresh();
        allRoles().then(
            (found) => (roles = found),
            // The list of the users then shows the error too.
            () => undefined,
        );
    });

    let dialog: Dialog;
    let passwordDialog: Dialog;
    let removeDialog: Dialog;
    /** The user in the dialog. Null for a new one. */
    let selected = $state.raw<Account | null>(null);
    let name = $state('');
    let email = $state('');
    let firstName = $state('');
    let lastName = $state('');
    let enabled = $state(true);
    let chosen = $state<string[]>([]);
    /** A new password, which the API tells only once. */
    let secret = $state.raw<{ name: string; password: string } | null>(null);

    /** Whether the user may give a role. The API checks it again. */
    function mayGive(role: Role): boolean {
        return role.permissions.every((permission) => session.may(permission));
    }

    /** Returns why the user may not change an account, or nothing. */
    function obstacle(account: Account): string {
        if (account.name === session.user?.name) return 'This is you';
        if (account.keycloakAdmin) return 'Change it in Keycloak';
        const has = roles.filter(({ name }) => account.roles.includes(name));
        return has.every(mayGive) ? '' : 'May do more than you';
    }

    function fullName({ firstName, lastName }: Account): string {
        return known(`${firstName} ${lastName}`.trim());
    }

    async function edit(account: Account | null) {
        selected = account;
        name = account?.name ?? '';
        email = account?.email ?? '';
        firstName = account?.firstName ?? '';
        lastName = account?.lastName ?? '';
        enabled = account?.enabled ?? true;
        chosen = [...(account?.roles ?? [])];
        await dialog.show();
    }

    async function save() {
        const body: AccountFields = {
            email,
            firstName,
            lastName,
            enabled,
            roles: chosen,
        };
        if (selected === null) {
            const added = dataOf(
                await api.POST('/users', { body: { name, ...body } }),
            );
            secret = { name: added.user.name, password: added.password };
        } else {
            await api.PUT('/users/{id}', {
                params: { path: { id: selected.id } },
                body,
            });
        }
        await users.refresh();
    }

    async function newPassword() {
        if (selected === null) return;
        const { password } = dataOf(
            await api.POST('/users/{id}/password', {
                params: { path: { id: selected.id } },
            }),
        );
        secret = { name: selected.name, password };
    }

    async function remove() {
        if (selected === null) return;
        await api.DELETE('/users/{id}', {
            params: { path: { id: selected.id } },
        });
        await users.refresh();
    }

    async function find(event: SubmitEvent) {
        event.preventDefault();
        filter = search.trim();
        await users.restart();
    }
</script>

<svelte:head><title>Users – EVCore</title></svelte:head>

<div class="heading">
    <h1>Users</h1>
    {#if session.user?.managesUsers && session.may('users.write')}
        <button class="button" type="button" onclick={() => edit(null)}>
            Add a user
        </button>
    {/if}
</div>

{#if session.user?.managesUsers}
    <search>
        <form onsubmit={find}>
            <div class="field">
                <label for="search">Name or email address</label>
                <input
                    id="search"
                    type="search"
                    bind:value={search}
                    autocapitalize="none"
                    spellcheck="false"
                />
            </div>
            <button class="button quiet" type="submit">Filter</button>
        </form>
    </search>

    <div role="status">
        {#if secret}
            <Password password={secret.password}>
                Give this password to {secret.name}, who has to change it at the
                next sign-in.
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
        name="Users"
        columns={[
            'User',
            'Name',
            'Email',
            'Roles',
            'Status',
            ...(session.may('users.write') ? ['Changes'] : []),
        ]}
        listing={users}
        key={(account) => account.id}
        empty="There are no such users."
    >
        {#snippet row(account)}
            <th scope="row">{account.name}</th>
            <td data-label="Name">
                {fullName(account)}
            </td>
            <td data-label="Email">{known(account.email)}</td>
            <td data-label="Roles">{known(account.roles.join(', '))}</td>
            <td data-label="Status">
                {#if account.enabled}
                    Active
                {:else}
                    <strong class="problem">Disabled</strong>
                {/if}
            </td>
            {#if session.may('users.write')}
                <td>
                    {#if obstacle(account)}
                        <span class="hint">{obstacle(account)}</span>
                    {:else}
                        <div class="actions">
                            <button
                                class="button quiet"
                                type="button"
                                aria-label="Edit {account.name}"
                                onclick={() => edit(account)}
                            >
                                Edit
                            </button>
                            <button
                                class="button quiet"
                                type="button"
                                aria-label="New password for {account.name}"
                                onclick={() => {
                                    selected = account;
                                    void passwordDialog.show();
                                }}
                            >
                                New password
                            </button>
                            <button
                                class="button quiet danger"
                                type="button"
                                aria-label="Delete {account.name}"
                                onclick={() => {
                                    selected = account;
                                    void removeDialog.show();
                                }}
                            >
                                Delete
                            </button>
                        </div>
                    {/if}
                </td>
            {/if}
        {/snippet}
    </DataTable>
{:else}
    <p>
        Another provider signs the users in, so manage them there. EVCore finds
        the roles of a user in the claim <code>roles</code>.
    </p>
{/if}

<Dialog
    bind:this={dialog}
    title={selected ? `Edit ${selected.name}` : 'Add a user'}
    action="Save the user"
    run={save}
>
    {#if selected === null}
        <div class="field">
            <label for="name">User name</label>
            <!-- svelte-ignore a11y_autofocus -->
            <input
                id="name"
                bind:value={name}
                required
                autofocus
                maxlength="255"
                autocomplete="off"
                autocapitalize="none"
                spellcheck="false"
                aria-describedby="name-hint"
            />
            <span class="hint" id="name-hint">
                What the user signs in with. It cannot change.
            </span>
        </div>
    {/if}
    <div class="field">
        <label for="first-name">First name (optional)</label>
        <input
            id="first-name"
            bind:value={firstName}
            maxlength="255"
            autocomplete="off"
        />
    </div>
    <div class="field">
        <label for="last-name">Last name (optional)</label>
        <input
            id="last-name"
            bind:value={lastName}
            maxlength="255"
            autocomplete="off"
        />
    </div>
    <div class="field">
        <label for="email">Email (optional)</label>
        <input
            id="email"
            type="email"
            bind:value={email}
            maxlength="255"
            autocomplete="off"
        />
    </div>
    <fieldset>
        <legend>Roles</legend>
        {#each roles as role (role.name)}
            <label class="check">
                <input
                    type="checkbox"
                    value={role.name}
                    bind:group={chosen}
                    disabled={!mayGive(role)}
                />
                <span>
                    {role.name}
                    <span class="hint">{role.description}</span>
                </span>
            </label>
        {/each}
    </fieldset>
    <label class="check">
        <input type="checkbox" bind:checked={enabled} />
        Active: this user can sign in
    </label>
</Dialog>

<Dialog
    bind:this={passwordDialog}
    title="Make a new password for {selected?.name ?? ''}?"
    action="Make the password"
    run={newPassword}
>
    <p>The old one stops working, and the user is signed out everywhere.</p>
</Dialog>

<Dialog
    bind:this={removeDialog}
    title="Delete {selected?.name ?? ''}?"
    action="Delete the user"
    danger
    run={remove}
>
    <p>The user cannot sign in any more. The audit log keeps their changes.</p>
</Dialog>

<style>
    form {
        display: flex;
        flex-wrap: wrap;
        align-items: end;
        gap: 0.75rem 1rem;
        margin-block-end: 1rem;
    }

    .field {
        margin-block-end: 1rem;
    }

    form .field {
        margin: 0;
    }

    [role='status']:not(:empty) {
        margin-block-end: 1rem;
    }
</style>

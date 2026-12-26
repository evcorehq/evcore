<script lang="ts">
    import { onMount } from 'svelte';
    import {
        api,
        ApiError,
        dataOf,
        messageOf,
        type Token,
        type TokenFields,
    } from '#lib/api.ts';
    import DataTable from '#lib/components/DataTable.svelte';
    import Dialog from '#lib/components/Dialog.svelte';
    import { fromInput, known, moment, toInput } from '#lib/format.ts';
    import { Listing } from '#lib/listing.svelte.ts';
    import { session } from '#lib/session.svelte.ts';

    const tokens = new Listing<Token>(async (pageToken) => {
        const page = dataOf(
            await api.GET('/tokens', { params: { query: { pageToken } } }),
        );
        return { items: page.tokens, nextPageToken: page.nextPageToken };
    });

    onMount(() => {
        void tokens.refresh();
    });

    let dialog: Dialog;
    let removeDialog: Dialog;
    /** The token in the dialog. Null for a new one. */
    let selected = $state.raw<Token | null>(null);
    let id = $state('');
    let holder = $state('');
    let groupId = $state('');
    let expires = $state('');
    let blocked = $state(false);
    let problem = $state('');

    async function edit(token: Token | null) {
        selected = token;
        id = token?.id ?? '';
        holder = token?.holder ?? '';
        groupId = token?.groupId ?? '';
        expires = toInput(token?.expiresAt ?? null);
        blocked = token?.blocked ?? false;
        await dialog.show();
    }

    async function put(tokenId: string, body: TokenFields) {
        await api.PUT('/tokens/{id}', {
            params: { path: { id: tokenId } },
            body,
        });
        await tokens.refresh();
    }

    /** Whether the CSMS has a token with this ID. */
    async function exists(tokenId: string): Promise<boolean> {
        try {
            await api.GET('/tokens/{id}', {
                params: { path: { id: tokenId } },
            });
            return true;
        } catch (error) {
            if (error instanceof ApiError && error.status === 404) return false;
            throw error;
        }
    }

    async function save() {
        // The API would replace the other token.
        if (selected === null && (await exists(id))) {
            throw new Error('There is a token with this ID already.');
        }
        // Keep the seconds of an expiry that the user did not change.
        const unchanged = expires === toInput(selected?.expiresAt ?? null);
        await put(id, {
            holder,
            groupId,
            blocked,
            expiresAt: unchanged
                ? (selected?.expiresAt ?? null)
                : fromInput(expires),
        });
    }

    async function block(token: Token) {
        const { holder, groupId, expiresAt } = token;
        problem = '';
        try {
            await put(token.id, {
                holder,
                groupId,
                expiresAt,
                blocked: !token.blocked,
            });
        } catch (error) {
            problem = messageOf(error);
        }
    }

    async function remove() {
        if (selected === null) return;
        await api.DELETE('/tokens/{id}', {
            params: { path: { id: selected.id } },
        });
        await tokens.refresh();
    }
</script>

<svelte:head><title>Tokens – EVCore</title></svelte:head>

<div class="heading">
    <h1>Tokens</h1>
    {#if session.may('tokens.write')}
        <button class="button" type="button" onclick={() => edit(null)}>
            Add a token
        </button>
    {/if}
</div>

<p class="problem" role="alert">{problem}</p>

<DataTable
    name="Tokens"
    columns={[
        'Token',
        'Holder',
        'Group',
        'Status',
        'Expires',
        ...(session.may('tokens.write') ? ['Changes'] : []),
    ]}
    listing={tokens}
    key={(token) => token.id}
    empty="There are no tokens yet, so no driver can charge."
>
    {#snippet row(token)}
        <th scope="row">{token.id}</th>
        <td data-label="Holder">{known(token.holder)}</td>
        <td data-label="Group">{known(token.groupId)}</td>
        <td data-label="Status">
            {#if token.status === 'Accepted'}
                Accepted
            {:else}
                <strong class="problem">{token.status}</strong>
            {/if}
        </td>
        <td data-label="Expires">
            {token.expiresAt === null ? 'Never' : moment(token.expiresAt)}
        </td>
        {#if session.may('tokens.write')}
            <td>
                <div class="actions">
                    <button
                        class="button quiet"
                        type="button"
                        aria-label="Edit {token.id}"
                        onclick={() => edit(token)}
                    >
                        Edit
                    </button>
                    <button
                        class="button quiet"
                        type="button"
                        aria-label="{token.blocked ? 'Unblock' : 'Block'}
                            {token.id}"
                        onclick={() => block(token)}
                    >
                        {token.blocked ? 'Unblock' : 'Block'}
                    </button>
                    <button
                        class="button quiet danger"
                        type="button"
                        aria-label="Delete {token.id}"
                        onclick={() => {
                            selected = token;
                            void removeDialog.show();
                        }}
                    >
                        Delete
                    </button>
                </div>
            </td>
        {/if}
    {/snippet}
</DataTable>

<Dialog
    bind:this={dialog}
    title={selected ? `Edit ${selected.id}` : 'Add a token'}
    action="Save the token"
    run={save}
>
    {#if selected === null}
        <div class="field">
            <label for="token-id">Token ID</label>
            <!-- svelte-ignore a11y_autofocus -->
            <input
                id="token-id"
                bind:value={id}
                required
                autofocus
                maxlength="255"
                pattern="[ -~]+"
                autocomplete="off"
                autocapitalize="none"
                spellcheck="false"
                aria-describedby="token-id-hint"
            />
            <span class="hint" id="token-id-hint">
                What the card or the app sends to the station. OCPP 1.6 takes 20
                characters, and OCPP 2.0.1 takes 36.
            </span>
        </div>
    {/if}
    <div class="field">
        <label for="holder">Holder (optional)</label>
        <input id="holder" bind:value={holder} autocomplete="off" />
    </div>
    <div class="field">
        <label for="group">Group (optional)</label>
        <input
            id="group"
            bind:value={groupId}
            maxlength="255"
            pattern="[ -~]*"
            autocomplete="off"
            aria-describedby="group-hint"
        />
        <span class="hint" id="group-hint">
            The tokens of a group can stop the charges of each other.
        </span>
    </div>
    <div class="field">
        <label for="expires">Expires (optional)</label>
        <input id="expires" type="datetime-local" bind:value={expires} />
    </div>
    <label class="check">
        <input type="checkbox" bind:checked={blocked} />
        Blocked: this token may not charge
    </label>
</Dialog>

<Dialog
    bind:this={removeDialog}
    title="Delete {selected?.id ?? ''}?"
    action="Delete the token"
    danger
    run={remove}
>
    <p>The token may not charge any more. Its sessions stay.</p>
</Dialog>

<style>
    p.problem:empty {
        display: none;
    }
</style>

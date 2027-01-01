<script lang="ts">
    import { Refusal, session } from '#lib/session.svelte.ts';

    interface Props {
        /** The user who changes their password. Empty to sign in. */
        user?: string;
        /** Runs when the password opened the door. */
        done?: () => void;
    }

    const { user = '', done }: Props = $props();
    const id = $props.id();
    const changing = $derived(user !== '');

    let name = $state('');
    let password = $state('');
    let newPassword = $state('');
    /** Whether the CSMS asked for a new password. */
    let asked = $state(false);
    let visible = $state(false);
    let busy = $state(false);
    let error = $state('');

    const choosing = $derived(changing || asked);
    const type = $derived(visible ? 'text' : 'password');

    async function submit(event: SubmitEvent) {
        event.preventDefault();
        if (busy) return;
        busy = true;
        error = '';
        try {
            await session.signIn({
                name: changing ? user : name,
                password,
                newPassword: choosing ? newPassword : '',
            });
            password = newPassword = '';
            done?.();
        } catch (failure) {
            if (failure instanceof Refusal) asked = failure.choosePassword;
            error =
                failure instanceof Error ? failure.message : String(failure);
        } finally {
            busy = false;
        }
    }
</script>

<form onsubmit={submit}>
    {#if changing}
        <!-- A password manager needs to know whose password it is. -->
        <input hidden value={user} autocomplete="username" readonly />
    {:else}
        <div class="field">
            <label for="{id}-name">User name</label>
            <input
                id="{id}-name"
                bind:value={name}
                required
                maxlength="255"
                autocomplete="username"
                autocapitalize="none"
                spellcheck="false"
            />
        </div>
    {/if}
    <div class="field">
        <label for="{id}-password">
            {choosing ? 'Current password' : 'Password'}
        </label>
        <input
            id="{id}-password"
            {type}
            bind:value={password}
            required
            autocomplete="current-password"
            autocapitalize="none"
            spellcheck="false"
        />
    </div>
    {#if choosing}
        <div class="field">
            <label for="{id}-new">New password</label>
            <input
                id="{id}-new"
                {type}
                bind:value={newPassword}
                required
                minlength="12"
                maxlength="128"
                autocomplete="new-password"
                autocapitalize="none"
                spellcheck="false"
                aria-describedby="{id}-hint"
            />
            <span class="hint" id="{id}-hint">
                At least 12 characters. It signs you out in your other browsers.
            </span>
        </div>
    {/if}
    <label class="check">
        <input type="checkbox" bind:checked={visible} />
        Show the {choosing ? 'passwords' : 'password'}
    </label>
    <p class="problem" role="alert">{error}</p>
    <button class="button" type="submit" disabled={busy}>
        {changing ? 'Change the password' : 'Sign in'}
    </button>
</form>

<style>
    form {
        max-width: 24rem;
    }

    .problem:empty {
        display: none;
    }
</style>

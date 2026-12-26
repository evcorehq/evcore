<script lang="ts">
    import { onMount } from 'svelte';
    import {
        currentUser,
        signOut,
        type Role,
        type User,
    } from '#lib/session.ts';

    const roles: Record<Role, string> = {
        admin: 'You are an admin.',
        operator: 'You are an operator.',
        viewer: 'You are a viewer.',
        '': 'You have no role yet. Ask an admin for one.',
    };

    let view = $state<'loading' | 'signedOut' | 'signedIn' | 'failed'>(
        'loading',
    );
    let user = $state<User | null>(null);

    onMount(async () => {
        try {
            user = await currentUser();
            view = user ? 'signedIn' : 'signedOut';
        } catch {
            view = 'failed';
        }
    });

    async function leave() {
        try {
            await signOut();
        } catch {
            view = 'failed';
        }
    }
</script>

<svelte:head>
    <title>EVCore</title>
    <meta
        name="description"
        content="EVCore, the Charging Station Management System"
    />
</svelte:head>

<main>
    <h1>EVCore</h1>
    <div aria-live="polite">
        {#if view === 'signedOut'}
            <p>Sign in to manage your charging stations.</p>
            <p>
                <a class="button" href="/auth/csms/sign-in" rel="external">
                    Sign in
                </a>
            </p>
        {:else if view === 'signedIn' && user}
            <p>Signed in as <strong>{user.name}</strong>. {roles[user.role]}</p>
            {#if user.usersPage}
                <p>
                    <a href={user.usersPage} rel="external">Manage the users</a>
                </p>
            {/if}
            <p>
                This site has no screens yet. Until it does, manage the tokens
                in a terminal on the host:
            </p>
            <pre><code>sudo evcore-csms help</code></pre>
            <button class="button" type="button" onclick={leave}>
                Sign out
            </button>
        {:else if view === 'failed'}
            <p>EVCore does not answer. Load this page again in a minute.</p>
        {/if}
    </div>
    <noscript><p>This site needs JavaScript.</p></noscript>
</main>

<style>
    main {
        max-width: 40rem;
        margin-inline: auto;
        padding: 4rem 1.5rem;
    }

    pre {
        overflow-x: auto;
        padding: 0.75rem 1rem;
        border-radius: 0.375rem;
        background-color: var(--code);
    }
</style>

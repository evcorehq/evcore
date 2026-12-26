<script lang="ts">
    import '../app.css';
    import { onMount } from 'svelte';
    import { resolve } from '$app/paths';
    import { page } from '$app/state';
    import { session } from '#lib/session.svelte.ts';
    import type { LayoutProps } from './$types';

    const { children }: LayoutProps = $props();

    const pages = [
        { path: '/', name: 'Stations' },
        { path: '/sessions', name: 'Sessions' },
        { path: '/tokens', name: 'Tokens' },
        { path: '/sites', name: 'Sites' },
        { path: '/audit', name: 'Audit log' },
    ] as const;

    /** Whether the user may see the page. Else, the layout says why not. */
    const welcome = $derived(
        session.view === 'signedIn' && Boolean(session.user?.role),
    );

    onMount(() => session.load());
</script>

<svelte:head>
    {#if !welcome}<title>EVCore</title>{/if}
    <meta
        name="description"
        content="EVCore, the Charging Station Management System"
    />
</svelte:head>

{#if session.view === 'signedIn' && session.user}
    <header>
        <a class="skip" href="#content">Skip to the content</a>
        <strong>EVCore</strong>
        {#if session.user.role}
            <nav aria-label="Pages">
                <ul>
                    {#each pages as { path, name } (path)}
                        <li>
                            <a
                                href={resolve(path)}
                                aria-current={page.route.id === path
                                    ? 'page'
                                    : undefined}
                            >
                                {name}
                            </a>
                        </li>
                    {/each}
                </ul>
            </nav>
        {/if}
        <div class="user">
            <span>
                {session.user.name}
                {#if session.user.role}({session.user.role}){/if}
            </span>
            {#if session.user.usersPage}
                <a href={session.user.usersPage} rel="external">
                    Manage the users
                </a>
            {/if}
            <button
                class="button quiet"
                type="button"
                onclick={() => session.signOut()}
            >
                Sign out
            </button>
        </div>
    </header>
{/if}

<main id="content" tabindex="-1">
    {#if welcome}
        {@render children()}
    {:else}
        <h1>EVCore</h1>
        <div aria-live="polite">
            {#if session.view === 'signedOut'}
                <p>Sign in to manage your charging stations.</p>
                <p>
                    <a class="button" href="/auth/csms/sign-in" rel="external">
                        Sign in
                    </a>
                </p>
            {:else if session.view === 'signedIn'}
                <p>You have no role yet. Ask an admin for one.</p>
            {:else if session.view === 'failed'}
                <p>EVCore does not answer. Load this page again in a minute.</p>
            {/if}
        </div>
        <noscript><p>This site needs JavaScript.</p></noscript>
    {/if}
</main>

<style>
    header {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem 1.5rem;
        padding: 0.5rem 1.5rem;
        border-block-end: 1px solid var(--line);
    }

    .skip:not(:focus) {
        position: absolute;
        clip-path: inset(50%);
    }

    ul {
        display: flex;
        flex-wrap: wrap;
        gap: 0.25rem;
        margin: 0;
        padding: 0;
        list-style: none;
    }

    nav a {
        display: block;
        padding: 0.625rem 0.75rem;
        border-block-end: 3px solid transparent;
        color: var(--text);
        text-decoration: none;
    }

    nav a:hover {
        text-decoration: underline;
    }

    nav a[aria-current] {
        border-color: var(--accent);
        font-weight: 600;
    }

    .user {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem 1rem;
        margin-inline-start: auto;
    }

    main {
        max-width: 75rem;
        margin-inline: auto;
        padding: 2rem 1.5rem;
    }

    main:focus {
        outline: none;
    }
</style>

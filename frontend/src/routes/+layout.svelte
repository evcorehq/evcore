<script lang="ts">
    import '../app.css';
    import { onMount } from 'svelte';
    import { resolve } from '$app/paths';
    import { page } from '$app/state';
    import PasswordForm from '#lib/components/PasswordForm.svelte';
    import { session } from '#lib/session.svelte.ts';
    import type { LayoutProps } from './$types';

    const { children }: LayoutProps = $props();

    const pages = [
        { path: '/', name: 'Stations', needs: 'stations.read' },
        { path: '/sessions', name: 'Sessions', needs: 'sessions.read' },
        { path: '/tokens', name: 'Tokens', needs: 'tokens.read' },
        { path: '/sites', name: 'Sites', needs: 'sites.read' },
        { path: '/audit', name: 'Audit log', needs: 'audit.read' },
        { path: '/users', name: 'Users', needs: 'users.read' },
        { path: '/programs', name: 'Programs', needs: 'users.read' },
        { path: '/roles', name: 'Roles', needs: 'users.read' },
    ] as const;

    const allowed = $derived(pages.filter(({ needs }) => session.may(needs)));

    /** Whether the user may see the page. Else, the layout says why not. */
    const welcome = $derived(
        page.route.id === '/station'
            ? session.may('stations.read')
            : allowed.some(({ path }) => path === page.route.id) ||
                  // Everybody has a password. An address that does not exist
                  // has its own message.
                  (session.view === 'signedIn' &&
                      (page.route.id === '/password' ||
                          page.route.id === null)),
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
        {#if allowed.length > 0}
            <nav aria-label="Pages">
                <ul>
                    {#each allowed as { path, name } (path)}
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
            <span>{session.user.name}</span>
            {#if session.managesUsers}
                <a
                    href={resolve('/password')}
                    aria-current={page.route.id === '/password'
                        ? 'page'
                        : undefined}
                >
                    Change password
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
                {#if !session.managesUsers}
                    <p>
                        <a
                            class="button"
                            href="/auth/csms/sign-in"
                            rel="external"
                        >
                            Sign in
                        </a>
                    </p>
                {/if}
            {:else if session.view === 'signedIn' && allowed.length > 0}
                <p>You may not see this page. Choose another one above.</p>
            {:else if session.view === 'signedIn'}
                <p>You have no role yet. Ask an admin for one.</p>
            {:else if session.view === 'failed'}
                <p>EVCore does not answer. Load this page again in a minute.</p>
            {/if}
        </div>
        {#if session.view === 'signedOut' && session.managesUsers}
            <PasswordForm />
        {/if}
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

<script lang="ts">
    import { asset } from '$app/paths';
    import { menus, repository } from '#lib/links.ts';
    import To from './To.svelte';
</script>

<header>
    <div class="row">
        <To class="brand" href="/">
            <img src={asset('favicon.svg')} alt="" width="26" height="26" />
            EVcore
        </To>

        <nav class="wide" aria-label="Main">
            <ul>
                {#each menus as { name, id, groups, feature } (id)}
                    <li>
                        <button type="button" popovertarget={id}>{name}</button>
                        <div {id} class="panel" popover="auto">
                            <div class="groups">
                                {#each groups as group (group.name)}
                                    <div>
                                        <p>{group.name}</p>
                                        <ul>
                                            {#each group.links as link (link.href)}
                                                <li>
                                                    <To href={link.href}>
                                                        {link.name}
                                                    </To>
                                                </li>
                                            {/each}
                                        </ul>
                                    </div>
                                {/each}
                            </div>
                            <To class="feature" href={feature.href}>
                                <strong>{feature.name}</strong>
                                <span>{feature.text}</span>
                                <span class="more">{feature.action}</span>
                            </To>
                        </div>
                    </li>
                {/each}
                <li><To href="/security/">Security</To></li>
            </ul>
        </nav>

        <div class="end">
            <To class="code" href={repository}>GitHub</To>
            <To class="button" href="/get-started/">Get started</To>
            <button class="toggle" type="button" popovertarget="menu-all">
                Menu
            </button>
            <nav id="menu-all" popover="auto" aria-label="All pages">
                {#each menus as { id, name, groups, feature } (id)}
                    <p>{name}</p>
                    <ul>
                        <li><To href={feature.href}>{feature.action}</To></li>
                        {#each groups.flatMap(({ links }) => links) as link (link.href)}
                            <li><To href={link.href}>{link.name}</To></li>
                        {/each}
                    </ul>
                {/each}
                <p>Code</p>
                <ul>
                    <li><To href={repository}>GitHub</To></li>
                </ul>
            </nav>
        </div>
    </div>
</header>

<style>
    header {
        position: sticky;
        inset-block-start: 0;
        /* Above the sections, which are in layer 1. */
        z-index: 2;
        anchor-name: --header;
        border-block-end: 1px solid var(--line);
        background-color: var(--light);
    }

    .row {
        display: flex;
        align-items: center;
        gap: 1.5rem;
        max-width: 88rem;
        min-height: 4rem;
        margin-inline: auto;
        padding-inline: var(--edge);
    }

    header :global(.brand) {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        min-height: 2.75rem;
        font-size: 1.25rem;
        font-weight: 700;
        letter-spacing: -0.03em;
        text-decoration: none;
    }

    ul {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .wide > ul {
        display: flex;
        gap: 0.25rem;
    }

    .wide button,
    .wide > ul > li > :global(a),
    .toggle {
        display: inline-flex;
        align-items: center;
        gap: 0.5rem;
        min-height: 2.75rem;
        padding-inline: 0.625rem;
        border: 0;
        font: inherit;
        font-size: 0.9375rem;
        text-decoration: none;
        color: var(--dark);
        background: none;
        cursor: pointer;
    }

    .wide button::after {
        width: 0.375rem;
        height: 0.375rem;
        border: solid currentColor;
        border-width: 0 1.5px 1.5px 0;
        content: '';
        rotate: 45deg;
        translate: 0 -0.125rem;
    }

    .wide li:has(:popover-open) > button::after {
        rotate: 225deg;
        translate: 0 0.125rem;
    }

    .wide button:hover,
    .wide > ul > li > :global(a:hover) {
        color: var(--violet);
    }

    .end {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        margin-inline-start: auto;
    }

    .end :global(.code) {
        padding: 0.625rem;
        font-size: 0.9375rem;
        font-weight: 600;
        text-decoration: none;
    }

    [popover] {
        position: fixed;
        inset: 4.5rem auto auto max(var(--edge), 50vw - 44rem + var(--edge));
        max-height: calc(100dvh - 5rem);
        margin: 0;
        padding: 0;
        overflow: auto;
        border: 1px solid var(--line);
        border-radius: 0.5rem;
        color: var(--dark);
        background-color: var(--light);
        box-shadow: 0 1.5rem 3rem rgb(24 23 29 / 0.18);
    }

    /* Below the announcement, the header is not at the top of the window. */
    @supports (top: anchor(--header bottom)) {
        [popover] {
            inset-block-start: calc(anchor(--header bottom) + 0.25rem);
        }
    }

    .panel:popover-open {
        display: grid;
        grid-template-columns: auto 19rem;
        min-height: 18rem;
    }

    .groups {
        display: flex;
        gap: 3rem;
        min-width: 22rem;
        padding: 1.75rem 2.25rem;
    }

    .groups p,
    #menu-all p {
        margin: 0 0 0.5rem;
        font-size: 0.875rem;
        font-weight: 600;
        color: var(--quiet);
    }

    .groups li :global(a),
    #menu-all li :global(a) {
        display: flex;
        align-items: center;
        min-height: 2.5rem;
        font-size: 0.9375rem;
        text-decoration: none;
        white-space: nowrap;
    }

    .groups li :global(a:hover),
    #menu-all li :global(a:hover) {
        text-decoration: underline;
    }

    .panel :global(.feature) {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        padding: 1.75rem;
        text-decoration: none;
        background: var(--glow-pale);
    }

    .panel strong {
        font-size: 1.625rem;
        font-weight: 600;
        line-height: 1.1;
        letter-spacing: -0.03em;
    }

    .panel .more {
        margin-block-start: auto;
        font-weight: 600;
    }

    #menu-all {
        inset-inline: auto 0.75rem;
        width: min(20rem, 100vw - 1.5rem);
        padding: 1.25rem 1.5rem;
    }

    #menu-all ul + p {
        margin-block-start: 1.25rem;
    }

    .toggle {
        border: 1px solid var(--line);
        border-radius: 0.25rem;
    }

    @media (width < 64rem) {
        .wide,
        .end :global(.code) {
            display: none;
        }
    }

    @media (width >= 64rem) {
        .toggle,
        #menu-all {
            display: none;
        }
    }
</style>

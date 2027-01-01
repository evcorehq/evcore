<script lang="ts">
    import { asset } from '$app/paths';
    import { file, footer } from '#lib/links.ts';
    import To from './To.svelte';
</script>

<footer>
    <div class="inner">
        <To class="brand" href="/">
            <img src={asset('favicon.svg')} alt="" width="32" height="32" />
            EVcore
        </To>
        <nav aria-label="Footer">
            {#each footer as { name, links } (name)}
                <div>
                    <h2>{name}</h2>
                    <ul>
                        {#each links as link (link.href)}
                            <li><To href={link.href}>{link.name}</To></li>
                        {/each}
                    </ul>
                </div>
            {/each}
        </nav>
        <div class="end">
            <p>
                <To href={file('LICENSE')}>MIT licence</To>, © 2026–2027 EVcore
            </p>
            <button type="button" data-consent="ask" hidden>
                Cookie settings
            </button>
        </div>
    </div>
</footer>

<style>
    footer {
        color: var(--light);
        background-color: var(--dark);
    }

    .inner {
        display: grid;
        gap: 3rem;
        max-width: 80rem;
        margin-inline: auto;
        padding: 5rem var(--edge) 3rem;
    }

    footer :global(.brand) {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        height: max-content;
        font-size: 1.625rem;
        font-weight: 700;
        letter-spacing: -0.03em;
        text-decoration: none;
    }

    nav {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
        gap: 2.5rem 2rem;
    }

    h2 {
        margin: 0 0 0.75rem;
        font-size: 1rem;
        letter-spacing: 0;
    }

    ul {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    li :global(a) {
        display: inline-flex;
        align-items: center;
        min-height: 2.25rem;
        font-size: 0.9375rem;
        text-decoration: none;
    }

    li :global(a:hover) {
        text-decoration: underline;
    }

    .end {
        display: flex;
        flex-wrap: wrap;
        justify-content: space-between;
        gap: 1rem 2rem;
        padding-block-start: 2rem;
        border-block-start: 1px solid var(--dark-line);
        font-size: 0.875rem;
        color: var(--dark-quiet);
    }

    .end p {
        margin: 0;
    }

    button {
        padding: 0;
        border: 0;
        font: inherit;
        text-decoration: underline;
        text-underline-offset: 0.2em;
        color: inherit;
        background: none;
        cursor: pointer;
    }

    @media (width >= 64rem) {
        .inner {
            grid-template-columns: 14rem 1fr;
        }

        .end {
            grid-column: 1 / -1;
        }
    }
</style>

<script lang="ts">
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { file, repository } from '#lib/links.ts';

    const today = [
        'OCPP 1.6 and 2.0.1',
        'Stations, sites, tokens and charging sessions',
        'Users, roles and permissions for each site',
        'Certificates for the stations',
        'The JSON API and the audit log',
        'Packages for Debian, Ubuntu and Enterprise Linux',
    ];

    const next = [
        ['Zero trust security', 'More options, each one for you to turn on.'],
        ['Tariffs', 'Prices and charge detail records.'],
        ['OCPI', 'Roaming with other networks.'],
        ['OCPP 2.1', 'The next version of the protocol.'],
        ['OpenADR and more', 'Energy management and other protocols.'],
    ];
</script>

<Top
    name="Roadmap"
    title="What works today, and what comes next"
    description="EVcore is before version 1.0.0. It is not ready for production yet, and settings can still change."
>
    <To class="button" href={file('CHANGELOG.md')}>Read the changelog</To>
    <To class="more" href="{repository}/releases">See the releases</To>
</Top>

<section class="band dark">
    <div class="inner split">
        <div>
            <p class="label">[ Today ]</p>
            <h2>Works now</h2>
            <p class="text">
                This is the code on the main branch. The package for it is not
                released yet.
            </p>
        </div>
        <ul class="today">
            {#each today as item (item)}<li>{item}</li>{/each}
        </ul>
    </div>
</section>

<section class="band blocks">
    <div class="inner">
        <p class="label">[ Next ]</p>
        <h2>In this order</h2>
        <p class="lede">There are no dates yet.</p>
        <ol>
            {#each next as [name, text], index (name)}
                <li>
                    <span class="number">0{index + 1}</span>
                    <h3>{name}</h3>
                    <p class="text">{text}</p>
                </li>
            {/each}
        </ol>
    </div>
</section>

<style>
    ol,
    .today {
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .today li {
        padding-block: 1.125rem;
        border-block-start: 1px solid var(--dark-line);
        font-size: 1.25rem;
        font-weight: 600;
        letter-spacing: -0.02em;
    }

    ol {
        margin-block-start: 3rem;
        border: 1px solid var(--line);
        background-color: var(--light);
    }

    ol li {
        display: grid;
        grid-template-columns: 3.5rem 1fr;
        gap: 0.25rem 1rem;
        align-items: baseline;
        padding: 1.5rem clamp(1.25rem, 3vw, 2rem);
    }

    ol li + li {
        border-block-start: 1px solid var(--line);
    }

    .number {
        font-family: var(--mono);
        font-size: 1.5rem;
        color: var(--green);
    }

    ol p {
        grid-column: 2;
        margin: 0;
    }

    @media (width >= 52rem) {
        ol li {
            grid-template-columns: 3.5rem 1fr 1fr;
        }

        ol p {
            grid-column: 3;
        }
    }
</style>

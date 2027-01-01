<script lang="ts">
    import Icon, { type IconName } from '#lib/components/Icon.svelte';
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';

    interface Solution {
        id: string;
        icon: IconName;
        name: string;
        title: string;
        text: string;
        points: string[];
        missing: string;
    }

    const solutions: Solution[] = [
        {
            id: 'operators',
            icon: 'station',
            name: 'Charge point operators',
            title: 'Run many sites with the right people',
            text: 'Put your stations in sites, and give each team its own.',
            points: [
                'Stations of different makers, with OCPP 1.6 or 2.0.1',
                'Roles for every site, or for some',
                'An audit log of each change',
            ],
            missing: 'Tariffs, charge detail records and roaming come next.',
        },
        {
            id: 'fleets',
            icon: 'card',
            name: 'Fleets and depots',
            title: 'Charge your own vehicles',
            text: 'Decide which cards may charge at your depot.',
            points: [
                'Tokens with an expiry date or a group',
                'The energy and the times of each session',
                'A server in your own building, if you want',
            ],
            missing: 'Energy management with OpenADR is a later step.',
        },
        {
            id: 'teams',
            icon: 'code',
            name: 'Software teams',
            title: 'Build your product on EVcore',
            text: 'Use the parts that you need, and write the rest.',
            points: [
                'A JSON API with an OpenAPI contract',
                'An OCPP engine that works with a CSMS of your own',
                'Go modules for the OCPP messages and types',
            ],
            missing: 'The API can still change before version 1.0.0.',
        },
    ];
</script>

<Top
    name="Solutions"
    title="Your network, your way"
    description="EVcore is for the people who run charging stations, and for the people who write software for them."
/>

{#each solutions as solution, index (solution.id)}
    <section class={['band', index % 2 === 0 && 'dark']} id={solution.id}>
        <div class="inner split">
            <div>
                <p class="label">[ {solution.name} ]</p>
                <h2>{solution.title}</h2>
                <p class="text">{solution.text}</p>
            </div>
            <div class="box">
                <Icon name={solution.icon} size={40} />
                <ul>
                    {#each solution.points as point (point)}
                        <li>{point}</li>
                    {/each}
                </ul>
                <p class="text">
                    {solution.missing}
                    <To href="/roadmap/">See the roadmap</To>
                </p>
            </div>
        </div>
    </section>
{/each}

<style>
    .box {
        padding: clamp(1.5rem, 4vw, 2.5rem);
        border: 1px solid var(--line);
        font-size: 1.125rem;
    }

    .dark .box {
        border-color: var(--dark-line);
        background-color: var(--dark-raised);
    }

    .box :global(svg) {
        color: var(--orange);
    }

    .box .text {
        font-size: 1rem;
    }
</style>

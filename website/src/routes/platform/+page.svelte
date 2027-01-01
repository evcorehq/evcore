<script lang="ts">
    import { asset } from '$app/paths';
    import Parts from '#lib/components/Parts.svelte';
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { file } from '#lib/links.ts';

    const command = `curl -H "Authorization: Bearer $token" \\
    -d '{"type":"Soft"}' \\
    localhost:8081/api/v1/stations/PARK-01/commands/Reset`;

    const choices = [
        [
            'Database',
            'PostgreSQL of your distribution',
            'PostgreSQL 16 or later',
        ],
        ['Queue', 'Valkey of your distribution', 'Valkey or Redis'],
        [
            'Sign-in',
            'Zitadel, in its own package',
            'An OpenID Connect provider',
        ],
        ['CSMS', 'The one of EVcore', 'Your own, on the OCPP engine'],
    ];
</script>

<Top
    name="Platform"
    title="One platform for every station"
    description="Connect the stations, decide who may charge and follow each session. All of it runs on your server."
>
    <To class="button" href="/get-started/">Get started</To>
    <To class="more" href={file('docs/design.md')}>Read the design</To>
</Top>

<div class="stage glow">
    <div class="inner">
        <img
            class="picture"
            src={asset('screens/stations-light.png')}
            alt="The stations of two sites, some with OCPP 1.6 and some with 2.0.1. Sample data."
            width="2240"
            height="1000"
        />
    </div>
</div>

<section class="band">
    <div class="inner">
        <div class="split" id="stations">
            <div>
                <p class="label">[ Stations ]</p>
                <h2>Operate from one place</h2>
                <p class="text">
                    Open a station to see its connectors and its charging
                    sessions.
                </p>
                <ul>
                    <li>Start and stop a charge</li>
                    <li>Unlock a connector or restart the station</li>
                    <li>Send another OCPP command</li>
                    <li>Group the stations by site</li>
                </ul>
            </div>
            <img
                class="picture"
                src={asset('screens/station-light.png')}
                alt="A station with two connectors, its commands and its charging sessions. Sample data."
                width="2240"
                height="1660"
                loading="lazy"
            />
        </div>
        <div class="columns">
            <div id="sessions">
                <h3>Charging sessions</h3>
                <p class="text">
                    See the start, the end, the energy and the reason for the
                    stop. Sessions have the same form for both OCPP versions.
                </p>
            </div>
            <div id="tokens">
                <h3>Tokens</h3>
                <p class="text">
                    Add the cards of your drivers. Give them an expiry date or a
                    group, or block them.
                </p>
            </div>
            <div>
                <h3>Both OCPP versions</h3>
                <p class="text">
                    Stations with OCPP 1.6 and 2.0.1 work next to each other.
                    The engine translates your commands for each one.
                </p>
            </div>
        </div>
    </div>
</section>

<section class="band dark" id="api">
    <div class="inner split">
        <div>
            <p class="label">[ JSON API ]</p>
            <h2>What the web site does, your software can do</h2>
            <p class="text">
                The web site uses the same JSON API. Each program has its own
                account and role.
            </p>
            <To class="more" href={file('backend/internal/api/openapi.yaml')}>
                Read the OpenAPI contract
            </To>
        </div>
        <div>
            <p class="label">// Restart a station</p>
            <pre><code>{command}</code></pre>
        </div>
    </div>
</section>

<section class="band blocks" id="parts">
    <div class="inner">
        <h2>Use our parts, or yours</h2>
        <p class="lede">
            The package installs each part as a service of its own. The settings
            connect it to what you already run.
        </p>
        <div class="split build">
            <div class="diagram"><Parts /></div>
            <div class="scroll">
                <table>
                    <thead>
                        <tr>
                            <th scope="col">Part</th>
                            <th scope="col">By default</th>
                            <th scope="col">You can use instead</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each choices as [part, ours, yours] (part)}
                            <tr>
                                <th scope="row">{part}</th>
                                <td>{ours}</td>
                                <td>{yours}</td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
        </div>
    </div>
</section>

<style>
    .stage {
        padding-block: clamp(2rem, 6vw, 5rem);
    }

    .columns {
        margin-block-start: 4.5rem;
    }

    .build {
        margin-block-start: 3.5rem;
    }

    .diagram {
        padding-block: 1.5rem;
        background-color: var(--dark);
    }

    .scroll {
        overflow-x: auto;
        border: 1px solid var(--line);
        background-color: var(--light);
    }

    table {
        width: 100%;
        min-width: 32rem;
        border-collapse: collapse;
    }

    th,
    td {
        padding: 1.25rem;
        text-align: start;
        vertical-align: top;
    }

    tr + tr,
    tbody tr {
        border-block-start: 1px solid var(--line);
    }

    thead th {
        font-family: var(--mono);
        font-size: 0.8125rem;
        font-weight: 400;
        color: var(--quiet);
    }
</style>

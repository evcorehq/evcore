<script lang="ts">
    import { asset } from '$app/paths';
    import Parts from '#lib/components/Parts.svelte';
    import To from '#lib/components/To.svelte';
    import { repository } from '#lib/links.ts';
</script>

<svelte:head>
    <title>EVcore: the open source platform for EV charging networks</title>
    <meta
        name="description"
        content="Run your charging stations on your own server. EVcore is an OCPP engine and a CSMS in one Linux package, with the MIT licence."
    />
    <meta
        property="og:title"
        content="EVcore: the open source platform for EV charging networks"
    />
    <meta
        property="og:description"
        content="An OCPP engine and a CSMS in one Linux package. You keep the stations, the users and the data."
    />
</svelte:head>

<section class="hero dark">
    <div class="inner">
        <h1>Charging you control, down to the server</h1>
        <p class="lede">
            The open source platform that runs your charging stations. You keep
            the stations, the users and the data.
        </p>
        <To class="start" href="/get-started/">Get started</To>
        <ul>
            <li>
                <To href="/platform/">
                    <span class="label">Platform</span>
                    <strong>An OCPP engine and a CSMS in one package</strong>
                </To>
            </li>
            <li>
                <To href="/security/">
                    <span class="label">Security</span>
                    <strong>A certificate for each station</strong>
                </To>
            </li>
            <li>
                <To href="/roadmap/">
                    <span class="label">Roadmap</span>
                    <strong>What works today, and what comes next</strong>
                </To>
            </li>
        </ul>
    </div>
</section>

<section class="facts dark" aria-label="In short">
    <ul class="inner">
        <li>OCPP 1.6</li>
        <li>OCPP 2.0.1</li>
        <li>PostgreSQL</li>
        <li>OpenID Connect</li>
        <li>OpenAPI</li>
        <li>MIT licence</li>
    </ul>
</section>

<section class="band">
    <div class="inner split">
        <h2>Still in development. Try it early.</h2>
        <div>
            <p class="lede">
                The CSMS is not ready for production yet, and settings can still
                change. Feel free to install it, and tell us what works, what
                does not and what you miss.
            </p>
            <div class="actions">
                <To class="button" href="/get-started/">Install it</To>
                <To class="more" href="{repository}/issues/new">
                    Give early feedback
                </To>
            </div>
        </div>
    </div>
</section>

<section class="band blocks">
    <div class="inner">
        <h2>Run every station.<br />Stay in control.</h2>
        <div class="cards">
            <article>
                <div class="shot">
                    <img
                        src={asset('screens/stations-dark.png')}
                        alt="The list of stations of two sites, with the status of each connector. Sample data."
                        width="2240"
                        height="1000"
                    />
                </div>
                <div class="words">
                    <p class="label">[ Operations ]</p>
                    <h3>See and control each station</h3>
                    <p class="text">
                        Start or stop a charge, unlock a connector or restart a
                        station. The commands are the same for OCPP 1.6 and
                        2.0.1.
                    </p>
                    <To class="more" href="/platform/#stations">
                        Learn about operations
                    </To>
                </div>
            </article>
            <article>
                <div class="shot parts">
                    <Parts />
                </div>
                <div class="words">
                    <p class="label">[ Platform ]</p>
                    <h3>From the station to the database</h3>
                    <p class="text">
                        One install has the gateway, the OCPP engine and the
                        CSMS. Replace a part with what you already run.
                    </p>
                    <To class="more" href="/platform/#parts">
                        Explore the platform
                    </To>
                </div>
            </article>
            <article class="whole">
                <div class="shot glow">
                    <img
                        src={asset('screens/roles-dark.png')}
                        alt="The roles of EVcore, with one for the night shift at a single site. Sample data."
                        width="2240"
                        height="1480"
                        loading="lazy"
                    />
                </div>
                <div class="words">
                    <p class="label">[ Security ]</p>
                    <h3>Give each person the right access, and no more</h3>
                    <p class="text">
                        A role can count for every site, or only for the ones
                        that you choose. The audit log keeps every change.
                    </p>
                    <To class="more" href="/security/">
                        Learn more about security
                    </To>
                </div>
            </article>
        </div>
        <div class="strip dark">
            <div>
                <p class="label">[ Open source ]</p>
                <h3>The whole product has the MIT licence</h3>
                <p class="text">
                    Read the code, change it, and run it where you want.
                </p>
            </div>
            <To class="button" href="/open-source/">See what is open</To>
        </div>
    </div>
</section>

<section class="band dark">
    <div class="inner">
        <h2>One charging platform</h2>
        <p class="lede">
            EVcore is for teams that want to own their charging network, and not
            rent it.
        </p>
        <ol>
            <li>
                <To href="/platform/">
                    <span class="number">01</span>
                    <h3>One form for every version</h3>
                    <p class="text">
                        Stations with OCPP 1.6 and 2.0.1 give the same sessions,
                        the same commands and the same API.
                    </p>
                </To>
            </li>
            <li>
                <To href="/company/#principles">
                    <span class="number">02</span>
                    <h3>The specification decides</h3>
                    <p class="text">
                        The engine follows the text of each OCPP version. We do
                        not bend a rule because it is easier.
                    </p>
                </To>
            </li>
            <li>
                <To href="/security/#audit">
                    <span class="number">03</span>
                    <h3>Changes you can trace</h3>
                    <p class="text">
                        The audit log shows who changed what, on the web site
                        and through the API.
                    </p>
                </To>
            </li>
        </ol>
    </div>
</section>

<section class="band dark blocks who">
    <div class="inner">
        <h2>Built for the people who run charging</h2>
        <div class="steps">
            <To href="/solutions/#operators">
                <span class="label">[ Charge point operators ]</span>
                <strong>Many sites</strong>
                <span class="text">
                    Give each team the sites that it looks after.
                </span>
            </To>
            <To href="/solutions/#fleets">
                <span class="label">[ Fleets and depots ]</span>
                <strong>Your drivers</strong>
                <span class="text">
                    Choose which cards may charge, and until when.
                </span>
            </To>
            <To href="/solutions/#teams">
                <span class="label">[ Software teams ]</span>
                <strong>Your product</strong>
                <span class="text">
                    Build on the API, or put your own CSMS on the engine.
                </span>
            </To>
        </div>
    </div>
</section>

<section class="news dark" aria-label="More from EVcore">
    <To href="/roadmap/">
        <span class="label mark">Roadmap</span>
        <h3>What comes next</h3>
        <p class="text">The order of the work, and what is still missing.</p>
    </To>
    <To href="https://evcorehq.github.io/octane/">
        <span class="label mark">Test tool</span>
        <h3>Octane</h3>
        <p class="text">Tests a CSMS against the OCPP specification.</p>
    </To>
    <To href="https://evcorehq.github.io/virtual-evse/">
        <span class="label mark">Test tool</span>
        <h3>virtual-evse</h3>
        <p class="text">Charging stations without the hardware.</p>
    </To>
</section>

<style>
    .hero {
        position: relative;
        overflow: clip;
        padding-block: clamp(4rem, 9vw, 7.5rem) clamp(3rem, 7vw, 5rem);
        background:
            radial-gradient(
                ellipse 50% 70% at 100% 0,
                rgb(52 143 216 / 0.28),
                transparent
            ),
            radial-gradient(
                ellipse 45% 60% at 0 100%,
                rgb(45 244 196 / 0.14),
                transparent
            ),
            var(--dark);
    }

    .hero::before {
        position: absolute;
        inset: 0;
        background: radial-gradient(circle, #56545f 22%, transparent 26%) 0 0 /
            6px 6px;
        content: '';
        mask:
            radial-gradient(ellipse 60% 75% at 92% 40%, #000, transparent),
            radial-gradient(ellipse 30% 50% at 0 100%, #000, transparent);
    }

    h1 {
        max-width: 15ch;
        font-size: clamp(3rem, 8vw, 6.25rem);
        line-height: 0.98;
        letter-spacing: -0.05em;
    }

    .hero .lede {
        max-width: 30rem;
    }

    .hero :global(.start) {
        display: flex;
        align-items: center;
        justify-content: space-between;
        max-width: 23rem;
        min-height: 4.5rem;
        margin-block-start: 2.5rem;
        padding-inline: 1.5rem;
        border: 1px solid rgb(255 255 255 / 0.16);
        font-size: 1.125rem;
        font-weight: 600;
        text-decoration: none;
        background: linear-gradient(100deg, #1a6fb8, #087f8c, #16865c);
    }

    .hero :global(.start::after) {
        content: '→' / '';
        transition: translate 150ms;
    }

    .hero :global(.start:hover::after) {
        translate: 0.375rem 0;
    }

    ul,
    ol {
        margin-block: 0;
        padding: 0;
        list-style: none;
    }

    .hero ul {
        display: grid;
        gap: 1px;
        margin-block-start: clamp(3rem, 7vw, 5rem);
    }

    .hero li :global(a) {
        display: block;
        height: 100%;
        padding: 1.5rem;
        text-decoration: none;
        background-color: rgb(74 72 82 / 0.72);
    }

    .hero li :global(a:hover) {
        background-color: #5a5863;
    }

    .hero li .label {
        display: block;
        margin-block-end: 0.75rem;
        color: #7cffd2;
    }

    .hero li strong {
        font-size: 1.1875rem;
        font-weight: 600;
        line-height: 1.3;
    }

    .facts ul {
        display: flex;
        flex-wrap: wrap;
        justify-content: space-between;
        gap: 1rem 2.5rem;
        padding: 2.25rem var(--edge);
        font-size: 1.25rem;
        font-weight: 700;
        letter-spacing: -0.02em;
        color: #cfcdd6;
    }

    .facts {
        border-block-start: 1px solid var(--dark-line);
    }

    .cards {
        display: grid;
        gap: 1.5rem;
        margin-block-start: 3.5rem;
    }

    article {
        display: flex;
        flex-direction: column;
        min-width: 0;
        border: 1px solid var(--line);
        background-color: var(--light);
    }

    .shot {
        height: clamp(15rem, 32vw, 24rem);
        overflow: clip;
        color: var(--light);
    }

    .shot:not(.glow) {
        background-color: var(--dark);
    }

    .parts {
        height: auto;
        min-height: clamp(15rem, 32vw, 24rem);
    }

    .shot img {
        width: auto;
        max-width: none;
        height: 115%;
        margin: 2.5rem 0 0 2.5rem;
        border: 1px solid var(--dark-line);
        border-radius: 0.5rem;
    }

    .whole .shot {
        height: clamp(18rem, 42vw, 32rem);
        overflow: clip;
    }

    .whole img {
        width: min(52rem, 100% - 3rem);
        height: auto;
        margin: 3rem auto 0;
    }

    .words {
        display: flex;
        flex: 1;
        flex-direction: column;
        align-items: start;
        padding: clamp(1.5rem, 3vw, 2.25rem);
    }

    .words h3 {
        font-size: clamp(1.625rem, 2.6vw, 2.125rem);
        letter-spacing: -0.035em;
    }

    .words :global(.more) {
        margin-block-start: auto;
        padding-block-start: 1rem;
    }

    .strip {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: 1.5rem;
        margin-block-start: clamp(4rem, 8vw, 7rem);
        padding: clamp(1.75rem, 4vw, 3rem);
    }

    .strip .text {
        max-width: 38rem;
        margin-block-start: 0.5rem;
    }

    ol {
        display: grid;
        gap: 1.5rem;
        margin-block-start: 3.5rem;
    }

    ol :global(a) {
        display: block;
        height: 100%;
        padding: 1.75rem;
        border: 1px solid var(--dark-line);
        text-decoration: none;
    }

    ol :global(a:hover) {
        background-color: var(--dark-raised);
    }

    .number {
        display: block;
        width: max-content;
        margin-block-end: 2rem;
        font-family: var(--mono);
        font-size: 2rem;
        color: transparent;
        background: linear-gradient(100deg, #3d8aff, #21d4e8, #32d583);
        background-clip: text;
    }

    .who {
        border-block-start: 1px solid var(--dark-line);
    }

    .who h2 {
        max-width: 16ch;
        margin-inline: auto;
        text-align: center;
    }

    .steps {
        display: grid;
        margin-block-start: 3.5rem;
    }

    .steps :global(a) {
        padding: 1.75rem;
        border: 1px solid #55535d;
        text-decoration: none;
        background-color: #3b3a42;
    }

    .steps :global(a:hover) {
        background-color: #4a4852;
    }

    .steps .label {
        display: block;
        margin: 0 -1.75rem 2rem;
        padding: 0 1.75rem 1.25rem;
        border-block-end: 1px solid #55535d;
    }

    .steps strong {
        display: block;
        margin-block-end: 0.75rem;
        font-family: var(--mono);
        font-size: 1.875rem;
        font-weight: 400;
        letter-spacing: -0.04em;
    }

    .steps .text {
        color: #d3d1da;
    }

    .news {
        display: grid;
        border-block: 1px solid var(--dark-line);
    }

    .news :global(a) {
        padding: 3rem var(--edge);
        text-decoration: none;
    }

    .news :global(a + a) {
        border-block-start: 1px solid var(--dark-line);
    }

    .news :global(a:hover) {
        background-color: var(--dark-raised);
    }

    .news .label {
        display: block;
    }

    @media (width >= 52rem) {
        .cards {
            grid-template-columns: 1fr 1fr;
        }

        .whole {
            grid-column: 1 / -1;
        }

        .hero ul,
        ol,
        .news {
            grid-template-columns: repeat(3, 1fr);
        }

        /* The three go down like stairs. */
        .steps {
            grid-template-columns: repeat(3, 1fr);
            align-items: start;
        }

        .steps :global(a:nth-child(2)) {
            margin-block-start: 5rem;
        }

        .steps :global(a:nth-child(3)) {
            margin-block-start: 10rem;
        }

        .news :global(a + a) {
            border-block-start: 0;
            border-inline-start: 1px solid var(--dark-line);
        }
    }
</style>

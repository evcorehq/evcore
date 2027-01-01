<script lang="ts">
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { repository } from '#lib/links.ts';

    const principles = [
        [
            'The specification comes first',
            'We read the text of each protocol version and follow it, also when another way is easier.',
        ],
        [
            'Your data stays with you',
            'EVcore runs on your server. Charging does not need a service of ours.',
        ],
        [
            'Every part can go',
            'We use open standards between the parts, so you can replace one without us.',
        ],
        [
            'We say what is missing',
            'The roadmap shows what does not work yet, next to what does.',
        ],
    ];
</script>

<Top
    name="Company"
    title="About EVcore"
    description="We make open source software for the people who run charging stations."
/>

<section class="band">
    <div class="inner split">
        <h2>What we do</h2>
        <div>
            <p class="lede">
                EVcore is a platform for charging networks. It connects the
                stations, decides who may charge, and keeps the sessions.
            </p>
            <p class="text">
                Many operators rent this software, and their stations and data
                depend on somebody else. We think that a charging network should
                belong to the people who run it. So we build the whole platform
                in the open, from the OCPP messages to the web site, and you
                install it on a server of your own.
            </p>
        </div>
    </div>
</section>

<section class="band dark" id="principles">
    <div class="inner">
        <h2>How we decide</h2>
        <div class="columns">
            {#each principles as [name, text] (name)}
                <div>
                    <h3>{name}</h3>
                    <p class="text">{text}</p>
                </div>
            {/each}
        </div>
    </div>
</section>

<section class="band blocks" id="contact">
    <div class="inner split">
        <h2>Talk to us</h2>
        <div>
            <p class="lede">
                We work on GitHub. Open an issue to ask a question, report a bug
                or tell us what you need.
            </p>
            <div class="actions">
                <To class="button" href="{repository}/issues">Open an issue</To>
                <To class="more" href="https://github.com/evcorehq">
                    See all our projects
                </To>
            </div>
        </div>
    </div>
</section>

<style>
    .split .lede {
        margin-block-start: 0;
    }
</style>

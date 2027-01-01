<script lang="ts">
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { file, repository } from '#lib/links.ts';
</script>

<Top
    name="Open source"
    title="Open, from the protocol up"
    description="EVcore has the MIT licence. You can read it, change it, sell it and run it, without asking us."
>
    <To class="button" href={repository}>See the code</To>
    <To class="more" href={file('LICENSE')}>Read the licence</To>
</Top>

<section class="band dark">
    <div class="inner">
        <h2>Take one part, or all</h2>
        <div class="columns">
            <div>
                <h3>EVcore</h3>
                <p class="text">
                    The product: the engine, the CSMS and the web site in one
                    Linux package.
                </p>
                <To class="more" href={repository}>evcorehq/evcore</To>
            </div>
            <div>
                <h3>The OCPP engine</h3>
                <p class="text">
                    The engine without the CSMS, for a team that writes its own.
                </p>
                <To class="more" href="https://github.com/evcorehq/ocpp">
                    evcorehq/ocpp
                </To>
            </div>
            <div>
                <h3>The gateway</h3>
                <p class="text">
                    Holds the WebSocket connections of the stations.
                </p>
                <To class="more" href="https://github.com/evcorehq/ocppgateway">
                    evcorehq/ocppgateway
                </To>
            </div>
        </div>
        <p class="lede">
            The sign-in package uses Zitadel, which has the licence AGPL-3.0. It
            is a package of its own, and you can use another provider.
        </p>
    </div>
</section>

<section class="band">
    <div class="inner split">
        <div>
            <p class="label">[ Test tools ]</p>
            <h2>We share our tests too</h2>
        </div>
        <div>
            <p class="lede">
                <To href="https://evcorehq.github.io/octane/">Octane</To>
                tests a CSMS against the OCPP specification, and
                <To href="https://evcorehq.github.io/virtual-evse/">
                    virtual-evse
                </To>
                gives you charging stations without the hardware. They work with any
                CSMS, not only with EVcore.
            </p>
        </div>
    </div>
</section>

<style>
    .split .lede {
        margin-block-start: 0;
    }
</style>

<script lang="ts">
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { file, repository } from '#lib/links.ts';

    const build = `git clone ${repository}
cd evcore
goreleaser release --snapshot --clean --skip=sign`;

    const install = `# Debian, Ubuntu
sudo apt install ./dist/evcore_*_linux_amd64.deb ./dist/evcore-zitadel_*_amd64.deb

# Red Hat, Rocky, Alma. Only version 9 needs the first line.
sudo dnf module enable postgresql:16
sudo dnf install ./dist/evcore_*_linux_amd64.rpm ./dist/evcore-zitadel-*.x86_64.rpm`;
</script>

<Top
    name="Get started"
    title="From a server to the first charge"
    description="You need a Linux server with 1 GB of free memory: Debian 13, Ubuntu 24.04, Enterprise Linux 9, or a later version."
>
    <To class="button" href={file('README.md')}>Read the documentation</To>
</Top>

<section class="band dark">
    <div class="inner">
        <div class="split">
            <div>
                <p class="label">[ Step 1 ]</p>
                <h2>Get the packages</h2>
                <p class="text">
                    The package for the code on the main branch is not released
                    yet, so build it. You need Go, Node and GoReleaser. The
                    package for the sign-in comes from
                    <To href="https://github.com/evcorehq/evcore-zitadel">
                        evcore-zitadel
                    </To>. Put it in <code>dist/</code> too.
                </p>
            </div>
            <pre><code>{build}</code></pre>
        </div>
        <div class="split">
            <div>
                <p class="label">[ Step 2 ]</p>
                <h2>Install them</h2>
                <p class="text">
                    The install creates the database, starts the services and
                    prints the first password of the user <code>admin</code>.
                </p>
            </div>
            <pre><code>{install}</code></pre>
        </div>
        <div class="split">
            <div>
                <p class="label">[ Step 3 ]</p>
                <h2>Connect a station</h2>
            </div>
            <ol>
                <li>
                    Open <code>http://localhost:8081</code> on the server, and
                    sign in as <code>admin</code>.
                </li>
                <li>Add a station, for example <code>CP001</code>.</li>
                <li>Add a token, which is what the card of a driver sends.</li>
                <li>
                    In the station, set the password that the web site shows,
                    and the address <code>ws://&lt;host&gt;:9000/CP001</code>.
                </li>
            </ol>
        </div>
    </div>
</section>

<section class="band" id="feedback">
    <div class="inner split">
        <h2>Give us early feedback</h2>
        <div>
            <p class="lede">
                The CSMS is still in development, and not ready for production
                yet. Install it on a test server, and tell us what works, what
                does not and what you miss.
            </p>
            <div class="actions">
                <To class="button" href="{repository}/issues/new">
                    Open an issue on GitHub
                </To>
                <To class="more" href="/roadmap/">See what works today</To>
            </div>
        </div>
    </div>
</section>

<section class="band">
    <div class="inner split">
        <h2>No station at hand?</h2>
        <div>
            <p class="lede">
                <To href="https://evcorehq.github.io/virtual-evse/">
                    virtual-evse
                </To>
                gives you one without the hardware.
            </p>
        </div>
    </div>
</section>

<style>
    pre,
    ol,
    .split .lede {
        margin-block-start: 0;
    }

    ol {
        padding-inline-start: 1.5rem;
        font-size: 1.125rem;
    }

    li + li {
        margin-block-start: 1rem;
    }

    li::marker {
        font-family: var(--mono);
        color: var(--green);
    }
</style>

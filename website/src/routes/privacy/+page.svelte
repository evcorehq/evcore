<script lang="ts">
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { repository } from '#lib/links.ts';
</script>

<Top
    name="Privacy"
    title="What this site knows about you"
    description="Nothing goes to Google Analytics before you accept it. You can change your answer on every page."
/>

<section class="band">
    <div class="inner">
        <p>
            This page is about the website <strong>evcore.co</strong>. The
            EVcore product does not use the tools below.
        </p>

        <h2>Measurement of visits, only if you accept</h2>
        <p>
            If you accept, the site loads Google Analytics. We use it to learn
            how people find the site and which pages help them. If you refuse,
            the site does not load it. Google then receives:
        </p>
        <ul>
            <li>
                the pages that you open, how far you read, and the page that you
                came from
            </li>
            <li>the links and menus that you use</li>
            <li>the first line of the code that you copy</li>
            <li>
                your IP address, from which Google works out your region, and
                the type of your browser and device
            </li>
        </ul>
        <p>
            Google Analytics keeps cookies whose names start with
            <code>_ga</code>. They hold a random number, so that Google knows
            that two visits come from the same browser. They do not hold your
            name. Google deletes the data of this number 14 months after your
            last visit. We do not allow advertising with it. Google says
            <To href="https://policies.google.com/technologies/partner-sites">
                how it uses this data
            </To>.
        </p>

        <h2>Change your answer</h2>
        <p>
            Select <strong>Cookie settings</strong> at the bottom of a page. If you
            refuse after you accepted, the site stops the measurement and deletes
            these cookies. It keeps your answer in your browser for 12 months, and
            then asks again.
        </p>

        <h2>Other services</h2>
        <p>
            GitHub Pages hosts the site, and Cloudflare delivers it. Both
            receive your IP address. Read the privacy statements of
            <To
                href="https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement"
            >
                GitHub
            </To>
            and
            <To href="https://www.cloudflare.com/privacypolicy/">
                Cloudflare
            </To>.
        </p>

        <h2>Who is responsible</h2>
        <p>
            Alexis Sánchez runs this site. For a question, open an
            <To href="{repository}/issues">issue on GitHub</To>. An issue is
            public, so do not write personal data in it.
        </p>
    </div>
</section>

<style>
    .band {
        padding-block-start: 0;
    }

    .inner > :global(*) {
        max-width: 44rem;
    }

    h2 {
        margin-block-start: 3rem;
        font-size: 1.75rem;
        letter-spacing: -0.03em;
    }

    li {
        padding-block: 0.25rem;
    }
</style>

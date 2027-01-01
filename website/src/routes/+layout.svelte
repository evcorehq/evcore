<script lang="ts">
    import '../app.css';
    import { page } from '$app/state';
    import { asset } from '$app/paths';
    import Close from '#lib/components/Close.svelte';
    import Consent from '#lib/components/Consent.svelte';
    import Footer from '#lib/components/Footer.svelte';
    import Header from '#lib/components/Header.svelte';
    import To from '#lib/components/To.svelte';
    import type { LayoutProps } from './$types';

    const { children }: LayoutProps = $props();

    const origin = 'https://evcore.co';
</script>

<svelte:head>
    <link rel="canonical" href="{origin}{page.url.pathname}" />
    <script type="module" src={asset('menu.js')}></script>
    <script type="module" src={asset('analytics.js')}></script>
    <meta property="og:type" content="website" />
    <meta property="og:site_name" content="EVcore" />
    <meta property="og:url" content="{origin}{page.url.pathname}" />
    <meta property="og:image" content="{origin}/preview.png" />
    <meta name="twitter:card" content="summary_large_image" />
</svelte:head>

<a class="skip" href="#content">Skip to the content</a>
<aside aria-label="Announcement">
    <strong>The CSMS is still in development.</strong>
    <To href="/get-started/">
        Feel free to install it and give us early feedback
    </To>
</aside>
<Header />
<main id="content" tabindex="-1">
    {@render children()}
</main>
<Close />
<Footer />
<Consent />

<style>
    aside {
        padding: 0.875rem var(--edge);
        font-size: 0.9375rem;
        text-align: center;
        color: var(--light);
        background:
            radial-gradient(
                40rem 12rem at 100% 0,
                #16865c,
                #1a6fb8 45%,
                transparent 75%
            ),
            var(--dark);
    }

    strong {
        margin-inline-end: 0.75rem;
        font-weight: 600;
    }
</style>

<svelte:head>
    <title>EVCore</title>
    <meta
        name="description"
        content="EVCore, the Charging Station Management System"
    />
</svelte:head>

<main>
    <h1>EVCore</h1>
    <p>The Charging Station Management System runs on this host.</p>
    <p>
        This site has no sign-in and no screens yet. Until it does, manage the
        tokens in a terminal on the host:
    </p>
    <pre><code>sudo evcore-csms help</code></pre>
</main>

<style>
    main {
        max-width: 40rem;
        margin-inline: auto;
        padding: 4rem 1.5rem;
    }

    pre {
        overflow-x: auto;
        padding: 0.75rem 1rem;
        border-radius: 0.375rem;
        background-color: var(--code);
    }
</style>

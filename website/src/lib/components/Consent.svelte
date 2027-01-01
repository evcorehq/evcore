<script lang="ts">
    import To from './To.svelte';
</script>

<!-- static/analytics.js shows it. Without scripts, nothing measures a visit. -->
<section id="consent" aria-label="Cookies" hidden>
    <p>
        May we use the cookies of Google Analytics, to learn which pages help
        people? The site works the same if you refuse.
        <To href="/privacy/">Privacy</To>
    </p>
    <div>
        <button class="button" type="button" data-consent="no">Refuse</button>
        <button class="button" type="button" data-consent="yes">Accept</button>
    </div>
</section>

<style>
    section:not([hidden]) {
        position: fixed;
        inset: auto 1rem 1rem;
        z-index: 3;
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 1rem 2rem;
        max-width: 60rem;
        margin-inline: auto;
        padding: 1.25rem 1.5rem;
        border: 1px solid var(--line);
        border-radius: 0.5rem;
        background-color: var(--light);
        box-shadow: 0 1rem 3rem rgb(24 23 29 / 0.3);
    }

    p {
        flex: 1 1 24rem;
        margin: 0;
    }

    div {
        display: flex;
        gap: 0.75rem;
    }

    .button {
        border: 0;
        font-family: inherit;
        cursor: pointer;
    }
</style>

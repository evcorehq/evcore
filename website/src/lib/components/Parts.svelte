<script lang="ts">
    import Icon, { type IconName } from './Icon.svelte';

    const parts: { icon: IconName; name: string; text: string }[] = [
        { icon: 'station', name: 'Stations', text: 'OCPP 1.6 or 2.0.1' },
        { icon: 'key', name: 'Gateway', text: 'Holds the connections' },
        { icon: 'bolt', name: 'OCPP engine', text: 'Applies the protocol' },
        { icon: 'list', name: 'CSMS', text: 'Web site and API' },
    ];
</script>

<ol>
    {#each parts as { icon, name, text } (name)}
        <li>
            <Icon name={icon} />
            <strong>{name}</strong>
            <span>{text}</span>
        </li>
    {/each}
</ol>

<style>
    ol {
        display: flex;
        flex-direction: column;
        justify-content: center;
        gap: 1rem;
        max-width: 25rem;
        min-height: inherit;
        margin: 0 auto;
        padding: 1rem 1.5rem;
        list-style: none;
    }

    li {
        position: relative;
        display: grid;
        grid-template-columns: auto 1fr;
        gap: 0 1rem;
        align-items: center;
        padding: 0.625rem 1rem;
        border: 1px solid #55535d;
        border-radius: 0.5rem;
        font-size: 0.9375rem;
        line-height: 1.35;
        color: var(--light);
        background-color: var(--dark-raised);
    }

    li :global(svg) {
        grid-row: span 2;
        color: #2df4c4;
    }

    strong {
        font-weight: 600;
    }

    span {
        color: var(--dark-quiet);
    }

    li + li::before {
        position: absolute;
        inset-block-end: 100%;
        inset-inline-start: 1.75rem;
        width: 1px;
        height: 1rem;
        background-color: #2df4c4;
        content: '';
    }
</style>

<script lang="ts" generics="T">
    import type { Snippet } from 'svelte';
    import type { Listing } from '#lib/listing.svelte.ts';

    interface Props {
        /** Names the table for a screen reader. */
        name: string;
        /** The heads of the columns. The first one names the row. */
        columns: string[];
        listing: Listing<T>;
        key: (item: T) => string | number;
        /** The cells of a row: a th, and a td with data-label for each one. */
        row: Snippet<[T]>;
        /** What to say when there are no rows. */
        empty: string;
    }

    const { name, columns, listing, key, row, empty }: Props = $props();
</script>

<p class="problem" role="alert">{listing.error}</p>
{#if listing.items.length > 0}
    <!-- The keyboard can scroll a table that is wider than its box. -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div class="box" role="region" aria-label={name} tabindex="0">
        <table>
            <thead>
                <tr>
                    {#each columns as column (column)}
                        <th scope="col">{column}</th>
                    {/each}
                </tr>
            </thead>
            <tbody>
                {#each listing.items as item (key(item))}
                    <tr>{@render row(item)}</tr>
                {/each}
            </tbody>
        </table>
    </div>
    {#if listing.next}
        <button class="button quiet" type="button" onclick={listing.more}>
            Show more
        </button>
    {/if}
{:else if listing.loaded}
    <p>{empty}</p>
{:else if !listing.error}
    <p class="hint">Loading…</p>
{/if}

<style>
    .problem:empty {
        display: none;
    }

    .box {
        container-type: inline-size;
        overflow-x: auto;
        margin-block-end: 1rem;
    }

    table {
        width: 100%;
        border-collapse: collapse;
    }

    :is(thead th, .box :global(:is(tbody th, td))) {
        padding: 0.625rem 0.75rem;
        border-block-end: 1px solid var(--line);
        text-align: start;
        vertical-align: middle;
    }

    thead th {
        color: var(--quiet);
        font-weight: normal;
        white-space: nowrap;
    }

    /* In a narrow box, each row is a card with the head beside each value. */
    @container (width < 40rem) {
        :is(table, tbody, tr) {
            display: block;
        }

        thead {
            display: none;
        }

        tr {
            padding-block: 0.75rem;
            border-block-end: 1px solid var(--line);
        }

        .box :global(:is(tbody th, td)) {
            display: block;
            padding: 0.125rem 0;
            border: 0;
        }

        .box :global(td[data-label]::before) {
            content: attr(data-label) ': ';
            color: var(--quiet);
        }
    }
</style>

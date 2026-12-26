<script lang="ts">
    import { tick, type Snippet } from 'svelte';
    import { messageOf } from '#lib/api.ts';

    interface Props {
        title: string;
        /** The words on the button that does it. */
        action: string;
        /** Does it. The dialog stays open, with the message, on an error. */
        run: () => Promise<void>;
        danger?: boolean;
        children: Snippet;
    }

    const { title, action, run, danger = false, children }: Props = $props();
    const id = $props.id();

    /** Is not there any more when the work left the page. */
    let dialog = $state<HTMLDialogElement>();
    let open = $state(false);
    let busy = $state(false);
    let error = $state('');

    export async function show(): Promise<void> {
        open = true;
        error = '';
        await tick();
        dialog?.showModal();
    }

    async function submit(event: SubmitEvent) {
        event.preventDefault();
        if (busy) return;
        busy = true;
        error = '';
        try {
            await run();
            dialog?.close();
        } catch (failure) {
            error = messageOf(failure);
        } finally {
            busy = false;
        }
    }
</script>

<dialog
    bind:this={dialog}
    aria-labelledby="{id}-title"
    onclose={() => (open = false)}
>
    <!-- A new form at each opening forgets the errors of the last one. -->
    {#if open}
        <form onsubmit={submit}>
            <h1 id="{id}-title">{title}</h1>
            {@render children()}
            <p class="problem" role="alert">{error}</p>
            <div class="actions">
                <!-- A delete starts at the button that changes nothing. -->
                <!-- svelte-ignore a11y_autofocus -->
                <button
                    class="button quiet"
                    type="button"
                    autofocus={danger}
                    onclick={() => {
                        dialog?.close();
                    }}
                >
                    Cancel
                </button>
                <button
                    class={['button', { danger }]}
                    type="submit"
                    disabled={busy}
                >
                    {action}
                </button>
            </div>
        </form>
    {/if}
</dialog>

<style>
    dialog {
        box-sizing: border-box;
        width: min(32rem, 100vw - 2rem);
        max-height: calc(100dvh - 2rem);
        padding: 1.5rem;
        border: 1px solid var(--line);
        border-radius: 0.5rem;
        color: var(--text);
        background-color: var(--surface);
        overscroll-behavior: contain;
    }

    dialog::backdrop {
        overflow: hidden;
        overscroll-behavior: contain;
        background-color: rgb(0 0 0 / 50%);
    }

    h1 {
        margin-block-end: 1rem;
        font-size: 1.25rem;
    }

    .actions {
        justify-content: flex-end;
    }
</style>

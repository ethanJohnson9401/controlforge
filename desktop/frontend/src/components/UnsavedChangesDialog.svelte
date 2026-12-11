
<script lang="ts">
    import { onMount } from "svelte";

    interface Props {
        filename: string;
        onSave: () => void;
        onDiscard: () => void;
        onCancel: () => void;
    }

    let {
        filename,
        onSave,
        onDiscard,
        onCancel
    }: Props = $props();

    let dialog: HTMLDialogElement;

    onMount(() => {
        dialog.showModal();

        return () => dialog.close();
    });
</script>

<dialog
        bind:this={dialog}
        aria-labelledby="unsaved-title"
        oncancel={(event) => {
        event.preventDefault();
        onCancel();
    }}
>
    <section class="content">
        <h2 id="unsaved-title">
            Unsaved changes
        </h2>

        <p>
            Do you want to save your changes to
            <strong>{filename}</strong>?
        </p>

        <p class="warning">
            Your changes will be lost if you continue
            without saving.
        </p>

        <footer>
            <button onclick={onCancel}>
                Cancel
            </button>

            <button onclick={onDiscard}>
                Discard
            </button>

            <button
                    class="primary"
                    onclick={onSave}
            >
                Save
            </button>
        </footer>
    </section>
</dialog>

<style>
    dialog {
        width: min(440px, 90vw);
        padding: var(--space-xl);
        background: var(--bg-toolbar);
        color: inherit;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    dialog::backdrop {
        background: #0008;
    }

    .content {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
    }

    h2,
    p {
        margin: 0;
    }

    p {
        font-size: 14px;
    }

    .warning {
        color: var(--text-secondary);
        font-size: 13px;
    }

    footer {
        display: flex;
        justify-content: flex-end;
        gap: var(--space-sm);
        margin-top: var(--space-md);
    }

    .primary {
        background: var(--accent);
        color: #fff;
    }
</style>

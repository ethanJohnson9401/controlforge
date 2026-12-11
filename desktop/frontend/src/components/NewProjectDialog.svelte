
<script lang="ts">
    import { onMount } from "svelte";

    interface Props {
        onCreate: (name: string) => void;
        onClose: () => void;
    }

    let { onCreate, onClose }: Props = $props();

    let dialog: HTMLDialogElement;
    let name = $state("");

    let valid = $derived(
        name.trim().length > 0 &&
        name.trim() !== "." &&
        name.trim() !== ".." &&
        !/[\\/:*?"<>|]/.test(name)
    );

    onMount(() => {
        dialog.showModal();

        return () => dialog.close();
    });

    function submit(event: SubmitEvent) {
        event.preventDefault();

        if (valid) {
            onCreate(name.trim());
        }
    }
</script>

<dialog
        bind:this={dialog}
        oncancel={(event) => {
        event.preventDefault();
        onClose();
    }}
>
    <form onsubmit={submit}>
        <h2>New Project</h2>

        <p>Create a new ControlForge workspace.</p>

        <label for="project-name">
            Project name
        </label>

        <input
                id="project-name"
                bind:value={name}
                placeholder="LedController"
                autocomplete="off"
                required
        />

        <section class="template">
            <strong>Arduino Uno R4 WiFi</strong>
            <span>Basic LED controller</span>
        </section>

        <p>
            Select the project location on the next screen.
        </p>

        <footer>
            <button type="button" onclick={onClose}>
                Cancel
            </button>

            <button type="submit" disabled={!valid}>
                Continue
            </button>
        </footer>
    </form>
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

    form {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
    }

    h2,
    p {
        margin: 0;
    }

    p {
        color: var(--text-secondary);
        font-size: 13px;
    }

    input {
        width: 100%;
        box-sizing: border-box;
        padding: var(--space-md);
        color: inherit;
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    input:focus {
        outline: 1px solid var(--accent);
    }

    .template {
        display: flex;
        flex-direction: column;
        gap: var(--space-xs);
        padding: var(--space-md);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .template span {
        font-size: 12px;
        color: var(--text-secondary);
    }

    footer {
        display: flex;
        justify-content: flex-end;
        gap: var(--space-sm);
    }

    button:disabled {
        opacity: 0.5;
    }
</style>

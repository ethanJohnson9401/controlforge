<script lang="ts">
    import { onMount } from "svelte";

    interface Props {
        onClose: () => void;
    }

    let { onClose }: Props = $props();

    let dialog: HTMLDialogElement;

    onMount(() => {
        dialog.showModal();
    });
</script>

<dialog
        bind:this={dialog}
        onclose={onClose}
        aria-labelledby="about-title"
>
    <div class="content">
        <h1 id="about-title">ControlForge</h1>

        <p class="version">Version 0.1.0-dev</p>

        <p>
            Structured Text Development Environment
        </p>

        <p class="description">
            Develop industrial control logic
            for Arduino-compatible hardware.
        </p>

        <hr />

        <p>Developed by Ethan Johnson</p>

        <p class="description">
            Licensed under PolyForm Noncommercial 1.0.0
        </p>

        <form method="dialog">
            <button type="submit">Close</button>
        </form>
    </div>
</dialog>

<style>
    dialog {
        width: 420px;
        max-width: 90vw;
        padding: 0;
        background: var(--bg-sidebar);
        color: var(--text-primary);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-md);
        box-shadow: 0 12px 40px #0006;
    }

    dialog::backdrop {
        background: #0008;
    }

    .content {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
        padding: var(--space-xl);
    }

    h1 {
        margin: 0;
        font-size: 26px;
    }

    p {
        margin: 0;
    }

    .version {
        color: var(--accent);
    }

    .description {
        color: var(--text-secondary);
        line-height: 1.5;
    }

    hr {
        width: 100%;
        border: none;
        border-top: 1px solid var(--border-color);
    }

    form {
        display: flex;
        justify-content: flex-end;
        margin-top: var(--space-md);
    }
</style>


<script lang="ts">
    import { onMount } from "svelte";

    import type {
        FirmwareBuildResult
    } from "../services/firmware";

    interface Props {
        result: FirmwareBuildResult;
        onClose: () => void;
    }

    let { result, onClose }: Props = $props();

    let dialog: HTMLDialogElement;
    let outputArea: HTMLTextAreaElement;

    let copyStatus = $state("");

    let duration = $derived(
        (result.durationMs / 1000).toFixed(2)
    );

    let output = $derived(
        [
            result.log,
            ...(result.errors ?? [])
        ]
            .filter(Boolean)
            .join("\n")
        || "No compiler output available."
    );

    onMount(() => {
        dialog.showModal();

        return () => dialog.close();
    });

    function selectOutput() {
        outputArea?.focus();
        outputArea?.select();
    }

    async function copyLog() {
        try {
            await navigator.clipboard.writeText(output);

            copyStatus = "Copied to clipboard.";
        } catch {
            selectOutput();

            copyStatus =
                "Clipboard unavailable. Press Ctrl+C to copy.";
        }
    }
</script>

<dialog
        bind:this={dialog}
        aria-labelledby="firmware-title"
        oncancel={(event) => {
        event.preventDefault();
        onClose();
    }}
>
    <div class="container">
        <header>
            <h2 id="firmware-title">
                Firmware Build Results
            </h2>

            <p>
                Arduino CLI compilation results and artifacts.
            </p>
        </header>

        <section
                class="summary"
                class:successful={result.success}
                class:failed={!result.success}
        >
            <strong>
                {result.success
                    ? "Firmware compiled successfully"
                    : "Firmware compilation failed"}
            </strong>

            {#if result.boardName}
                <div class="board-details">
                    <span>{result.boardName}</span>
                    <span>{result.fqbn}</span>
                </div>
            {/if}
        </section>

        <div class="metrics">
            <div class="metric">
                <span>Compilation duration</span>

                <strong>
                    {result.durationMs > 0
                        ? `${duration} s`
                        : "Not available"}
                </strong>
            </div>

            <div class="metric">
                <span>Build status</span>

                <strong
                        class:successful={result.success}
                        class:failed={!result.success}
                >
                    {result.success
                        ? "Successful"
                        : "Failed"}
                </strong>
            </div>
        </div>

        {#if result.errors?.length}
            <section class="errors">
                <h3>Build diagnostics</h3>

                <ul>
                    {#each result.errors as error}
                        <li>{error}</li>
                    {/each}
                </ul>
            </section>
        {/if}

        <section class="output">
            <label for="firmware-output">
                Compiler output
            </label>

            <textarea
                    id="firmware-output"
                    bind:this={outputArea}
                    value={output}
                    readonly
                    spellcheck={false}
                    wrap="off"
            ></textarea>
        </section>

        {#if result.sketchPath || result.artifactDirectory}
            <section class="artifacts">
                <h3>Build files</h3>

                {#if result.sketchPath}
                    <div class="artifact">
                        <span>Arduino sketch</span>
                        <code>{result.sketchPath}</code>
                    </div>
                {/if}

                {#if result.artifactDirectory}
                    <div class="artifact">
                        <span>Artifact directory</span>
                        <code>
                            {result.artifactDirectory}
                        </code>
                    </div>
                {/if}

                {#if result.logPath}
                    <div class="artifact">
                        <span>Build log</span>
                        <code>{result.logPath}</code>
                    </div>
                {/if}
            </section>
        {/if}

        <p class="notice">
            Firmware was built from the submitted editor
            contents. Source and hardware documents
            have not been automatically saved.
        </p>

        <footer>
            <span class="copy-status" role="status">
                {copyStatus}
            </span>

            <button onclick={selectOutput}>
                Select All
            </button>

            <button onclick={copyLog}>
                Copy Log
            </button>

            <button
                    class="primary"
                    onclick={onClose}
            >
                Close
            </button>
        </footer>
    </div>
</dialog>

<style>
    dialog {
        width: min(1000px, 92vw);
        max-height: 90vh;
        box-sizing: border-box;
        padding: 0;
        overflow: auto;
        background: var(--bg-toolbar);
        color: inherit;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    dialog::backdrop {
        background: #0008;
    }

    .container {
        display: flex;
        flex-direction: column;
        gap: var(--space-lg);
        padding: var(--space-xl);
    }

    h2, h3, p {
        margin: 0;
    }

    h2 {
        font-size: 20px;
    }

    h3 {
        font-size: 14px;
    }

    header p {
        margin-top: var(--space-sm);
        color: var(--text-secondary);
        font-size: 13px;
    }

    .summary,
    .errors {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .successful {
        color: #81c995;
    }

    .failed,
    .errors {
        color: #e57373;
    }

    .board-details {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-lg);
        color: var(--text-secondary);
        font-size: 12px;
    }

    .metrics {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: var(--space-md);
    }

    .metric {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .metric span {
        color: var(--text-secondary);
        font-size: 12px;
    }

    .metric strong {
        font-size: 18px;
    }

    .errors ul {
        margin: 0;
        padding-left: 20px;
        font-size: 13px;
        overflow-wrap: anywhere;
    }

    .output {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
    }

    .output label {
        font-size: 13px;
    }

    textarea {
        width: 100%;
        height: min(32vh, 400px);
        min-height: 150px;
        box-sizing: border-box;
        padding: var(--space-md);
        color: inherit;
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-family: var(--font-code);
        font-size: 13px;
        line-height: 1.5;
        resize: vertical;
    }

    .artifacts {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
    }

    .artifact {
        display: flex;
        flex-direction: column;
        gap: var(--space-xs);
    }

    .artifact span {
        color: var(--text-secondary);
        font-size: 12px;
    }

    .artifact code {
        padding: var(--space-sm);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-family: var(--font-code);
        font-size: 12px;
        overflow-wrap: anywhere;
        user-select: text;
    }

    .notice {
        color: var(--text-secondary);
        font-size: 12px;
        line-height: 1.5;
    }

    footer {
        display: flex;
        align-items: center;
        justify-content: flex-end;
        flex-wrap: wrap;
        gap: var(--space-sm);
    }

    .copy-status {
        flex: 1;
        color: var(--text-secondary);
        font-size: 12px;
    }

    .primary {
        background: var(--accent);
        color: white;
    }
</style>

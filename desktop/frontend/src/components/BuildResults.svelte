
<script lang="ts">
    import { onMount } from "svelte";

    import type {
        CompilationResult
    } from "../services/compiler";

    interface Props {
        result: CompilationResult;
        onClose: () => void;
    }

    let { result, onClose }: Props = $props();

    let dialog: HTMLDialogElement;
    let outputArea = $state<HTMLTextAreaElement>();

    let activeTab = $state<"code" | "pinout">("code");
    let copyStatus = $state("");

    let content = $derived(
        activeTab === "code"
            ? result.output
            : result.pinout
    );

    onMount(() => {
        dialog.showModal();

        return () => dialog.close();
    });

    function selectTab(tab: "code" | "pinout") {
        activeTab = tab;
        copyStatus = "";
    }

    function selectOutput() {
        outputArea?.focus();
        outputArea?.select();
    }

    async function copyOutput() {
        try {
            await navigator.clipboard.writeText(content);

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
        aria-labelledby="build-title"
        oncancel={(event) => {
        event.preventDefault();
        onClose();
    }}
>
    <div class="container">
        <header>
            <div>
                <h2 id="build-title">
                    Generation Results
                </h2>

                <p>
                    Generated Arduino source and hardware pinout.
                </p>
            </div>
        </header>

        {#if result.success}
            <section class="summary">
                <strong class="success">
                    Arduino code generated successfully
                </strong>

                <div class="board-details">
                    <span>{result.boardName}</span>
                    <span>{result.fqbn}</span>
                </div>
            </section>

            <div class="tabs">
                <button
                        class:active={activeTab === "code"}
                        aria-pressed={activeTab === "code"}
                        onclick={() => selectTab("code")}
                >
                    Arduino C++
                </button>

                <button
                        class:active={activeTab === "pinout"}
                        aria-pressed={activeTab === "pinout"}
                        onclick={() => selectTab("pinout")}
                >
                    Pinout Report
                </button>
            </div>

            <section class="output">
                <div class="output-header">
                    <label for="generated-output">
                        {activeTab === "code"
                            ? "Generated Arduino Source"
                            : "Hardware Pinout Report"}
                    </label>

                    <span>Read only</span>
                </div>

                <textarea
                        id="generated-output"
                        bind:this={outputArea}
                        value={content}
                        readonly
                        spellcheck={false}
                        wrap="off"
                ></textarea>
            </section>

            <div class="notice">
                Generated from the current editor contents,
                including unsaved changes.
                No project files have been modified.
            </div>

            <footer>
                <span
                        class="copy-status"
                        role="status"
                >
                    {copyStatus}
                </span>

                <button onclick={selectOutput}>
                    Select All
                </button>

                <button onclick={copyOutput}>
                    Copy
                </button>

                <button
                        class="primary"
                        onclick={onClose}
                >
                    Close
                </button>
            </footer>

        {:else}
            <section class="failure">
                <strong>Code generation failed</strong>

                <ul>
                    {#each result.errors ?? [] as error}
                        <li>{error}</li>
                    {/each}
                </ul>
            </section>

            <footer>
                <button onclick={onClose}>
                    Close
                </button>
            </footer>
        {/if}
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

    h2, p {
        margin: 0;
    }

    h2 {
        font-size: 20px;
    }

    header p {
        margin-top: var(--space-sm);
        color: var(--text-secondary);
        font-size: 13px;
    }

    .summary {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .success {
        color: #81c995;
        font-size: 14px;
    }

    .board-details {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-lg);
        color: var(--text-secondary);
        font-size: 12px;
    }

    .tabs {
        display: flex;
        gap: var(--space-sm);
    }

    .tabs button.active {
        background: var(--bg-selection);
        border-color: var(--accent);
    }

    .output {
        display: flex;
        flex-direction: column;
        min-width: 0;
        gap: var(--space-sm);
    }

    .output-header {
        display: flex;
        justify-content: space-between;
        gap: var(--space-md);
        font-size: 13px;
    }

    .output-header span {
        color: var(--text-secondary);
        font-size: 12px;
    }

    textarea {
        width: 100%;
        height: min(48vh, 500px);
        min-height: 180px;
        box-sizing: border-box;
        padding: var(--space-md);
        font-family: var(--font-code);
        font-size: 13px;
        line-height: 1.5;
        resize: none;
        color: inherit;
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    textarea:focus {
        outline: 1px solid var(--accent);
    }

    .notice {
        color: var(--text-secondary);
        font-size: 12px;
        line-height: 1.5;
    }

    .failure {
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        color: #e57373;
    }

    .failure li {
        margin-bottom: var(--space-sm);
        overflow-wrap: anywhere;
    }

    footer {
        display: flex;
        align-items: center;
        justify-content: flex-end;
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

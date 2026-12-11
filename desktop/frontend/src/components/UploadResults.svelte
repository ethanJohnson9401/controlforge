
<script lang="ts">
    import { onMount } from "svelte";

    import type {
        FirmwareUploadResult
    } from "../services/firmware";

    interface Props {
        result: FirmwareUploadResult;
        onClose: () => void;
    }

    let { result, onClose }: Props = $props();

    let dialog: HTMLDialogElement;
    let outputArea: HTMLTextAreaElement;

    let activeTab =
        $state<"build" | "upload">("upload");

    let copyStatus = $state("");

    let output = $derived(
        activeTab === "build"
            ? result.buildLog || "No build output available."
            : result.uploadLog || "No upload output available."
    );

    let hasErrors = $derived(
        (result.errors?.length ?? 0) > 0
    );

    let title = $derived(
        result.success
            ? hasErrors
                ? "Firmware uploaded with warnings"
                : "Firmware uploaded successfully"
            : result.buildSucceeded
                ? "Firmware upload failed"
                : "Build and upload did not complete"
    );

    onMount(() => {
        if (!result.buildSucceeded) {
            activeTab = "build";
        }

        dialog.showModal();

        return () => dialog.close();
    });

    function formatDuration(milliseconds: number) {
        if (milliseconds <= 0) {
            return "Not available";
        }

        return `${(milliseconds / 1000).toFixed(2)} s`;
    }

    function selectTab(tab: "build" | "upload") {
        activeTab = tab;
        copyStatus = "";
    }

    function selectOutput() {
        outputArea?.focus();
        outputArea?.select();
    }

    async function copyOutput() {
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
        aria-labelledby="upload-results-title"
        oncancel={(event) => {
    event.preventDefault();
    onClose();
  }}
>
    <div class="container">
        <header>
            <h2 id="upload-results-title">
                Firmware Upload Results
            </h2>

            <p>
                Compilation and device programming results.
            </p>
        </header>

        <div class="content">
            <section
                    class="summary"
                    class:successful={result.success && !hasErrors}
                    class:warning={result.success && hasErrors}
                    class:failed={!result.success}
            >
                <strong>{title}</strong>

                <div class="board-details">
                    {#if result.boardName}
                        <span>{result.boardName}</span>
                    {/if}

                    {#if result.fqbn}
                        <span>{result.fqbn}</span>
                    {/if}

                    {#if result.port}
                        <span>{result.port}</span>
                    {/if}
                </div>
            </section>

            <div class="metrics">
                <div class="metric">
                    <span>Firmware build</span>

                    <strong
                            class:successful={result.buildSucceeded}
                            class:failed={!result.buildSucceeded}
                    >
                        {result.buildSucceeded
                            ? "Successful"
                            : "Not completed"}
                    </strong>

                    <span>
            {formatDuration(result.buildDurationMs)}
          </span>
                </div>

                <div class="metric">
                    <span>Firmware upload</span>

                    <strong
                            class:successful={result.success}
                            class:failed={!result.success}
                    >
                        {result.success
                            ? "Successful"
                            : "Not completed"}
                    </strong>

                    <span>
            {formatDuration(result.uploadDurationMs)}
          </span>
                </div>
            </div>

            {#if hasErrors}
                <section class="diagnostics">
                    <h3>
                        {result.success
                            ? "Warnings"
                            : "Diagnostics"}
                    </h3>

                    <ul>
                        {#each result.errors ?? [] as error}
                            <li>{error}</li>
                        {/each}
                    </ul>
                </section>
            {/if}

            <div class="tabs">
                <button
                        class:active={activeTab === "build"}
                        aria-pressed={activeTab === "build"}
                        onclick={() => selectTab("build")}
                >
                    Build Log
                </button>

                <button
                        class:active={activeTab === "upload"}
                        aria-pressed={activeTab === "upload"}
                        onclick={() => selectTab("upload")}
                >
                    Upload Log
                </button>
            </div>

            <section class="output">
                <label for="upload-output">
                    {activeTab === "build"
                        ? "Arduino compiler output"
                        : "Arduino uploader output"}
                </label>

                <textarea
                        id="upload-output"
                        bind:this={outputArea}
                        value={output}
                        readonly
                        spellcheck={false}
                        wrap="off"
                ></textarea>
            </section>

            {#if result.artifactDirectory}
                <section class="artifacts">
                    <h3>Generated files</h3>

                    <div class="artifact">
                        <span>Artifact directory</span>

                        <code>
                            {result.artifactDirectory}
                        </code>
                    </div>

                    {#if result.sketchPath}
                        <div class="artifact">
                            <span>Arduino sketch</span>
                            <code>{result.sketchPath}</code>
                        </div>
                    {/if}

                    {#if result.buildLogPath}
                        <div class="artifact">
                            <span>Build log</span>
                            <code>{result.buildLogPath}</code>
                        </div>
                    {/if}

                    {#if result.uploadLogPath}
                        <div class="artifact">
                            <span>Upload log</span>
                            <code>{result.uploadLogPath}</code>
                        </div>
                    {/if}
                </section>
            {/if}

            {#if result.success}
                <p class="notice">
                    Arduino CLI reported a successful upload.
                    Verify the physical hardware behaves as
                    expected before using it in an application.
                </p>
            {/if}
        </div>

        <footer>
      <span class="copy-status" role="status">
        {copyStatus}
      </span>

            <button onclick={selectOutput}>
                Select All
            </button>

            <button onclick={copyOutput}>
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
        overflow: hidden;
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
        max-height: 88vh;
        box-sizing: border-box;
    }

    header {
        flex-shrink: 0;
        padding: var(--space-xl);
        border-bottom: 1px solid var(--border-color);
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

    .content {
        display: flex;
        flex-direction: column;
        gap: var(--space-lg);
        min-height: 0;
        overflow: auto;
        padding: var(--space-xl);
    }

    .summary,
    .diagnostics {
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

    .warning {
        color: #e5b85c;
    }

    .failed {
        color: #e57373;
    }

    .board-details {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-md);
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
        font-size: 16px;
    }

    .diagnostics ul {
        margin: 0;
        padding-left: 20px;
        font-size: 13px;
        overflow-wrap: anywhere;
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
        gap: var(--space-sm);
        flex-shrink: 0;
    }

    .output label {
        font-size: 13px;
    }

    textarea {
        width: 100%;
        height: 220px;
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
        font-size: 12px;
        color: var(--text-secondary);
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
        flex-shrink: 0;
        padding: var(--space-lg);
        border-top: 1px solid var(--border-color);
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

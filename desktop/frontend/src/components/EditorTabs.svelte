<script lang="ts">
    import {
        documentIcon,
        isDocumentModified
    } from "../types/document";

    import type {
        DocumentKind,
        EditorDocument
    } from "../types/document";

    interface Props {
        documents: EditorDocument[];
        active: DocumentKind;
        disabled?: boolean;
        onSelect: (kind: DocumentKind) => void;
    }

    let {
        documents,
        active,
        disabled = false,
        onSelect
    }: Props = $props();
</script>

<div class="tab-bar">
    {#each documents as document (document.kind)}
        <button
                class="tab"
                class:active={active === document.kind}
                aria-pressed={active === document.kind}
                disabled={disabled}
                title={document.path}
                onclick={() => onSelect(document.kind)}
        >
            <span class="file-icon">
                {documentIcon(document.kind)}
            </span>

            <span class="filename">
                {document.filename}
            </span>

            {#if isDocumentModified(document)}
                <span
                        class="modified"
                        title="Document modified"
                        aria-label="Document modified"
                ></span>
            {/if}
        </button>
    {/each}
</div>

<style>
    .tab-bar {
        display: flex;
        flex-shrink: 0;
        background: var(--bg-sidebar);
        border-bottom: 1px solid var(--border-color);
        min-height: 36px;
        overflow-x: auto;
    }

    .tab {
        display: flex;
        align-items: center;
        gap: var(--space-sm);
        padding: var(--space-sm) var(--space-lg);
        min-width: 130px;
        border: none;
        border-right: 1px solid var(--border-color);
        border-top: 2px solid transparent;
        border-radius: 0;
        background: transparent;
        font-size: 13px;
        white-space: nowrap;
    }

    .tab:hover:not(:disabled) {
        background: var(--bg-hover);
    }

    .active {
        background: var(--bg-workspace);
        border-top-color: var(--accent);
    }

    .file-icon {
        color: var(--accent);
        font-size: 11px;
        font-weight: 600;
    }

    .filename {
        flex: 1;
    }

    .modified {
        width: 8px;
        height: 8px;
        border-radius: 50%;
        background: var(--text-secondary);
    }
</style>
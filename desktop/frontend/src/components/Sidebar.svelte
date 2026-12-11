<script lang="ts">
    import type { ProjectInfo } from "../services/project";

    import {
        documentIcon,
        isDocumentModified
    } from "../types/document";

    import type {
        DocumentKind,
        EditorDocument
    } from "../types/document";

    interface Props {
        width: number;
        project: ProjectInfo | null;
        documents: EditorDocument[];
        active: DocumentKind;
        disabled?: boolean;
        onSelect: (kind: DocumentKind) => void;
    }

    let {
        width,
        project,
        documents,
        active,
        disabled = false,
        onSelect
    }: Props = $props();

    function filename(path: string): string {
        return path.split(/[\\/]/).pop() || path;
    }
</script>

<aside class="sidebar" style:width={`${width}px`}>
    <header>PROJECT EXPLORER</header>

    {#if project}
        <div class="project" title={project.root}>
            <span class="folder-icon">▾</span>
            <span>{project.name}</span>
        </div>

        {#each documents as document (document.kind)}
            <button
                    class="file"
                    class:selected={active === document.kind}
                    aria-pressed={active === document.kind}
                    disabled={disabled}
                    title={document.path}
                    onclick={() => onSelect(document.kind)}
            >
                <span class="file-icon">
                    {documentIcon(document.kind)}
                </span>

                <span>{document.filename}</span>

                {#if isDocumentModified(document)}
                    <span class="modified">●</span>
                {/if}
            </button>
        {/each}

        <div class="file inactive">
            <span class="file-icon">JSON</span>
            <span>{filename(project.configPath)}</span>
        </div>
    {:else}
        <div class="empty">
            No project opened.
        </div>
    {/if}
</aside>

<style>
    .sidebar {
        flex-shrink: 0;
        min-height: 0;
        overflow: auto;
        background: var(--bg-sidebar);
    }

    header {
        padding: var(--space-lg);
        font-size: 11px;
        font-weight: 600;
        color: var(--text-secondary);
        letter-spacing: 0.5px;
    }

    .project,
    .file {
        display: flex;
        align-items: center;
        gap: var(--space-sm);
        padding: var(--space-sm) var(--space-lg);
        overflow-wrap: anywhere;
    }

    .project {
        font-weight: 600;
    }

    .file {
        width: 100%;
        padding-left: 36px;
        text-align: left;
        border: none;
        border-radius: 0;
        background: transparent;
    }

    button.file:hover:not(:disabled) {
        background: var(--bg-hover);
    }

    .selected {
        background: var(--bg-selection);
    }

    .inactive {
        opacity: 0.65;
    }

    .folder-icon {
        color: var(--text-secondary);
    }

    .file-icon {
        color: var(--accent);
        font-size: 11px;
        font-weight: 600;
    }

    .modified {
        margin-left: auto;
        color: var(--text-secondary);
        font-size: 10px;
    }

    .empty {
        padding: var(--space-lg);
        color: var(--text-secondary);
        font-size: 13px;
    }
</style>
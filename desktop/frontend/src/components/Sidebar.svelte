
<script lang="ts">
    import type { ProjectInfo } from "../services/project";

    interface Props {
        width: number;
        project?: ProjectInfo | null;
    }

    let {
        width,
        project = null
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

        <div class="file selected">
            <span class="file-icon">ST</span>
            <span>{filename(project.entryPointPath)}</span>
        </div>

        <div class="file inactive">
            <span class="file-icon">YML</span>
            <span>{filename(project.hardwareConfigPath)}</span>
        </div>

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
        padding-left: 36px;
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

    .empty {
        padding: var(--space-lg);
        color: var(--text-secondary);
        font-size: 13px;
    }
</style>

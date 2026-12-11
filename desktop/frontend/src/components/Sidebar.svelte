<script lang="ts">
    interface Props {
        width: number;
    }

    let { width }: Props = $props();
</script>

<aside class="sidebar" style:width={`${width}px`}>
    <header>PROJECT EXPLORER</header>

    <div class="project">
        <span class="folder-icon">▾</span>
        <span>LedController</span>
    </div>

    <div class="file selected">
        <span class="file-icon">ST</span>
        <span>main.st</span>
    </div>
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

    .folder-icon {
        color: var(--text-secondary);
    }

    .file-icon {
        color: var(--accent);
        font-size: 11px;
        font-weight: 600;
    }
</style>

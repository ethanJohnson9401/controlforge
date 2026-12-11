<script lang="ts">
    interface Props {
        filename: string;
        modified: boolean;
    }

    let { filename, modified }: Props = $props();
</script>

<div class="tab-bar">
    <div class="tab active">
        <span class="file-icon">ST</span>

        <span class="filename">{filename}</span>

        {#if modified}
            <span
                    class="modified"
                    title="Source modified"
                    aria-label="Source modified"
            ></span>
        {/if}
    </div>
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
        border-right: 1px solid var(--border-color);
        font-size: 13px;
        white-space: nowrap;
    }

    .active {
        background: var(--bg-workspace);
        border-top: 2px solid var(--accent);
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

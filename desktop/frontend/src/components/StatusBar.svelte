<script lang="ts">
    interface Props {
        validating: boolean;
        hasValidated: boolean;
        success: boolean;
        errorCount: number;
        needsValidation: boolean;
    }

    let {
        validating,
        hasValidated,
        success,
        errorCount,
        needsValidation
    }: Props = $props();
</script>

<footer class="status-bar">
    <div class="status">
        {#if validating}
            <span class="warning">Validating...</span>
        {:else if needsValidation}
            <span class="warning">Source changed — validation required</span>
        {:else if !hasValidated}
            <span>Ready</span>
        {:else if success}
            <span class="success">Validation successful</span>
        {:else}
            <span class="error">
                Validation failed ({errorCount} {errorCount === 1 ? "error" : "errors"})
            </span>
        {/if}
    </div>

    <div class="information">
        <span>Structured Text</span>
        <span>UTF-8</span>
        <span>v0.1.0-dev</span>
    </div>
</footer>

<style>
    .status-bar {
        display: flex;
        align-items: center;
        justify-content: space-between;
        flex-shrink: 0;
        padding: var(--space-xs) var(--space-md);
        background: var(--bg-toolbar);
        border-top: 1px solid var(--border-color);
        font-size: 12px;
    }

    .information {
        display: flex;
        gap: var(--space-lg);
        color: var(--text-secondary);
    }

    .success {
        color: var(--success);
    }

    .warning {
        color: var(--warning);
    }

    .error {
        color: var(--error);
    }
</style>

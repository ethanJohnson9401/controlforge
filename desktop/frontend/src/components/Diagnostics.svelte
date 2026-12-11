<script lang="ts">
    interface Props {
        errors: string[];
        success: boolean;
        validating: boolean;
        hasValidated: boolean;
        height: number;
    }

    let {
        errors,
        success,
        validating,
        hasValidated,
        height
    }: Props = $props();
</script>

<section class="diagnostics" style:height={`${height}px`}>
    <header>
        <span>Diagnostics</span>
        <span class="count">{errors.length} Errors</span>
    </header>

    <div class="content" aria-live="polite">
        {#if validating}
            <p class="muted">Validating source...</p>
        {:else if !hasValidated}
            <p class="muted">No validation performed yet.</p>
        {:else if success}
            <p class="success">Validation successful!</p>
        {:else}
            <p class="error">Validation failed.</p>

            <ul>
                {#each errors as error}
                    <li>{error}</li>
                {/each}
            </ul>
        {/if}
    </div>
</section>

<style>
    .diagnostics {
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
        min-height: 0;
        overflow: hidden;
        background: var(--bg-sidebar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    header {
        display: flex;
        justify-content: space-between;
        padding: var(--space-md);
        background: var(--bg-toolbar);
        border-bottom: 1px solid var(--border-color);
        font-weight: 600;
        flex-shrink: 0;
    }

    .content {
        flex: 1;
        min-height: 0;
        padding: var(--space-md);
        overflow: auto;
    }

    .count,
    .muted {
        color: var(--text-secondary);
    }

    .success {
        color: var(--success);
    }

    .error,
    li {
        color: var(--error);
    }

    p {
        margin: 0;
    }

    ul {
        padding-left: var(--space-xl);
    }
</style>

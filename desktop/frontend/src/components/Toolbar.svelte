<script lang="ts">
    interface Props {
        validating: boolean;
        onValidate: () => void;
    }

    let { validating, onValidate }: Props = $props();
</script>

<header class="toolbar">
    <div class="brand">ControlForge</div>

    <button
            onclick={onValidate}
            disabled={validating}
    >
        {validating ? "Validating..." : "Validate"}
    </button>
</header>

<style>
    .toolbar {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: var(--space-sm) var(--space-lg);
        background: var(--bg-toolbar);
        border-bottom: 1px solid var(--border-color);
    }

    .brand {
        font-size: 16px;
        font-weight: 600;
    }
</style>

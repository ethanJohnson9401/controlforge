
<script lang="ts">
    interface Props {
        validating: boolean;
        busy: boolean;
        hasProject: boolean;
        modified: boolean;

        onNew: () => void;
        onOpen: () => void;
        onSave: () => void;
        onValidate: () => void;
    }

    let {
        validating,
        busy,
        hasProject,
        modified,
        onNew,
        onOpen,
        onSave,
        onValidate
    }: Props = $props();
</script>

<header class="toolbar">
    <div class="brand">ControlForge</div>

    <div class="actions">
        <button
                onclick={onNew}
                disabled={busy || validating}
        >
            New
        </button>

        <button
                onclick={onOpen}
                disabled={busy || validating}
        >
            Open
        </button>

        <button
                onclick={onSave}
                disabled={
                !hasProject ||
                !modified ||
                busy ||
                validating
            }
        >
            Save
        </button>

        <button
                onclick={onValidate}
                disabled={
                !hasProject ||
                validating ||
                busy
            }
        >
            {validating ? "Validating..." : "Validate"}
        </button>
    </div>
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

    .actions {
        display: flex;
        gap: var(--space-sm);
    }

    button:disabled {
        opacity: 0.5;
    }
</style>

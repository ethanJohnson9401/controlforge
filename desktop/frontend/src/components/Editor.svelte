<script lang="ts">
    interface Props {
        source: string;
        language?: string;
        readonly?: boolean;
    }

    let {
        source = $bindable(),
        language = "Structured Text",
        readonly = false
    }: Props = $props();
</script>

<section class="editor">
    <label for="source">
        {language} Source
    </label>

    <textarea
            id="source"
            bind:value={source}
            spellcheck={false}
            readonly={readonly}
    ></textarea>
</section>

<style>
    .editor {
        display: flex;
        flex-direction: column;
        flex: 1;
        min-height: 0;
        min-width: 0;
        gap: var(--space-sm);
    }

    textarea {
        flex: 1;
        width: 100%;
        min-height: 0;
        font-family: var(--font-code);
        font-size: 14px;
        padding: var(--space-md);
        resize: none;
        line-height: 1.5;
        tab-size: 4;
    }
</style>
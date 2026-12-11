
<script lang="ts">
    import { tick } from "svelte";

    import PhysicalWiringView from "./PhysicalWiringView.svelte";
    import SchematicView from "./SchematicView.svelte";

    import {
        exportFormats,
        createNetlistExport,
        createBOMExport,
        createConnectionExport,
        createSVGExport,
        saveExport
    } from "../services/circuitExport";

    import type {
        ExportFormat,
        ExportDocument,
        ExportContext
    } from "../services/circuitExport";

    import type {
        CircuitResult,
        CircuitPolicy
    } from "../services/circuit";

    interface Props {
        projectName: string;
        result: CircuitResult;
        policy: CircuitPolicy;
        disabled?: boolean;
        onBusyChange?: (busy: boolean) => void;
    }

    let {
        projectName,
        result,
        policy,
        disabled = false,
        onBusyChange
    }: Props = $props();

    let format =
        $state<ExportFormat>("physical-svg");

    let busy = $state(false);

    let status = $state("");

    let failed = $state(false);

    let renderFormat = $state<
        "physical-svg" |
        "schematic-svg" |
        null
    >(null);

    let renderContainer =
        $state<HTMLDivElement>();

    let selectedFormat = $derived(
        exportFormats.find(
            item => item.id === format
        )
    );

    async function exportCircuit() {
        if (busy || disabled) {
            return;
        }

        busy = true;
        onBusyChange?.(true);

        status = "";
        failed = false;

        const context: ExportContext = {
            projectName,
            result,
            policy
        };

        const submittedFormat = format;

        try {
            let output: ExportDocument;

            switch (submittedFormat) {
                case "netlist-json":
                    output =
                        createNetlistExport(context);
                    break;

                case "bom-csv":
                    output =
                        createBOMExport(context);
                    break;

                case "connections-txt":
                    output =
                        createConnectionExport(context);
                    break;

                case "physical-svg":
                case "schematic-svg": {
                    renderFormat = submittedFormat;

                    await tick();

                    const svg =
                        renderContainer?.querySelector("svg");

                    if (!svg) {
                        throw new Error(
                            "Unable to render export SVG."
                        );
                    }

                    output = createSVGExport(
                        context,
                        submittedFormat,
                        svg
                    );

                    renderFormat = null;

                    break;
                }

                default:
                    throw new Error(
                        "Unsupported export format."
                    );
            }

            const saved = await saveExport(output);

            if (saved.cancelled) {
                status = "Export cancelled.";

            } else if (saved.saved) {
                status =
                    `Saved ${saved.bytes} bytes to ${saved.path}`;

            } else {
                throw new Error(
                    "The file was not saved."
                );
            }

        } catch (cause) {
            failed = true;

            status = cause instanceof Error
                ? cause.message
                : String(cause);

        } finally {
            renderFormat = null;
            busy = false;
            onBusyChange?.(false);
        }
    }
</script>

<section class="export-panel">
    <div class="heading">
        <strong>Export circuit</strong>

        <span>
            Export the current generated circuit
            without regenerating it.
        </span>
    </div>

    <div class="controls">
        <label>
            Export format

            <select
                    bind:value={format}
                    disabled={disabled || busy}
            >
                {#each exportFormats as item (item.id)}
                    <option value={item.id}>
                        {item.label}
                    </option>
                {/each}
            </select>
        </label>

        <button
                type="button"
                onclick={exportCircuit}
                disabled={disabled || busy}
        >
            {busy ? "Exporting..." : "Export..."}
        </button>
    </div>

    {#if selectedFormat}
        <p>{selectedFormat.description}</p>
    {/if}

    {#if disabled}
        <p class="notice">
            Regenerate using the current electrical
            constraints before exporting.
        </p>
    {/if}

    {#if status}
        <p
                class:failed
                class="status"
                role="status"
        >
            {status}
        </p>
    {/if}
</section>

<!--
    These are clean, temporary renderers used only
    for SVG serialization.

    They are inaccessible to pointer and keyboard
    interaction and are not visible to the user.
-->

{#if renderFormat}
    <div
            class="export-render"
            bind:this={renderContainer}
            inert
            aria-hidden="true"
    >
        {#if renderFormat === "physical-svg" && result.physical}
            <PhysicalWiringView
                    scene={result.physical}
                    selectedComponentId=""
                    selectedNetId=""
            />

        {:else if renderFormat === "schematic-svg" && result.schematic}
            <SchematicView
                    scene={result.schematic}
                    selectedComponentId=""
                    selectedNetId=""
            />
        {/if}
    </div>
{/if}

<style>
    .export-panel {
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 12px;
    }

    .heading {
        display: flex;
        flex-direction: column;
        gap: 6px;
    }

    .heading span,
    p {
        color: var(--text-secondary);
        font-size: 11px;
    }

    .controls {
        display: flex;
        flex-wrap: wrap;
        align-items: end;
        gap: var(--space-md);
        margin-top: 14px;
    }

    label {
        display: flex;
        flex-direction: column;
        gap: 6px;
        flex: 1;
    }

    button,
    select {
        padding: 8px 12px;
        color: inherit;
        background: var(--bg-toolbar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 12px;
    }

    button:not(:disabled) {
        background: var(--accent);
        color: white;
        cursor: pointer;
    }

    button:disabled {
        opacity: 0.5;
    }

    .notice {
        color: #dfbc78;
    }

    .status {
        color: #81c995;
        overflow-wrap: anywhere;
    }

    .status.failed {
        color: #e57373;
    }

    .export-render {
        position: fixed;
        left: -100000px;
        top: 0;
        width: 1600px;
        pointer-events: none;
        visibility: hidden;
    }
</style>


<script lang="ts">
    import { onMount } from "svelte";

    import PhysicalWiringView from "./PhysicalWiringView.svelte";
    import SchematicView from "./SchematicView.svelte";
    import CircuitExportPanel from "./CircuitExportPanel.svelte";

    import {
        generateCircuit,
        hasCompleteCircuit
    } from "../services/circuit";

    import type {
        CircuitPolicy,
        CircuitResult
    } from "../services/circuit";

    import {
        parseConfiguration
    } from "../services/hardware";

    import {
        getBoardDetails
    } from "../services/board";

    import type {
        BoardDetails
    } from "../services/board";

    interface Props {
        projectName: string;
        source: string;
        hardware: string;
        onClose: () => void;
    }

    let {
        projectName,
        source,
        hardware,
        onClose
    }: Props = $props();

    type View =
        "physical" |
        "schematic" |
        "netlist" |
        "diagnostics" |
        "export";

    type NumericPolicyField =
        "maximumDriveVoltageMv" |
        "maximumSourceCurrentMa" |
        "maximumSinkCurrentMa" |
        "maximumPullCurrentMa" |
        "maximumPullResistanceOhm" |
        "resistorTolerancePercent";

    interface PolicyField {
        key: NumericPolicyField;
        label: string;
        unit: string;
        minimum: number;
        description: string;
    }

    const fields: PolicyField[] = [
        {
            key: "maximumDriveVoltageMv",
            label: "Maximum drive voltage",
            unit: "mV",
            minimum: 1,
            description:
                "Upper voltage bound under the intended operating conditions."
        },
        {
            key: "maximumSourceCurrentMa",
            label: "GPIO source current limit",
            unit: "mA",
            minimum: 1,
            description:
                "Verified maximum permitted current sourced by the GPIO."
        },
        {
            key: "maximumSinkCurrentMa",
            label: "GPIO sink current limit",
            unit: "mA",
            minimum: 1,
            description:
                "Verified maximum permitted current sunk by the GPIO."
        },
        {
            key: "maximumPullCurrentMa",
            label: "Maximum pull resistor current",
            unit: "mA",
            minimum: 1,
            description:
                "Maximum permitted current through an external bias resistor."
        },
        {
            key: "maximumPullResistanceOhm",
            label: "Maximum pull resistance",
            unit: "Ω",
            minimum: 1,
            description:
                "Upper resistance bound based on input leakage, thresholds and noise requirements."
        },
        {
            key: "resistorTolerancePercent",
            label: "Resistor tolerance",
            unit: "%",
            minimum: 0,
            description:
                "Tolerance of the resistor series selected for the circuit."
        }
    ];

    let dialog: HTMLDialogElement;

    let view = $state<View>("physical");

    let loading = $state(false);
    let exporting = $state(false);

    let loadingBoard = $state(true);

    let board =
        $state.raw<BoardDetails | null>(null);

    let boardError = $state("");

    let generationError = $state("");

    let result =
        $state.raw<CircuitResult | null>(null);

    let selectedComponentId = $state("");
    let selectedNetId = $state("");

    let showPolicy = $state(true);

    let policyValues = $state<
        Record<NumericPolicyField, number | undefined>
    >({
        maximumDriveVoltageMv: undefined,
        maximumSourceCurrentMa: undefined,
        maximumSinkCurrentMa: undefined,
        maximumPullCurrentMa: undefined,
        maximumPullResistanceOhm: undefined,
        resistorTolerancePercent: 5
    });

    let resistanceSeries = $state("E24");

    let submittedPolicy =
        $state<CircuitPolicy | null>(null);

    let policyConfirmed = $state(false);

    let disposed = false;

    const tabs: {
        id: View;
        label: string;
    }[] = [
        {
            id: "physical",
            label: "Physical wiring"
        },
        {
            id: "schematic",
            label: "Electrical schematic"
        },
        {
            id: "netlist",
            label: "Netlist"
        },
        {
            id: "diagnostics",
            label: "Diagnostics"
        },
        {
            id: "export",
            label: "Export"
        }
    ];

    let policyKey = $derived(
        JSON.stringify({
            ...policyValues,
            resistanceSeries
        })
    );

    let generatedPolicyKey = $state("");

    let policyChanged = $derived(
        result !== null &&
        policyKey !== generatedPolicyKey
    );

    let complete = $derived(
        result !== null &&
        hasCompleteCircuit(result)
    );

    let errorCount = $derived(
        (result?.errors.length ?? 0) +
        (generationError ? 1 : 0)
    );

    let warningCount = $derived(
        result?.warnings.length ?? 0
    );

    let selectedNet = $derived(
        result?.netlist?.nets.find(
            net => net.id === selectedNetId
        )
    );

    onMount(() => {
        dialog.showModal();

        void loadBoard();

        return () => {
            disposed = true;
            dialog.close();
        };
    });

    async function loadBoard() {
        loadingBoard = true;
        boardError = "";

        try {
            const configuration =
                await parseConfiguration(hardware);

            const details =
                await getBoardDetails(
                    configuration.board
                );

            if (!disposed) {
                board = details;
            }
        } catch (cause) {
            if (!disposed) {
                boardError = cause instanceof Error
                    ? cause.message
                    : String(cause);
            }
        } finally {
            if (!disposed) {
                loadingBoard = false;
            }
        }
    }

    function requestClose() {
        if (exporting) return;

        // Circuit generation is read-only.
        //
        // Closing discards the pending visual result;
        // it does not alter any project documents.
        onClose();
    }

    function createPolicy(): CircuitPolicy {
        for (const field of fields) {
            const value = policyValues[field.key];

            if (value === undefined) {
                continue;
            }

            if (
                !Number.isSafeInteger(value) ||
                value < field.minimum
            ) {
                throw new Error(
                    `${field.label} requires an integer of at least ${field.minimum}.`
                );
            }
        }

        if (
            policyValues.resistorTolerancePercent !== undefined &&
            policyValues.resistorTolerancePercent > 20
        ) {
            throw new Error(
                "Resistor tolerance must not exceed 20%."
            );
        }

        return {
            maximumDriveVoltageMv:
                policyValues.maximumDriveVoltageMv ?? 0,

            maximumSourceCurrentMa:
                policyValues.maximumSourceCurrentMa ?? 0,

            maximumSinkCurrentMa:
                policyValues.maximumSinkCurrentMa ?? 0,

            maximumPullCurrentMa:
                policyValues.maximumPullCurrentMa ?? 0,

            maximumPullResistanceOhm:
                policyValues.maximumPullResistanceOhm ?? 0,

            resistorTolerancePercent:
                policyValues.resistorTolerancePercent ?? 0,

            resistanceSeries:
                resistanceSeries as CircuitPolicy["resistanceSeries"]
        };
    }

    function updatePolicy(
        key: NumericPolicyField,
        value: string
    ) {
        policyValues[key] =
            value.trim() === ""
                ? undefined
                : Number(value);

        policyConfirmed = false;
    }

    function resetPolicy() {
        policyValues = {
            maximumDriveVoltageMv: undefined,
            maximumSourceCurrentMa: undefined,
            maximumSinkCurrentMa: undefined,
            maximumPullCurrentMa: undefined,
            maximumPullResistanceOhm: undefined,
            resistorTolerancePercent: 5
        };

        resistanceSeries = "E24";
        policyConfirmed = false;
    }

    async function generate() {
        if (loading || exporting || !policyConfirmed) {
            return;
        }

        loading = true;

        generationError = "";

        result = null;

        selectedComponentId = "";
        selectedNetId = "";

        submittedPolicy = null;

        try {
            const policy = createPolicy();

            const submittedKey = policyKey;

            const generated = await generateCircuit(
                source,
                hardware,
                policy
            );

            if (disposed) {
                return;
            }

            submittedPolicy = policy;
            generatedPolicyKey = submittedKey;
            result = generated;

            if (!hasCompleteCircuit(generated)) {
                if (generated.errors.length === 0) {
                    generationError =
                        "The backend did not produce a complete circuit.";
                }

                view = "diagnostics";
                return;
            }

            view = "physical";

            showPolicy = false;
        } catch (cause) {
            if (!disposed) {
                generationError =
                    cause instanceof Error
                        ? cause.message
                        : String(cause);

                view = "diagnostics";
            }
        } finally {
            if (!disposed) {
                loading = false;
            }
        }
    }

    function endpointLabel(
        ownerId: string,
        terminalId: string
    ): string {
        const symbol =
            result?.schematic?.symbols.find(
                item => item.id === ownerId
            );

        return `${symbol?.reference ?? ownerId}.${terminalId}`;
    }

    function inspectEndpoint(
        ownerId: string
    ) {
        selectedComponentId = ownerId;

        view = "schematic";
    }
</script>

<dialog
        bind:this={dialog}
        aria-labelledby="circuit-designer-title"
        oncancel={(event) => {
        event.preventDefault();
        requestClose();
    }}
>
    <div class="designer">
        <header class="header">
            <div class="heading">
                <h2 id="circuit-designer-title">
                    Circuit Designer
                </h2>

                <p>
                    {projectName}
                    {board ? ` · ${board.name}` : ""}
                </p>
            </div>

            <button
                    type="button"
                    onclick={requestClose}
            >
                Close
            </button>
        </header>

        <div class="content">
            {#if loadingBoard}
                <p role="status" class="secondary">
                    Loading board capabilities...
                </p>

            {:else if boardError}
                <div class="error-box" role="alert">
                    {boardError}
                </div>

            {:else if board}
                <section class="board-summary">
                    <div>
                        <span>Selected board</span>
                        <strong>{board.name}</strong>
                    </div>

                    <div>
                        <span>Nominal logic voltage</span>
                        <strong>
                            {board.electrical.logicVoltageMv / 1000} V
                        </strong>
                    </div>

                    <div>
                        <span>Catalog GPIO current</span>
                        <strong>
                            {board.electrical.gpioCurrentMa} mA
                        </strong>
                    </div>

                    <div>
                        <span>Microcontroller</span>
                        <strong>{board.microcontroller}</strong>
                    </div>
                </section>
            {/if}

            <details
                    class="policy-panel"
                    bind:open={showPolicy}
            >
                <summary>
                    Electrical design constraints
                </summary>

                <p class="secondary">
                    Catalog board values are reference
                    information, not verified operating
                    limits. Enter appropriate constraints
                    for the intended circuit.
                </p>

                <p class="secondary">
                    Leave unused constraints blank.
                    The backend will identify missing
                    values required by the circuit.
                </p>

                <fieldset disabled={loading || exporting}>
                    <legend class="sr-only">
                        Electrical constraints
                    </legend>

                    <div class="policy-grid">
                        {#each fields as field (field.key)}
                            <label class="policy-field">
                                <span>{field.label}</span>

                                <div class="input-wrapper">
                                    <input
                                            type="number"
                                            min={field.minimum}
                                            step="1"
                                            placeholder="Not specified"
                                            value={policyValues[field.key] ?? ""}
                                            oninput={(event) =>
                                            updatePolicy(
                                                field.key,
                                                event.currentTarget.value
                                            )}
                                    />

                                    <span class="unit">
                                        {field.unit}
                                    </span>
                                </div>

                                <small>
                                    {field.description}
                                </small>
                            </label>
                        {/each}

                        <label class="policy-field">
                            <span>Resistance series</span>

                            <select
                                    bind:value={resistanceSeries}
                                    onchange={() =>
                                    policyConfirmed = false}
                            >
                                <option value="E12">E12</option>
                                <option value="E24">E24</option>
                            </select>

                            <small>
                                Preferred resistor values
                                used by the calculation engine.
                            </small>
                        </label>
                    </div>

                    <label class="confirmation">
                        <input
                                type="checkbox"
                                bind:checked={policyConfirmed}
                        />

                        <span>
                            I understand that these are
                            circuit design assumptions
                            and that generated proposals
                            require independent electrical
                            verification.
                        </span>
                    </label>

                    <div class="policy-actions">
                        <button
                                type="button"
                                onclick={resetPolicy}
                        >
                            Reset constraints
                        </button>

                        <button
                                type="button"
                                class="primary"
                                disabled={
                                !policyConfirmed ||
                                loadingBoard
                            }
                                onclick={generate}
                        >
                            Generate circuit
                        </button>
                    </div>
                </fieldset>
            </details>

            {#if loading}
                <section class="loading" role="status">
                    <span class="spinner"></span>
                    Generating circuit and visualizations...
                </section>
            {/if}

            {#if policyChanged}
                <p class="notice" role="status">
                    Constraints have changed.
                    The displayed circuit uses the
                    previous submitted policy.
                    Regenerate to apply your changes.
                </p>
            {/if}

            {#if result || generationError}
                <nav
                        class="tabs"
                        aria-label="Circuit designer views"
                >
                    {#each tabs as tab (tab.id)}
                        <button
                                type="button"
                                class:active={view === tab.id}
                                aria-pressed={view === tab.id}
                                disabled={
                                exporting ||
                                (
                                    tab.id !== "diagnostics" &&
                                    !complete
                                )
                            }
                                onclick={() => view = tab.id}
                        >
                            {tab.label}

                            {#if tab.id === "diagnostics"}
                                ({errorCount + warningCount})
                            {/if}
                        </button>
                    {/each}
                </nav>

                {#if complete && result}
                    <div class="result-summary">
                        <strong>
                            Circuit proposal generated
                        </strong>

                        <span>
                            {result.physical?.components.length ?? 0}
                            external components
                        </span>

                        <span>
                            {result.physical?.wires.length ?? 0}
                            wires
                        </span>

                        <span>
                            {result.netlist?.nets.length ?? 0}
                            nets
                        </span>
                    </div>
                {/if}

                {#if view === "physical" && complete && result?.physical}
                    <PhysicalWiringView
                            scene={result.physical}
                            bind:selectedComponentId
                            bind:selectedNetId
                    />

                {:else if view === "schematic" && complete && result?.schematic}
                    <SchematicView
                            scene={result.schematic}
                            bind:selectedComponentId
                            bind:selectedNetId
                    />

                {:else if view === "netlist" && complete && result?.netlist}
                    <section class="netlist">
                        <table>
                            <thead>
                            <tr>
                                <th>Net identifier</th>
                                <th>Name</th>
                                <th>Category</th>
                                <th>Endpoints</th>
                            </tr>
                            </thead>

                            <tbody>
                            {#each result.netlist.nets as net (net.id)}
                                <tr class:selected={selectedNetId === net.id}>
                                    <td>
                                        <button
                                                type="button"
                                                onclick={() =>
                                                    selectedNetId = net.id}
                                        >
                                            {net.id}
                                        </button>
                                    </td>

                                    <td>{net.name}</td>

                                    <td>{net.kind}</td>

                                    <td>
                                        {#each net.endpoints as endpoint}
                                            <button
                                                    type="button"
                                                    class="endpoint"
                                                    onclick={() =>
                                                        inspectEndpoint(
                                                            endpoint.ownerId
                                                        )}
                                            >
                                                {endpointLabel(
                                                    endpoint.ownerId,
                                                    endpoint.terminalId
                                                )}
                                            </button>
                                        {/each}
                                    </td>
                                </tr>
                            {/each}
                            </tbody>
                        </table>

                        {#if result.netlist.nets.length === 0}
                            <p class="secondary">
                                No external electrical nets
                                are required.
                            </p>
                        {/if}

                        {#if selectedNet}
                            <div class="net-actions">
                                <span>
                                    Selected: {selectedNet.id}
                                </span>

                                <button
                                        type="button"
                                        onclick={() => view = "physical"}
                                >
                                    Show physical connections
                                </button>

                                <button
                                        type="button"
                                        onclick={() => view = "schematic"}
                                >
                                    Show schematic connections
                                </button>
                            </div>
                        {/if}
                    </section>

                {:else if view === "export" && complete && result && submittedPolicy}
                    <CircuitExportPanel
                        {projectName}
                        {result}
                        policy={submittedPolicy}
                        disabled={policyChanged}
                        onBusyChange={(value) => exporting = value}
                    />

                {:else if view === "diagnostics"}
                    <section class="diagnostics">
                        <h3>Generation diagnostics</h3>

                        {#if generationError}
                            <div class="error-box" role="alert">
                                {generationError}
                            </div>
                        {/if}

                        {#if result}
                            {#if result.errors.length > 0}
                                <div class="error-box">
                                    <strong>
                                        Errors ({result.errors.length})
                                    </strong>

                                    <ul>
                                        {#each result.errors as error}
                                            <li>{error}</li>
                                        {/each}
                                    </ul>
                                </div>
                            {/if}

                            {#if result.warnings.length > 0}
                                <div class="warning-box">
                                    <strong>
                                        Warnings ({result.warnings.length})
                                    </strong>

                                    <ul>
                                        {#each result.warnings as warning}
                                            <li>{warning}</li>
                                        {/each}
                                    </ul>
                                </div>
                            {/if}

                            {#if submittedPolicy}
                                <details class="submitted-policy">
                                    <summary>
                                        Submitted electrical policy
                                    </summary>

                                    <dl>
                                        {#each fields as field (field.key)}
                                            <dt>{field.label}</dt>

                                            <dd>
                                                {submittedPolicy[field.key]}
                                                {field.unit}
                                            </dd>
                                        {/each}

                                        <dt>Resistance series</dt>

                                        <dd>
                                            {submittedPolicy.resistanceSeries}
                                        </dd>
                                    </dl>
                                </details>
                            {/if}

                            {#if complete}
                                <details>
                                    <summary>
                                        Electrical design report
                                    </summary>

                                    <pre>{JSON.stringify(result.design, null, 2)}</pre>
                                </details>
                            {/if}
                        {/if}

                        {#if errorCount > 0}
                            <p class="secondary">
                                Correct the reported errors
                                before generating another
                                circuit proposal.
                            </p>

                            <button
                                    type="button"
                                    onclick={() => showPolicy = true}
                            >
                                Review electrical constraints
                            </button>
                        {/if}
                    </section>
                {/if}

            {:else if !loading}
                <section class="empty-state">
                    <h3>No circuit generated</h3>

                    <p>
                        Configure the electrical constraints
                        and select Generate circuit to create
                        the physical wiring and schematic
                        representations of this project.
                    </p>
                </section>
            {/if}
        </div>

        <footer>
            <div class="footer-notice">
                <span>
                    Generated from current editor contents.
                    No project files are modified.
                </span>

                <span class="notice">
                    Verify electrical assumptions and physical
                    connections before using the proposed circuit.
                </span>
            </div>

            <div class="footer-actions">
                {#if result && !showPolicy}
                    <button
                            type="button"
                            onclick={() => showPolicy = true}
                    >
                        Edit constraints
                    </button>
                {/if}

                <button
                        type="button"
                        class="primary"
                        onclick={requestClose}
                >
                    Close
                </button>
            </div>
        </footer>
    </div>
</dialog>

<style>
    dialog {
        width: min(1500px, 96vw);
        height: 94vh;
        max-height: 94vh;
        max-width: 96vw;
        box-sizing: border-box;
        padding: 0;
        overflow: hidden;
        color: inherit;
        background: var(--bg-toolbar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    dialog::backdrop {
        background: #000a;
    }

    .designer {
        display: flex;
        flex-direction: column;
        height: 100%;
        min-height: 0;
    }

    .header,
    footer {
        display: flex;
        align-items: center;
        justify-content: space-between;
        flex-shrink: 0;
        gap: var(--space-lg);
        padding: var(--space-lg);
    }

    .header {
        border-bottom: 1px solid var(--border-color);
    }

    .heading {
        min-width: 0;
    }

    h2,
    h3,
    p {
        margin: 0;
    }

    h2 {
        font-size: 20px;
    }

    h3 {
        font-size: 15px;
    }

    .heading p {
        margin-top: 6px;
        font-size: 12px;
        color: var(--text-secondary);
        overflow-wrap: anywhere;
    }

    .content {
        display: flex;
        flex-direction: column;
        flex: 1;
        min-height: 0;
        min-width: 0;
        overflow: auto;
        padding: var(--space-lg);
        gap: var(--space-lg);
    }

    .content > * {
        flex-shrink: 0;
    }

    .board-summary {
        display: grid;
        grid-template-columns:
            repeat(auto-fit, minmax(170px, 1fr));
        gap: var(--space-md);
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .board-summary div {
        display: flex;
        flex-direction: column;
        gap: 6px;
        min-width: 0;
    }

    .board-summary span {
        font-size: 11px;
        color: var(--text-secondary);
    }

    .board-summary strong {
        font-size: 13px;
        overflow-wrap: anywhere;
    }

    .policy-panel {
        padding: var(--space-lg);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        background: var(--bg-workspace);
    }

    summary {
        cursor: pointer;
        font-size: 13px;
        font-weight: 600;
    }

    .policy-panel p {
        margin-top: 12px;
    }

    fieldset {
        padding: 0;
        margin: 16px 0 0;
        min-width: 0;
        border: 0;
    }

    .policy-grid {
        display: grid;
        grid-template-columns:
            repeat(auto-fit, minmax(250px, 1fr));
        gap: var(--space-lg);
    }

    .policy-field {
        display: flex;
        flex-direction: column;
        gap: 7px;
        min-width: 0;
        font-size: 12px;
    }

    .policy-field small {
        font-size: 11px;
        line-height: 1.4;
        color: var(--text-secondary);
    }

    .input-wrapper {
        display: flex;
        align-items: center;
        gap: 8px;
    }

    .input-wrapper input {
        flex: 1;
        min-width: 0;
        width: 100%;
    }

    .unit {
        min-width: 25px;
        color: var(--text-secondary);
    }

    input[type="number"],
    select,
    button {
        box-sizing: border-box;
        padding: 8px 12px;
        background: var(--bg-toolbar);
        color: inherit;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 12px;
    }

    button {
        cursor: pointer;
    }

    button:hover:not(:disabled) {
        background: var(--bg-hover);
    }

    button:disabled {
        opacity: 0.45;
        cursor: default;
    }

    button:focus-visible,
    input:focus-visible,
    select:focus-visible,
    summary:focus-visible {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }

    .confirmation {
        display: flex;
        align-items: flex-start;
        gap: 10px;
        margin-top: 20px;
        padding: 12px;
        background: var(--bg-toolbar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 12px;
        line-height: 1.5;
    }

    .confirmation input {
        flex-shrink: 0;
        margin-top: 3px;
    }

    .policy-actions,
    .footer-actions {
        display: flex;
        justify-content: flex-end;
        flex-wrap: wrap;
        gap: var(--space-sm);
    }

    .policy-actions {
        margin-top: 16px;
    }

    .primary:not(:disabled) {
        background: var(--accent);
        color: white;
    }

    .loading {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 20px;
        gap: 12px;
        font-size: 13px;
    }

    .spinner {
        width: 15px;
        height: 15px;
        box-sizing: border-box;
        border: 2px solid var(--border-color);
        border-top-color: var(--accent);
        border-radius: 50%;
        animation: spin 0.8s linear infinite;
    }

    @keyframes spin {
        to {
            transform: rotate(360deg);
        }
    }

    @media (prefers-reduced-motion: reduce) {
        .spinner {
            animation: none;
        }
    }

    .tabs {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-sm);
        padding-bottom: var(--space-sm);
        border-bottom: 1px solid var(--border-color);
    }

    .tabs button.active {
        background: var(--bg-selection);
        border-color: var(--accent);
    }

    .result-summary {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: var(--space-lg);
        font-size: 12px;
        color: var(--text-secondary);
    }

    .result-summary strong {
        color: #81c995;
    }

    .netlist {
        overflow: auto;
    }

    table {
        width: 100%;
        border-collapse: collapse;
        font-size: 12px;
    }

    th,
    td {
        padding: 12px;
        text-align: left;
        vertical-align: top;
        overflow-wrap: anywhere;
        border-bottom: 1px solid var(--border-color);
    }

    th {
        background: var(--bg-workspace);
    }

    tr.selected {
        background: var(--bg-selection);
    }

    .endpoint {
        display: block;
        margin-bottom: 5px;
        text-align: left;
        font-family: var(--font-code);
    }

    .net-actions {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 10px;
        margin-top: 16px;
        font-size: 12px;
    }

    .diagnostics {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
        min-width: 0;
    }

    .diagnostics > button {
        align-self: flex-start;
    }

    .error-box,
    .warning-box {
        padding: 14px;
        border-radius: var(--radius-sm);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        font-size: 12px;
        line-height: 1.5;
        overflow-wrap: anywhere;
    }

    .error-box {
        color: #e57373;
    }

    .warning-box,
    .notice {
        color: #dfbc78;
    }

    ul {
        margin-bottom: 0;
        padding-left: 22px;
    }

    li + li {
        margin-top: 8px;
    }

    .submitted-policy {
        padding: 12px;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    dl {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 10px;
        font-size: 12px;
    }

    dt {
        color: var(--text-secondary);
    }

    dd {
        margin: 0;
        text-align: right;
    }

    pre {
        max-height: 420px;
        overflow: auto;
        padding: 14px;
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-family: var(--font-code);
        font-size: 11px;
    }

    .empty-state {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        min-height: 180px;
        gap: 12px;
        text-align: center;
    }

    .empty-state p {
        max-width: 500px;
        color: var(--text-secondary);
        font-size: 12px;
        line-height: 1.5;
    }

    .secondary,
    .notice {
        font-size: 12px;
        line-height: 1.5;
    }

    .secondary {
        color: var(--text-secondary);
    }

    footer {
        border-top: 1px solid var(--border-color);
        flex-wrap: wrap;
    }

    .footer-notice {
        display: flex;
        flex-direction: column;
        flex: 1;
        gap: 5px;
        min-width: 200px;
        font-size: 11px;
        color: var(--text-secondary);
    }

    .sr-only {
        position: absolute;
        width: 1px;
        height: 1px;
        overflow: hidden;
        clip-path: inset(50%);
        white-space: nowrap;
    }
</style>

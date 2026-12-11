
<script lang="ts">
    import PhysicalWiringView from "./PhysicalWiringView.svelte";
    import SchematicView from "./SchematicView.svelte";

    import {
        generateCircuit,
        hasCompleteCircuit
    } from "../services/circuit";

    import type {
        CircuitResult,
        CircuitPolicy
    } from "../services/circuit";

    type View = "physical" | "schematic" | "netlist";

    let view = $state<View>("physical");

    let board = $state(
        "arduino-uno-r4-wifi"
    );

    let switchType = $state("push-button");

    let externalPull = $state(false);

    let activeLowInput = $state(true);

    let activeLowLED = $state(false);

    let onboardOnly = $state(false);

    let targetCurrent = $state(5);

    let loading = $state(false);

    let error = $state("");

    let result =
        $state.raw<CircuitResult | null>(null);

    let selectedComponentId = $state("");
    let selectedNetId = $state("");

    const source = `
PROGRAM LedController

VAR_INPUT
    Button : BOOL;
END_VAR

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := Button;

END_PROGRAM
`;

    const onboardSource = `
PROGRAM LedOn

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := TRUE;

END_PROGRAM
`;

    function hardwareYaml(): string {
        if (onboardOnly) {
            return `
board: ${board}

outputs:
  LED:
    pin: 13
    component:
      type: builtin-led
`;
        }

        return `
board: ${board}

inputs:
  Button:
    pin: 2
    mode: ${externalPull ? "INPUT" : "INPUT_PULLUP"}
    active_low: ${activeLowInput}
    component:
      type: ${switchType}

outputs:
  LED:
    pin: 13
    active_low: ${activeLowLED}
    component:
      type: led
      parameters:
        forward_voltage_mv: 2000
        target_current_ma: ${targetCurrent}
        max_current_ma: 20
`;
    }

    async function generate() {
        if (loading) return;

        loading = true;
        error = "";
        result = null;

        selectedComponentId = "";
        selectedNetId = "";

        // Explicit software test assumptions.
        // Not independently verified hardware limits.

        const policy: CircuitPolicy = {
            maximumDriveVoltageMv: 5250,

            maximumSourceCurrentMa: 8,
            maximumSinkCurrentMa: 8,

            maximumPullCurrentMa: 1,
            maximumPullResistanceOhm: 10000,

            resistorTolerancePercent: 5,

            resistanceSeries:
                "E24" as CircuitPolicy["resistanceSeries"]
        };

        try {
            result = await generateCircuit(
                onboardOnly
                    ? onboardSource
                    : source,

                hardwareYaml(),

                policy
            );

            if (!hasCompleteCircuit(result)) {
                error = result.errors.join("\n") ||
                    "Incomplete circuit result.";
            }
        } catch (cause) {
            error = cause instanceof Error
                ? cause.message
                : String(cause);
        } finally {
            loading = false;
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
</script>

<main class="preview">
    <header>
        <h1>ControlForge Circuit Renderer Test</h1>

        <p>
            Development preview using explicit
            electrical test fixture assumptions.
        </p>
    </header>

    <fieldset disabled={loading}>
        <legend>Test configuration</legend>

        <div class="controls">
            <label class="field">
                Board

                <select bind:value={board}>
                    <option value="arduino-uno">
                        Arduino Uno R3
                    </option>

                    <option value="arduino-uno-r4-wifi">
                        Arduino Uno R4 WiFi
                    </option>
                </select>
            </label>

            <label class="field">
                Input component

                <select
                        bind:value={switchType}
                        disabled={onboardOnly}
                >
                    <option value="push-button">
                        Push button
                    </option>

                    <option value="spst-switch">
                        SPST switch
                    </option>
                </select>
            </label>

            <label class="field">
                Target LED current (mA)

                <input
                        type="number"
                        min="1"
                        max="20"
                        step="1"
                        bind:value={targetCurrent}
                        disabled={onboardOnly}
                />
            </label>
        </div>

        <div class="controls">
            <label>
                <input
                        type="checkbox"
                        bind:checked={externalPull}
                        disabled={onboardOnly}
                />

                External bias resistor
            </label>

            <label>
                <input
                        type="checkbox"
                        bind:checked={activeLowInput}
                        disabled={onboardOnly}
                />

                Active-low input
            </label>

            <label>
                <input
                        type="checkbox"
                        bind:checked={activeLowLED}
                        disabled={onboardOnly}
                />

                Active-low LED
            </label>

            <label>
                <input
                        type="checkbox"
                        bind:checked={onboardOnly}
                />

                Built-in LED only
            </label>

            <button
                    type="button"
                    onclick={generate}
            >
                {loading ? "Generating..." : "Generate"}
            </button>
        </div>
    </fieldset>

    {#if error}
        <pre role="alert">{error}</pre>
    {/if}

    {#if result?.success && result.physical && result.schematic && result.netlist}
        <nav
                class="view-selector"
                aria-label="Circuit visualization"
        >
            <button
                    type="button"
                    class:active={view === "physical"}
                    aria-pressed={view === "physical"}
                    onclick={() => view = "physical"}
            >
                Physical wiring
            </button>

            <button
                    type="button"
                    class:active={view === "schematic"}
                    aria-pressed={view === "schematic"}
                    onclick={() => view = "schematic"}
            >
                Electrical schematic
            </button>

            <button
                    type="button"
                    class:active={view === "netlist"}
                    aria-pressed={view === "netlist"}
                    onclick={() => view = "netlist"}
            >
                Netlist
            </button>
        </nav>

        {#if view === "physical"}
            <PhysicalWiringView
                    scene={result.physical}
                    bind:selectedComponentId
                    bind:selectedNetId
            />

        {:else if view === "schematic"}
            <SchematicView
                    scene={result.schematic}
                    bind:selectedComponentId
                    bind:selectedNetId
            />

        {:else}
            <section class="netlist">
                <table>
                    <thead>
                    <tr>
                        <th>Net</th>
                        <th>Category</th>
                        <th>Electrical endpoints</th>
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

                            <td>{net.kind}</td>

                            <td>
                                {#each net.endpoints as endpoint}
                                    <div>
                                        {endpointLabel(
                                            endpoint.ownerId,
                                            endpoint.terminalId
                                        )}
                                    </div>
                                {/each}
                            </td>
                        </tr>
                    {/each}
                    </tbody>
                </table>

                {#if result.netlist.nets.length === 0}
                    <p>
                        No external electrical nets.
                    </p>
                {/if}
            </section>
        {/if}

        <details>
            <summary>
                Generation diagnostics
                ({result.warnings.length})
            </summary>

            {#each result.warnings as warning}
                <p>{warning}</p>
            {/each}
        </details>
    {/if}
</main>

<style>
    .preview {
        box-sizing: border-box;
        height: 100vh;
        overflow: auto;
        padding: 24px;
        background: var(--bg-workspace);
    }

    header h1 {
        font-size: 20px;
        margin: 0;
    }

    header p {
        font-size: 12px;
        color: var(--text-secondary);
    }

    fieldset {
        padding: 16px;
        margin: 20px 0;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    legend {
        font-size: 12px;
        color: var(--text-secondary);
    }

    .controls {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 16px;
        font-size: 12px;
    }

    .controls + .controls {
        margin-top: 16px;
    }

    .controls label {
        display: flex;
        align-items: center;
        gap: 6px;
    }

    .controls .field {
        flex-direction: column;
        align-items: stretch;
    }

    select,
    button,
    input[type="number"] {
        padding: 8px;
        background: var(--bg-toolbar);
        color: inherit;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    input[type="number"] {
        width: 100px;
    }

    button {
        cursor: pointer;
    }

    button:hover:not(:disabled) {
        background: var(--bg-hover);
    }

    .view-selector {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;
        margin-bottom: 20px;
    }

    .view-selector button.active {
        background: var(--bg-selection);
        border-color: var(--accent);
    }

    pre {
        color: #e57373;
        white-space: pre-wrap;
    }

    details {
        margin-top: 16px;
        font-size: 12px;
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
        padding: 10px;
        text-align: left;
        vertical-align: top;
        border-bottom: 1px solid var(--border-color);
    }

    th {
        background: var(--bg-toolbar);
    }

    tr.selected {
        background: var(--bg-selection);
    }

    td div + div {
        margin-top: 6px;
    }
</style>

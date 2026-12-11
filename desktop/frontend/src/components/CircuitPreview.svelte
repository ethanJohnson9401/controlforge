
<script lang="ts">
    import PhysicalWiringView from "./PhysicalWiringView.svelte";

    import {
        generateCircuit,
        hasCompleteCircuit
    } from "../services/circuit";

    import type {
        CircuitResult,
        CircuitPolicy
    } from "../services/circuit";

    let board = $state(
        "arduino-uno-r4-wifi"
    );

    let externalPull = $state(false);

    let activeLowLED = $state(false);

    let onboardOnly = $state(false);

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
    active_low: true
    component:
      type: push-button

outputs:
  LED:
    pin: 13
    active_low: ${activeLowLED}
    component:
      type: led
      parameters:
        forward_voltage_mv: 2000
        target_current_ma: 5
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
</script>

<main class="preview">
    <header>
        <h1>Physical Wiring Renderer Test</h1>

        <p>
            Development preview using explicit
            electrical test fixture assumptions.
        </p>
    </header>

    <div class="controls">
        <select
                bind:value={board}
                disabled={loading}
        >
            <option value="arduino-uno">
                Arduino Uno R3
            </option>

            <option value="arduino-uno-r4-wifi">
                Arduino Uno R4 WiFi
            </option>
        </select>

        <label>
            <input
                    type="checkbox"
                    bind:checked={externalPull}
                    disabled={loading || onboardOnly}
            />

            External pull-up
        </label>

        <label>
            <input
                    type="checkbox"
                    bind:checked={activeLowLED}
                    disabled={loading || onboardOnly}
            />

            Active-low LED
        </label>

        <label>
            <input
                    type="checkbox"
                    bind:checked={onboardOnly}
                    disabled={loading}
            />

            Built-in LED only
        </label>

        <button
                type="button"
                disabled={loading}
                onclick={generate}
        >
            {loading ? "Generating..." : "Generate"}
        </button>
    </div>

    {#if error}
        <pre role="alert">{error}</pre>
    {/if}

    {#if result?.success && result.physical}
        <PhysicalWiringView
                scene={result.physical}
                bind:selectedComponentId
                bind:selectedNetId
        />

        <details>
            <summary>
                Generation diagnostics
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

    .controls {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 16px;
        margin: 20px 0;
        font-size: 12px;
    }

    .controls label {
        display: flex;
        align-items: center;
        gap: 6px;
    }

    select,
    button {
        padding: 8px;
        background: var(--bg-toolbar);
        color: inherit;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    pre {
        color: #e57373;
        white-space: pre-wrap;
    }

    details {
        margin-top: 16px;
        font-size: 12px;
    }
</style>

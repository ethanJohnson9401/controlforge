
<script lang="ts">
    import ComponentEditor from "./ComponentEditor.svelte";
    import BoardInspector from "./BoardInspector.svelte";
    import { onMount } from "svelte";

    import {
        listBoards,
        discoverVariables,
        parseConfiguration,
        serializeConfiguration
    } from "../services/hardware";

    import type {
        BoardInfo,
        HardwareVariable,
        HardwareMapping,
        HardwareConfiguration
    } from "../services/hardware";

    interface Props {
        source: string;
        hardware: string;
        onApply: (yaml: string) => void;
        onClose: () => void;
    }

    let {
        source,
        hardware,
        onApply,
        onClose
    }: Props = $props();

    let dialog: HTMLDialogElement;

    let boards = $state<BoardInfo[]>([]);
    let variables = $state<HardwareVariable[]>([]);
    let configuration =
        $state<HardwareConfiguration | null>(null);

    let loading = $state(true);
    let applying = $state(false);
    let changed = $state(false);

    let error = $state("");
    let sourceErrors = $state<string[]>([]);

    let selectedVariable = $state("");

    let mounted = false;

    let board = $derived(
        boards.find(
            item => item.id ===
                configuration?.board.trim().toLowerCase()
        )
    );

    let availableVariables = $derived(
        variables.filter(variable =>
            !configuration?.mappings.some(mapping =>
                mapping.variable.toUpperCase() ===
                variable.name.toUpperCase()
            )
        )
    );

    let availablePins = $derived(
        board?.digitalPins.filter(pin =>
            !board?.reservedPins.some(
                reserved => reserved.pin === pin
            )
        ) ?? []
    );

    onMount(() => {
        mounted = true;
        dialog.showModal();

        void initialize();

        return () => {
            mounted = false;
            dialog.close();
        };
    });

    function reportError(cause: unknown) {
        error = cause instanceof Error
            ? cause.message
            : String(cause);
    }

    async function initialize() {
        loading = true;
        error = "";

        try {
            const [profiles, parsed, discovered] =
                await Promise.all([
                    listBoards(),
                    parseConfiguration(hardware),
                    discoverVariables(source)
                ]);

            if (!mounted) return;

            boards = profiles;
            variables = discovered.variables ?? [];
            sourceErrors = discovered.errors ?? [];

            // Copy generated Wails models into plain
            // objects so Svelte can track nested changes.
            configuration = {
                board: parsed.board,
                mappings: parsed.mappings.map(mapping => ({
                    variable: mapping.variable,
                    pin: mapping.pin,
                    direction: mapping.direction,
                    mode: mapping.mode,
                    activeLow: mapping.activeLow,
                        component: mapping.component
                            ? {
                                ...mapping.component,
                                parameters: {
                                    ...mapping.component.parameters
                                }
                            }
                            : undefined
                }))
            };

            changed = false;
        } catch (cause) {
            if (mounted) {
                reportError(cause);
            }
        } finally {
            if (mounted) {
                loading = false;
            }
        }
    }

    function changeBoard(id: string) {
        if (!configuration || applying) return;

        configuration.board = id;
        changed = true;
        error = "";
    }

    function pinInUse(
        pin: number,
        current?: HardwareMapping
    ): boolean {
        return configuration?.mappings.some(mapping =>
            mapping !== current &&
            mapping.pin === pin
        ) ?? false;
    }

    function pinOptions(
        mapping: HardwareMapping
    ): number[] {
        const options = availablePins.filter(pin =>
            !pinInUse(pin, mapping)
        );

        // Preserve an existing invalid mapping so the
        // user can inspect and repair it.
        if (!options.includes(mapping.pin)) {
            options.push(mapping.pin);
        }

        return options.sort((a, b) => a - b);
    }

    function pinIsInvalid(
        mapping: HardwareMapping
    ): boolean {
        return (
            !availablePins.includes(mapping.pin) ||
            pinInUse(mapping.pin, mapping)
        );
    }

    function variableExists(
        mapping: HardwareMapping
    ): boolean {
        return variables.some(variable =>
            variable.name.toUpperCase() ===
            mapping.variable.toUpperCase() &&
            variable.direction === mapping.direction
        );
    }

    function changePin(
        mapping: HardwareMapping,
        pin: number
    ) {
        if (applying) return;

        if (
            !availablePins.includes(pin) ||
            pinInUse(pin, mapping)
        ) {
            error = `Pin ${pin} is unavailable.`;
            return;
        }

        mapping.pin = pin;
        changed = true;
        error = "";
    }

    function changeMode(
        mapping: HardwareMapping,
        mode: string
    ) {
        if (applying) return;
        if (!board?.inputModes.includes(mode)) return;

        mapping.mode = mode;
        changed = true;
    }

    function changePolarity(
        mapping: HardwareMapping,
        activeLow: boolean
    ) {
        if (applying) return;

        mapping.activeLow = activeLow;
        changed = true;
    }

    function addMapping() {
        if (!configuration || !board || applying) {
            return;
        }

        const variable = availableVariables.find(
            item => item.name === selectedVariable
        );

        if (!variable) {
            error = "Select a variable first.";
            return;
        }

        const pin = availablePins.find(
            candidate => !pinInUse(candidate)
        );

        if (pin === undefined) {
            error = "No unused digital pins remain.";
            return;
        }

        configuration.mappings.push({
            variable: variable.name,
            direction: variable.direction,
            pin,
            mode: variable.direction === "input"
                ? board.inputModes[0] ?? "INPUT"
                : "",
            activeLow: false
        });

        selectedVariable = "";
        changed = true;
        error = "";
    }

    function changeComponent(
        mapping: HardwareMapping,
        component: HardwareMapping["component"]
    ) {
        if (applying) return;

        mapping.component = component
            ? {
                type: component.type,
                parameters: {
                    ...component.parameters
                }
            }
            : undefined;

        changed = true;
        error = "";
    }

    function removeMapping(index: number) {
        if (!configuration || applying) return;

        configuration.mappings.splice(index, 1);

        changed = true;
        error = "";
    }

    async function applyConfiguration() {
        if (
            !configuration ||
            !board ||
            applying ||
            !changed
        ) {
            return;
        }

        applying = true;
        error = "";

        try {
            // Pass a plain snapshot rather than a
            // reactive proxy across the Wails boundary.
            const snapshot: HardwareConfiguration = {
                board: configuration.board,
                mappings: configuration.mappings.map(
                    mapping => ({
                        variable: mapping.variable,
                        pin: mapping.pin,
                        direction: mapping.direction,
                        mode: mapping.mode,
                        activeLow: mapping.activeLow,
                        component: mapping.component
                            ? {
                                ...mapping.component,
                                parameters: {
                                    ...mapping.component.parameters
                                }
                            }
                            : undefined
                    })
                )
            };

            const yaml = await serializeConfiguration(
                snapshot
            );

            if (mounted) {
                onApply(yaml);
            }
        } catch (cause) {
            if (mounted) {
                reportError(cause);
            }
        } finally {
            if (mounted) {
                applying = false;
            }
        }
    }

    function cancel() {
        if (applying) return;

        onClose();
    }
</script>

<dialog
        bind:this={dialog}
        aria-labelledby="hardware-title"
        oncancel={(event) => {
        event.preventDefault();
        cancel();
    }}
>
    <div class="container">
        <header>
            <div>
                <h2 id="hardware-title">
                    Hardware Configuration
                </h2>

                <p>
                    Configure physical inputs and outputs.
                </p>
            </div>
        </header>

        {#if error}
            <div class="error" role="alert">
                {error}
            </div>
        {/if}

        {#if loading}
            <p>Loading hardware configuration...</p>

        {:else if configuration}
            <div class="board-section">
                <label for="board">
                    Target board
                </label>

                <select
                        id="board"
                        value={board?.id ?? configuration.board}
                        disabled={applying}
                        onchange={(event) =>
                        changeBoard(
                            event.currentTarget.value
                        )
                    }
                >
                    {#if !board}
                        <option value={configuration.board}>
                            Unsupported: {configuration.board}
                        </option>
                    {/if}

                    {#each boards as profile (profile.id)}
                        <option value={profile.id}>
                            {profile.name}
                        </option>
                    {/each}
                </select>

                {#if board}
                    <div class="board-details">
                        <span>FQBN: {board.fqbn}</span>

                        <span>
                            {availablePins.length}
                            usable digital pins
                        </span>
                    </div>

                    <div class="reserved-pins">
                        {#each board.reservedPins as pin}
                            <span>
                                D{pin.pin}: {pin.reason}
                            </span>
                        {/each}
                    </div>
                {/if}
            </div>


            {#if board}
                <details class="board-inspection">
                    <summary>
                        Board Inspector
                    </summary>

                    <BoardInspector
                        boardId={board.id}
                        highlightedPins={
                            configuration.mappings.map(
                                mapping => `D${mapping.pin}`
                            )
                        }
                    />
                </details>
            {/if}

            {#if sourceErrors.length > 0}
                <div class="warning" role="status">
                    Variable discovery is unavailable
                    until the Structured Text source
                    is valid.

                    <ul>
                        {#each sourceErrors as diagnostic}
                            <li>{diagnostic}</li>
                        {/each}
                    </ul>
                </div>
            {/if}

            {#each ["input", "output"] as direction}
                <section class="mapping-section">
                    <h3>
                        {direction === "input"
                            ? "Digital inputs"
                            : "Digital outputs"}
                    </h3>

                    {#if !configuration.mappings.some(
                        mapping =>
                            mapping.direction === direction
                    )}
                        <p>No mappings configured.</p>
                    {:else}
                        <div class="table-container">
                            <table>
                                <thead>
                                <tr>
                                    <th>Variable</th>
                                    <th>Pin</th>

                                    {#if direction === "input"}
                                        <th>Mode</th>
                                    {/if}

                                    <th>Active low</th>
                                    <th>Action</th>
                                </tr>
                                </thead>

                                <tbody>
                                {#each configuration.mappings as mapping, index}
                                    {#if mapping.direction === direction}
                                        <tr>
                                            <td>
                                                <strong>
                                                    {mapping.variable}
                                                </strong>

                                                {#if sourceErrors.length === 0 && !variableExists(mapping)}
                                                    <div class="invalid">
                                                        Undeclared
                                                    </div>
                                                {/if}
                                            </td>

                                            <td>
                                                <select
                                                        aria-label={`Pin for ${mapping.variable}`}
                                                        value={mapping.pin}
                                                        disabled={applying || !board}
                                                        onchange={(event) =>
                                                            changePin(
                                                                mapping,
                                                                Number(
                                                                    event.currentTarget.value
                                                                )
                                                            )
                                                        }
                                                >
                                                    {#each pinOptions(mapping) as pin}
                                                        <option value={pin}>
                                                            D{pin}
                                                        </option>
                                                    {/each}
                                                </select>

                                                {#if pinIsInvalid(mapping)}
                                                    <div class="invalid">
                                                        Unavailable
                                                    </div>
                                                {/if}
                                            </td>

                                            {#if direction === "input"}
                                                <td>
                                                    <select
                                                            aria-label={`Mode for ${mapping.variable}`}
                                                            value={mapping.mode}
                                                            disabled={applying || !board}
                                                            onchange={(event) =>
                                                                changeMode(
                                                                    mapping,
                                                                    event.currentTarget.value
                                                                )
                                                            }
                                                    >
                                                        {#if !board?.inputModes.includes(mapping.mode)}
                                                            <option value={mapping.mode}>
                                                                {mapping.mode || "Unset"}
                                                            </option>
                                                        {/if}

                                                        {#each board?.inputModes ?? [] as mode}
                                                            <option value={mode}>
                                                                {mode}
                                                            </option>
                                                        {/each}
                                                    </select>
                                                </td>
                                            {/if}

                                            <td>
                                                <input
                                                        type="checkbox"
                                                        aria-label={`Active low for ${mapping.variable}`}
                                                        checked={mapping.activeLow}
                                                        disabled={applying}
                                                        onchange={(event) =>
                                                            changePolarity(
                                                                mapping,
                                                                event.currentTarget.checked
                                                            )
                                                        }
                                                />
                                            </td>

                                            <td>
                                                <button
                                                        class="remove"
                                                        disabled={applying}
                                                        onclick={() =>
                                                            removeMapping(index)
                                                        }
                                                >
                                                    Remove
                                                </button>
                                            </td>
                                        </tr>
                                    {/if}
                                {/each}
                                </tbody>
                            </table>
                        </div>
                    {/if}
                </section>
            {/each}

            <section class="component-section">
                <h3>Connected components</h3>

                <p>
                    Specify the electronic components
                    connected to each hardware variable.
                    Component metadata is optional for
                    firmware compilation.
                </p>

                {#if configuration.mappings.length === 0}
                    <p>
                        Add a hardware mapping before
                        assigning components.
                    </p>
                {:else}
                    {#each configuration.mappings as mapping}
                        <ComponentEditor
                            boardId={configuration.board}
                            {mapping}
                            disabled={applying}
                            onChange={(component) =>
                                changeComponent(
                                    mapping,
                                    component
                                )
                            }
                        />
                    {/each}
                {/if}

                <p class="notice">
                    Compatibility checks are preliminary.
                    Complete electrical validation is
                    required before wiring components.
                </p>
            </section>

            <section class="add-section">
                <h3>Add mapping</h3>

                <div class="add-row">
                    <select
                            aria-label="Unmapped variable"
                            bind:value={selectedVariable}
                            disabled={
                            applying ||
                            !board ||
                            availableVariables.length === 0
                        }
                    >
                        <option value="">
                            Select a variable...
                        </option>

                        {#each availableVariables as variable}
                            <option value={variable.name}>
                                {variable.name}
                                — {variable.direction}
                                ({variable.dataType})
                            </option>
                        {/each}
                    </select>

                    <button
                            disabled={
                            applying ||
                            !selectedVariable ||
                            !board
                        }
                            onclick={addMapping}
                    >
                        Add
                    </button>
                </div>

                {#if availableVariables.length === 0}
                    <p>
                        No additional I/O variables available.
                    </p>
                {/if}
            </section>

            <p class="notice">
                Applying changes updates the YAML editor,
                but does not save the file to disk.
                YAML formatting and comments may be lost.
                Validate the project before building.
            </p>

        {:else}
            <p>
                Repair hardware.yaml in the raw editor
                before using graphical configuration.
            </p>
        {/if}

        <footer>
            <button
                    onclick={cancel}
                    disabled={applying}
            >
                Cancel
            </button>

            <button
                    class="primary"
                    disabled={
                    loading ||
                    applying ||
                    !configuration ||
                    !board ||
                    !changed
                }
                    onclick={applyConfiguration}
            >
                {applying ? "Applying..." : "Apply to YAML"}
            </button>
        </footer>
    </div>
</dialog>

<style>
    dialog {
        width: min(760px, 90vw);
        max-height: 85vh;
        box-sizing: border-box;
        padding: 0;
        overflow: auto;
        background: var(--bg-toolbar);
        color: inherit;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    dialog::backdrop {
        background: #0008;
    }

    .container {
        display: flex;
        flex-direction: column;
        gap: var(--space-lg);
        padding: var(--space-xl);
    }

    h2, h3, p {
        margin: 0;
    }

    h2 {
        font-size: 20px;
    }

    h3 {
        font-size: 14px;
    }

    p, .board-details, .notice {
        color: var(--text-secondary);
        font-size: 13px;
    }

    header p {
        margin-top: var(--space-sm);
    }

    .board-section,
    .mapping-section,
    .add-section {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
        padding-bottom: var(--space-lg);
        border-bottom: 1px solid var(--border-color);
    }

    select {
        min-width: 0;
        padding: var(--space-sm);
        color: inherit;
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    select:focus-visible {
        outline: 1px solid var(--accent);
    }

    .board-details {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-lg);
    }

    .reserved-pins {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-sm);
    }

    .reserved-pins span {
        padding: 4px 8px;
        color: var(--text-secondary);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 11px;
    }

    .table-container {
        overflow-x: auto;
    }

    table {
        width: 100%;
        border-collapse: collapse;
        font-size: 13px;
    }

    th,
    td {
        padding: var(--space-sm);
        text-align: left;
        border-bottom: 1px solid var(--border-color);
    }

    th {
        color: var(--text-secondary);
        font-weight: 500;
    }

    td strong {
        font-weight: 500;
    }

    .add-row {
        display: flex;
        gap: var(--space-sm);
    }

    .add-row select {
        flex: 1;
    }

    .warning,
    .error {
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 13px;
        overflow-wrap: anywhere;
    }

    .warning {
        color: #e5bd76;
    }

    .error,
    .invalid {
        color: #e57373;
    }

    .invalid {
        font-size: 11px;
        margin-top: 4px;
    }

    .notice {
        line-height: 1.5;
    }

    .remove {
        font-size: 12px;
    }

    footer {
        display: flex;
        justify-content: flex-end;
        gap: var(--space-sm);
    }

    .primary {
        background: var(--accent);
        color: white;
    }

    button:disabled {
        opacity: 0.5;
    }

    .board-inspection {
        min-width: 0;
        padding-bottom: var(--space-lg);
        border-bottom: 1px solid var(--border-color);
    }

    .board-inspection summary {
        padding: var(--space-sm);
        cursor: pointer;
        font-size: 13px;
        font-weight: 500;
    }

    .board-inspection[open] summary {
        margin-bottom: var(--space-md);
    }

    .component-section {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);

        padding-bottom: var(--space-lg);

        border-bottom: 1px solid var(--border-color);
    }
</style>

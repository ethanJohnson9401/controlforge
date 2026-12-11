
<script lang="ts">
    import {
        listComponents,
        checkComponentAssignment
    } from "../services/components";

    import type {
        ComponentDefinition,
        ComponentConfiguration,
        ComponentAssignmentResult,
        ComponentParameter
    } from "../services/components";

    import type {
        HardwareMapping
    } from "../services/hardware";

    interface Props {
        boardId: string;
        mapping: HardwareMapping;
        disabled?: boolean;
        onChange: (
            component: ComponentConfiguration | undefined
        ) => void;
    }

    let {
        boardId,
        mapping,
        disabled = false,
        onChange
    }: Props = $props();

    let definitions =
        $state.raw<ComponentDefinition[]>([]);

    let result =
        $state.raw<ComponentAssignmentResult | null>(
            null
        );

    let loading = $state(false);
    let checking = $state(false);

    let catalogError = $state("");
    let validationError = $state("");

    let selectedType = $derived(
        mapping.component?.type ?? ""
    );

    let definition = $derived(
        definitions.find(
            item => item.id ===
                selectedType.trim().toLowerCase()
        )
    );

    let unknownParameters = $derived(
        definition
            ? Object.keys(
                mapping.component?.parameters ?? {}
            ).filter(
                id => !definition?.parameters.some(
                    parameter => parameter.id === id
                )
            )
            : []
    );

    function describeError(
        cause: unknown
    ): string {
        return cause instanceof Error
            ? cause.message
            : String(cause);
    }

    // Load components appropriate for the
    // Structured Text variable direction.

    $effect(() => {
        const direction = mapping.direction;

        let cancelled = false;

        definitions = [];
        catalogError = "";
        loading = true;

        if (
            direction !== "input" &&
            direction !== "output"
        ) {
            loading = false;
            catalogError = "Unsupported mapping direction.";
            return;
        }

        void listComponents(direction)
            .then(items => {
                if (cancelled) return;

                definitions = items;
            })
            .catch(cause => {
                if (cancelled) return;

                catalogError = describeError(cause);
            })
            .finally(() => {
                if (!cancelled) {
                    loading = false;
                }
            });

        return () => {
            cancelled = true;
        };
    });

    // Capture a plain snapshot of the mapping.
    //
    // This tracks all relevant reactive properties
    // and prevents sending Svelte proxies to Wails.

    $effect(() => {
        const targetBoard = boardId;

        const snapshot: HardwareMapping = {
            variable: mapping.variable,
            direction: mapping.direction,
            pin: mapping.pin,
            mode: mapping.mode,
            activeLow: mapping.activeLow,

            component: mapping.component
                ? {
                    type: mapping.component.type,
                    parameters: {
                        ...mapping.component.parameters
                    }
                }
                : undefined
        };

        result = null;
        validationError = "";

        if (!snapshot.component || !targetBoard) {
            checking = false;
            return;
        }

        checking = true;

        let cancelled = false;

        const timer = setTimeout(() => {
            void checkComponentAssignment(
                targetBoard,
                snapshot
            )
                .then(response => {
                    if (cancelled) return;

                    result = response;
                })
                .catch(cause => {
                    if (cancelled) return;

                    validationError =
                        describeError(cause);
                })
                .finally(() => {
                    if (!cancelled) {
                        checking = false;
                    }
                });
        }, 250);

        return () => {
            cancelled = true;
            clearTimeout(timer);
        };
    });

    function changeComponent(
        type: string
    ) {
        if (disabled) return;

        if (type === "") {
            onChange(undefined);
            return;
        }

        if (type === selectedType) {
            return;
        }

        const selected = definitions.find(
            item => item.id === type
        );

        if (!selected) {
            return;
        }

        const parameters: Record<string, number> = {};

        // Only use defaults explicitly supplied
        // by the backend component definition.
        //
        // Do not guess LED electrical properties.

        for (const parameter of selected.parameters) {
            if (parameter.default != null) {
                parameters[parameter.id] =
                    parameter.default;
            }
        }

        onChange({
            type: selected.id,
            parameters
        });
    }

    function changeParameter(
        id: string,
        rawValue: string
    ) {
        if (disabled || !mapping.component) {
            return;
        }

        const parameters = {
            ...mapping.component.parameters
        };

        const value = Number(rawValue);

        if (
            rawValue.trim() === "" ||
            !Number.isSafeInteger(value)
        ) {
            // Missing or invalid integer input is
            // treated as an unspecified parameter.
            delete parameters[id];
        } else {
            parameters[id] = value;
        }

        onChange({
            type: mapping.component.type,
            parameters
        });
    }

    function removeParameter(
        id: string
    ) {
        if (disabled || !mapping.component) {
            return;
        }

        const parameters = {
            ...mapping.component.parameters
        };

        delete parameters[id];

        onChange({
            type: mapping.component.type,
            parameters
        });
    }

    function parameterValue(
        parameter: ComponentParameter
    ): number | string {
        return mapping.component?.parameters?.[
            parameter.id
            ] ?? "";
    }

    function parameterInvalid(
        parameter: ComponentParameter
    ): boolean {
        const value =
            mapping.component?.parameters?.[
                parameter.id
                ];

        if (value === undefined) {
            return parameter.required &&
                parameter.default == null;
        }

        return (
            !Number.isSafeInteger(value) ||
            value < parameter.minimum ||
            value > parameter.maximum
        );
    }

    function statusLabel(
        status: string
    ): string {
        switch (status) {
            case "compatible":
                return "Compatible";

            case "conditional":
                return "Conditionally compatible";

            case "incompatible":
                return "Incompatible";

            default:
                return "Unspecified";
        }
    }
</script>

<section class="component-editor">
    <header>
        <div class="identity">
            <strong>{mapping.variable}</strong>

            <span class="muted">
                {mapping.direction === "input"
                    ? "Digital input"
                    : "Digital output"}
            </span>
        </div>

        <span class="pin">
            D{mapping.pin}
        </span>
    </header>

    <label class="field">
        <span>Connected component</span>

        <select
                value={selectedType}
                disabled={disabled || loading}
                onchange={(event) =>
                changeComponent(
                    event.currentTarget.value
                )
            }
        >
            <option value="">
                Unspecified
            </option>

            {#if selectedType &&
            !definitions.some(
                item => item.id === selectedType
            )}
                <option value={selectedType}>
                    {definition
                        ? definition.name
                        : `Existing: ${selectedType}`}
                </option>
            {/if}

            {#each definitions as item (item.id)}
                <option value={item.id}>
                    {item.name}
                </option>
            {/each}
        </select>
    </label>

    {#if loading}
        <p class="muted">
            Loading component catalog...
        </p>
    {/if}

    {#if catalogError}
        <p class="error" role="alert">
            {catalogError}
        </p>
    {/if}

    {#if definition}
        <p class="description">
            {definition.description}
        </p>

        {#if definition.parameters.length > 0}
            <div class="parameters">
                {#each definition.parameters as parameter (parameter.id)}
                    <label class="field parameter">
                        <span>
                            {parameter.name}

                            ({parameter.unit})

                            {#if parameter.required}
                                <span class="required">*</span>
                            {/if}
                        </span>

                        <input
                                type="number"
                                step="1"
                                min={parameter.minimum}
                                max={parameter.maximum}
                                value={parameterValue(parameter)}
                                placeholder="Enter value"
                                aria-invalid={
                                parameterInvalid(parameter)
                            }
                                disabled={disabled}
                                oninput={(event) =>
                                changeParameter(
                                    parameter.id,
                                    event.currentTarget.value
                                )
                            }
                        />

                        {#if parameter.description}
                            <small>
                                {parameter.description}
                            </small>
                        {/if}

                        {#if parameterInvalid(parameter)}
                            <small class="error">
                                Enter an integer between
                                {parameter.minimum} and
                                {parameter.maximum}.
                            </small>
                        {/if}
                    </label>
                {/each}
            </div>
        {/if}

        {#if unknownParameters.length > 0}
            <div class="unknown-parameters">
                <strong>
                    Unrecognized parameters
                </strong>

                {#each unknownParameters as id}
                    <div class="unknown-parameter">
                        <span>{id}</span>

                        <span>
                            {mapping.component?.parameters?.[id]}
                        </span>

                        <button
                                type="button"
                                disabled={disabled}
                                onclick={() =>
                                removeParameter(id)
                            }
                        >
                            Remove
                        </button>
                    </div>
                {/each}
            </div>
        {/if}

        {#if definition.terminals.length > 0}
            <div class="terminals">
                {#each definition.terminals as terminal}
                    <span
                            class="terminal"
                            title={terminal.description}
                    >
                        {terminal.label}
                        · {terminal.role}
                    </span>
                {/each}
            </div>
        {:else if !definition.external}
            <p class="muted">
                Onboard component. No external
                physical terminals.
            </p>
        {/if}
    {:else if selectedType && !loading}
        <p class="warning">
            This component is not available for the
            current mapping direction or catalog.
            Its existing configuration is preserved
            until you explicitly replace or remove it.
        </p>
    {/if}

    {#if checking}
        <p class="muted" role="status">
            Checking board compatibility...
        </p>
    {:else if validationError}
        <p class="error" role="alert">
            {validationError}
        </p>
    {:else if result}
        <div class="compatibility" role="status">
            <strong
                    class:compatible={
                    result.status === "compatible"
                }
                    class:warning={
                    result.status === "conditional"
                }
                    class:error={
                    result.status === "incompatible"
                }
            >
                {statusLabel(result.status)}
            </strong>

            {#each result.diagnostics as diagnostic}
                <p
                        class:error={
                        diagnostic.severity === "error"
                    }
                        class:warning={
                        diagnostic.severity === "warning"
                    }
                        class:muted={
                        diagnostic.severity === "info"
                    }
                >
                    {diagnostic.message}
                </p>
            {/each}
        </div>
    {:else if !selectedType}
        <p class="muted">
            Component selection is optional for
            firmware compilation.
        </p>
    {/if}
</section>

<style>
    .component-editor {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);

        min-width: 0;
        padding: var(--space-md);

        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-sm);
    }

    .identity {
        display: flex;
        flex-direction: column;
        gap: 4px;
    }

    strong {
        font-size: 13px;
        font-weight: 600;
    }

    p {
        margin: 0;
        font-size: 12px;
        line-height: 1.5;
        overflow-wrap: anywhere;
    }

    .muted,
    .description,
    small {
        color: var(--text-secondary);
        font-size: 12px;
    }

    .pin,
    .terminal {
        padding: 4px 8px;

        background: var(--bg-toolbar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);

        font-size: 11px;
    }

    .field {
        display: flex;
        flex-direction: column;
        gap: 5px;

        min-width: 0;

        font-size: 12px;
    }

    .field > span {
        color: var(--text-secondary);
    }

    select,
    input {
        box-sizing: border-box;

        width: 100%;
        min-width: 0;

        padding: var(--space-sm);

        color: inherit;
        background: var(--bg-toolbar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    select:focus-visible,
    input:focus-visible {
        outline: 1px solid var(--accent);
    }

    input[aria-invalid="true"] {
        border-color: #e57373;
    }

    .parameters {
        display: grid;

        grid-template-columns:
            repeat(auto-fit, minmax(180px, 1fr));

        gap: var(--space-md);
    }

    .required {
        color: #e5bd76;
    }

    small {
        line-height: 1.4;
    }

    .terminals {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-xs);
    }

    .compatibility,
    .unknown-parameters {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);

        padding-top: var(--space-md);

        border-top: 1px solid var(--border-color);
    }

    .unknown-parameter {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: var(--space-sm);

        font-size: 12px;
    }

    .unknown-parameter button {
        margin-left: auto;
        font-size: 11px;
    }

    .compatible {
        color: #82c994;
    }

    .warning {
        color: #e5bd76;
    }

    .error {
        color: #e57373;
    }

    button:disabled,
    select:disabled,
    input:disabled {
        opacity: 0.6;
    }
</style>

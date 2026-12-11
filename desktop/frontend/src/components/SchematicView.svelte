
<script lang="ts">
    import SchematicSymbol from "./SchematicSymbol.svelte";

    import {
        svgPoints
    } from "../services/circuit";

    import type {
        SchematicScene,
        SchematicTerminal
    } from "../services/circuit";

    interface Props {
        scene: SchematicScene;

        selectedComponentId?: string;
        selectedNetId?: string;

        onSelectComponent?: (id: string) => void;
        onSelectNet?: (id: string) => void;
    }

    let {
        scene,
        selectedComponentId = $bindable(""),
        selectedNetId = $bindable(""),
        onSelectComponent,
        onSelectNet
    }: Props = $props();

    let zoom = $state(100);

    let viewport = $state<HTMLDivElement>();

    let viewportWidth = $state(0);

    let showGrid = $state(true);

    let showNetLabels = $state(true);

    let selectedSymbol = $derived(
        scene.symbols.find(
            symbol =>
                symbol.id === selectedComponentId
        )
    );

    let selectedOnboard = $derived(
        scene.onboardComponents.find(
            component =>
                component.id === selectedComponentId
        )
    );

    let selectedNet = $derived(
        scene.nets.find(
            net => net.id === selectedNetId
        )
    );

    let terminalCount = $derived(
        scene.symbols.reduce(
            (count, symbol) =>
                count + symbol.terminals.length,
            0
        )
    );

    let canvasWidth = $derived(
        Math.max(
            1,
            (viewportWidth || scene.width) *
            zoom / 100
        )
    );

    let canvasHeight = $derived(
        canvasWidth * scene.height / scene.width
    );

    function changeZoom(amount: number) {
        zoom = Math.max(
            50,
            Math.min(300, zoom + amount)
        );
    }

    function fitView() {
        zoom = 100;

        if (viewport) {
            viewport.scrollLeft = 0;
            viewport.scrollTop = 0;
        }
    }

    function selectComponent(id: string) {
        selectedComponentId = id;

        onSelectComponent?.(id);
    }

    function selectNet(id: string) {
        selectedNetId = id;

        onSelectNet?.(id);
    }

    function activate(
        event: KeyboardEvent,
        action: () => void
    ) {
        if (
            event.key === "Enter" ||
            event.key === " "
        ) {
            event.preventDefault();

            action();
        }
    }

    function netOpacity(id: string): number {
        return !selectedNetId ||
        selectedNetId === id
            ? 1
            : 0.18;
    }

    function netColor(id: string): string {
        return selectedNetId === id
            ? "#b07d16"
            : "#356b4f";
    }

    function labelAnchor(
        terminal: SchematicTerminal
    ): "start" | "end" {
        const end =
            terminal.stub[terminal.stub.length - 1];

        return end &&
        end.x < terminal.position.x
            ? "end"
            : "start";
    }

    function endpointLabel(
        ownerId: string,
        terminalId: string
    ): string {
        const symbol = scene.symbols.find(
            item => item.id === ownerId
        );

        return `${symbol?.reference ?? ownerId}.${terminalId}`;
    }
</script>

<section class="schematic-view">
    <div class="toolbar">
        <div class="zoom-controls">
            <button
                    type="button"
                    aria-label="Zoom out"
                    disabled={zoom <= 50}
                    onclick={() => changeZoom(-25)}
            >
                −
            </button>

            <span class="zoom-value">
                {zoom}%
            </span>

            <button
                    type="button"
                    aria-label="Zoom in"
                    disabled={zoom >= 300}
                    onclick={() => changeZoom(25)}
            >
                +
            </button>

            <button
                    type="button"
                    onclick={fitView}
            >
                Fit width
            </button>
        </div>

        <div class="display-controls">
            <label>
                <input
                        type="checkbox"
                        bind:checked={showGrid}
                />
                Grid
            </label>

            <label>
                <input
                        type="checkbox"
                        bind:checked={showNetLabels}
                />
                Net labels
            </label>
        </div>
    </div>

    <div class="selection-toolbar">
        <label>
            Electrical net

            <select
                    value={selectedNetId}
                    onchange={(event) =>
                    selectNet(event.currentTarget.value)}
            >
                <option value="">
                    All electrical nets
                </option>

                {#each scene.nets as net (net.id)}
                    <option value={net.id}>
                        {net.id}
                    </option>
                {/each}
            </select>
        </label>

        <label>
            Component

            <select
                    value={selectedComponentId}
                    onchange={(event) =>
                    selectComponent(
                        event.currentTarget.value
                    )}
            >
                <option value="">
                    No selection
                </option>

                {#each scene.symbols as symbol (symbol.id)}
                    <option value={symbol.id}>
                        {symbol.reference} — {symbol.name}
                    </option>
                {/each}

                {#each scene.onboardComponents as component (component.id)}
                    <option value={component.id}>
                        Onboard — {component.name}
                    </option>
                {/each}
            </select>
        </label>

        <button
                type="button"
                onclick={() => {
                selectComponent("");
                selectNet("");
            }}
        >
            Clear selection
        </button>
    </div>

    <div
            class="viewport"
            bind:this={viewport}
            bind:clientWidth={viewportWidth}
    >
        <svg
                xmlns="http://www.w3.org/2000/svg"
                viewBox={`0 0 ${scene.width} ${scene.height}`}
                width={canvasWidth}
                height={canvasHeight}
                aria-label="Electrical schematic"
        >
            <rect
                    width={scene.width}
                    height={scene.height}
                    fill="#f7f8f4"
            />

            {#if showGrid}
                {#each Array.from(
                    { length: Math.ceil(scene.width / 20) },
                    (_, index) => index * 20
                ) as x}
                    <path
                            d={`M${x} 0 V${scene.height}`}
                            stroke="#657465"
                            opacity="0.09"
                            pointer-events="none"
                    />
                {/each}

                {#each Array.from(
                    { length: Math.ceil(scene.height / 20) },
                    (_, index) => index * 20
                ) as y}
                    <path
                            d={`M0 ${y} H${scene.width}`}
                            stroke="#657465"
                            opacity="0.09"
                            pointer-events="none"
                    />
                {/each}
            {/if}

            <!-- Electrical symbol bodies. -->

            {#each scene.symbols as symbol (symbol.id)}
                <g
                        role="button"
                        tabindex="0"
                        aria-label={`Inspect ${symbol.reference}, ${symbol.name}`}
                        aria-pressed={selectedComponentId === symbol.id}
                        class="selectable"
                        onclick={() =>
                        selectComponent(symbol.id)}
                        onkeydown={(event) =>
                        activate(
                            event,
                            () => selectComponent(symbol.id)
                        )}
                >
                    <title>
                        {symbol.reference} — {symbol.name}
                                · {symbol.value}
                    </title>

                    <rect
                            x={symbol.bounds.x - 6}
                            y={symbol.bounds.y - 6}
                            width={symbol.bounds.width + 12}
                            height={symbol.bounds.height + 12}
                            fill="transparent"
                    />

                    <SchematicSymbol
                            {symbol}
                            selected={
                            selectedComponentId === symbol.id
                        }
                    />
                </g>
            {/each}

            <!--
                Terminal connections are taken
                directly from the generated scene.

                Equal net identifiers represent
                electrical connectivity.
            -->

            {#each scene.symbols as symbol (symbol.id)}
                {#each symbol.terminals as terminal (terminal.endpoint.terminalId)}
                    {@const end = terminal.stub[terminal.stub.length - 1]}

                    <g
                            role="button"
                            tabindex="0"
                            class="selectable"
                            aria-label={`Select net ${terminal.netId}, ${symbol.reference}.${terminal.endpoint.terminalId}`}
                            aria-pressed={selectedNetId === terminal.netId}
                            onclick={() =>
                            selectNet(terminal.netId)}
                            onkeydown={(event) =>
                            activate(
                                event,
                                () => selectNet(terminal.netId)
                            )}
                    >
                        <title>
                            {symbol.reference}.
                                    {terminal.endpoint.terminalId}
                                    — {terminal.netId}
                        </title>

                        <g opacity={netOpacity(terminal.netId)}>
                            <polyline
                                    points={svgPoints(terminal.stub)}
                                    fill="none"
                                    stroke={netColor(terminal.netId)}
                                    stroke-width={
                                    selectedNetId === terminal.netId
                                        ? 4
                                        : 2
                                }
                            />

                            {#if end}
                                <circle
                                        cx={end.x}
                                        cy={end.y}
                                        r="3"
                                        fill={netColor(terminal.netId)}
                                />
                            {/if}

                            {#if showNetLabels}
                                <text
                                        x={terminal.labelPosition.x}
                                        y={terminal.labelPosition.y}
                                        text-anchor={labelAnchor(terminal)}
                                        fill={netColor(terminal.netId)}
                                        font-size="12"
                                        font-weight={
                                        selectedNetId === terminal.netId
                                            ? "600"
                                            : "400"
                                    }
                                >
                                    {terminal.netId}
                                </text>
                            {/if}
                        </g>

                        <!-- Larger pointer target. -->

                        <polyline
                                points={svgPoints(terminal.stub)}
                                fill="none"
                                stroke="transparent"
                                stroke-width="16"
                                pointer-events="stroke"
                        />
                    </g>
                {/each}
            {/each}
        </svg>
    </div>

    <div class="statistics">
        <span>
            {scene.symbols.length} symbols
        </span>

        <span>
            {terminalCount} electrical terminals
        </span>

        <span>
            {scene.nets.length} nets
        </span>

        <span>
            {scene.onboardComponents.length}
            onboard components
        </span>
    </div>

    {#if selectedSymbol}
        <section class="inspector">
            <div class="inspector-heading">
                <strong>
                    {selectedSymbol.reference}
                    — {selectedSymbol.name}
                </strong>

                {#if selectedSymbol.generated}
                    <span class="secondary">
                        Automatically generated
                    </span>
                {/if}
            </div>

            <dl>
                <dt>Symbol type</dt>
                <dd>{selectedSymbol.kind}</dd>

                <dt>Value</dt>
                <dd>{selectedSymbol.value}</dd>

                {#if selectedSymbol.variable}
                    <dt>Variable</dt>
                    <dd>{selectedSymbol.variable}</dd>
                {/if}
            </dl>

            {#if selectedSymbol.terminals.length > 0}
                <h4>Electrical connections</h4>

                {#each selectedSymbol.terminals as terminal (terminal.endpoint.terminalId)}
                    <button
                            type="button"
                            class="connection"
                            onclick={() =>
                            selectNet(terminal.netId)}
                    >
                        <span>{terminal.label}</span>

                        <span class="secondary">→</span>

                        <span>{terminal.netId}</span>
                    </button>
                {/each}
            {/if}
        </section>
    {/if}

    {#if selectedNet}
        <section class="inspector">
            <div class="inspector-heading">
                <strong>{selectedNet.id}</strong>

                <span class="secondary">
                    {selectedNet.endpoints.length}
                    electrical endpoints
                </span>
            </div>

            <dl>
                <dt>Name</dt>
                <dd>{selectedNet.name}</dd>

                <dt>Category</dt>
                <dd>{selectedNet.kind}</dd>
            </dl>

            <h4>Connected terminals</h4>

            {#each selectedNet.endpoints as endpoint}
                <button
                        type="button"
                        class="connection"
                        onclick={() =>
                        selectComponent(endpoint.ownerId)}
                >
                    {endpointLabel(
                        endpoint.ownerId,
                        endpoint.terminalId
                    )}
                </button>
            {/each}
        </section>
    {/if}

    {#if selectedOnboard}
        <section class="inspector">
            <strong>{selectedOnboard.name}</strong>

            <dl>
                <dt>Variable</dt>
                <dd>{selectedOnboard.variable}</dd>

                <dt>Peripheral</dt>
                <dd>{selectedOnboard.peripheralId}</dd>

                <dt>Board pin</dt>
                <dd>{selectedOnboard.boardPinId}</dd>
            </dl>

            <p class="secondary">
                This component is already connected
                internally on the selected board.
            </p>
        </section>
    {/if}

    {#if scene.onboardComponents.length > 0}
        <section class="inspector">
            <strong>Onboard components</strong>

            {#each scene.onboardComponents as component (component.id)}
                <button
                        type="button"
                        class="connection"
                        onclick={() =>
                        selectComponent(component.id)}
                >
                    {component.name}
                    · {component.boardPinId}
                    · {component.variable}
                </button>
            {/each}
        </section>
    {/if}

    {#if !showNetLabels}
        <p class="notice">
            Net labels are hidden. Enable labels
            to identify electrical connectivity.
        </p>
    {/if}

    <p class="notice">
        Matching net identifiers represent
        electrically connected terminals, even
        without a continuous drawn wire.
        This schematic is an engineering proposal,
        not a complete electrical safety assessment.
    </p>
</section>

<style>
    .schematic-view {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
        min-width: 0;
    }

    .toolbar,
    .selection-toolbar {
        display: flex;
        align-items: center;
        justify-content: space-between;
        flex-wrap: wrap;
        gap: var(--space-md);
    }

    .zoom-controls,
    .display-controls {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: var(--space-sm);
    }

    .zoom-value {
        min-width: 48px;
        text-align: center;
        font-size: 12px;
        font-variant-numeric: tabular-nums;
    }

    button,
    select {
        padding: 6px 10px;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        color: inherit;
        background: var(--bg-toolbar);
        font-size: 12px;
    }

    button {
        cursor: pointer;
    }

    button:hover:not(:disabled) {
        background: var(--bg-hover);
    }

    button:disabled {
        opacity: 0.4;
        cursor: default;
    }

    button:focus-visible,
    select:focus-visible {
        outline: 2px solid var(--accent);
    }

    .display-controls label {
        display: flex;
        align-items: center;
        gap: 5px;
        font-size: 12px;
    }

    .selection-toolbar label {
        display: flex;
        flex-direction: column;
        flex: 1;
        min-width: 160px;
        gap: 5px;
        color: var(--text-secondary);
        font-size: 11px;
    }

    .selection-toolbar select {
        width: 100%;
    }

    .selection-toolbar button {
        align-self: end;
    }

    .viewport {
        width: 100%;
        min-height: 250px;
        max-height: 65vh;
        overflow: auto;
        background: #f7f8f4;
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    svg {
        display: block;
        max-width: none;
    }

    .selectable {
        cursor: pointer;
    }

    .selectable:focus-visible {
        outline: 2px solid #b18a30;
        outline-offset: 3px;
    }

    .statistics {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-md);
        padding-bottom: var(--space-sm);
        border-bottom: 1px solid var(--border-color);
        font-size: 11px;
        color: var(--text-secondary);
    }

    .inspector {
        min-width: 0;
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        font-size: 12px;
    }

    .inspector-heading {
        display: flex;
        justify-content: space-between;
        flex-wrap: wrap;
        gap: var(--space-sm);
    }

    .secondary {
        color: var(--text-secondary);
        font-size: 11px;
    }

    dl {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 8px;
        margin: 12px 0 0;
    }

    dt {
        color: var(--text-secondary);
    }

    dd {
        margin: 0;
        overflow-wrap: anywhere;
        text-align: right;
    }

    h4 {
        margin: 16px 0 8px;
        font-size: 12px;
    }

    .connection {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 8px;
        width: 100%;
        margin-top: 6px;
        text-align: left;
        overflow-wrap: anywhere;
        font-family: var(--font-code);
        font-size: 11px;
    }

    .notice {
        margin: 0;
        color: #dfbc78;
        font-size: 11px;
        line-height: 1.5;
    }
</style>


<script lang="ts">
    import PhysicalBoard from "./PhysicalBoard.svelte";
    import PhysicalComponent from "./PhysicalComponent.svelte";

    import {
        svgPoints
    } from "../services/circuit";

    import type {
        WiringScene
    } from "../services/circuit";

    interface Props {
        scene: WiringScene;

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

    let showTerminals = $state(true);

    let showJunctions = $state(true);

    let netIds = $derived(
        Array.from(
            new Set(
                scene.wires.map(wire => wire.netId)
            )
        ).sort()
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

    let highlightedTerminals = $derived(
        scene.nodes
            .filter(item =>
                item.node.kind === "board" &&
                selectedNetId !== "" &&
                item.node.netId === selectedNetId
            )
            .map(item => item.node.terminalId ?? "")
    );

    let selectedComponent = $derived(
        scene.components.find(
            component =>
                component.id === selectedComponentId
        )
    );

    let selectedWires = $derived(
        selectedNetId
            ? scene.wires.filter(
                wire => wire.netId === selectedNetId
            )
            : []
    );

    let junctionCount = $derived(
        scene.nodes.filter(
            item => item.node.kind === "junction"
        ).length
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

    function nodeColor(
        netId: string
    ): string {
        return scene.wires.find(
            wire => wire.netId === netId
        )?.color ?? "#c0c5cc";
    }

    function netOpacity(
        netId: string
    ): number {
        return !selectedNetId ||
        selectedNetId === netId
            ? 1
            : 0.16;
    }
</script>

<section class="physical-view">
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
                        bind:checked={showTerminals}
                />
                Terminals
            </label>

            <label>
                <input
                        type="checkbox"
                        bind:checked={showJunctions}
                />
                Junctions
            </label>
        </div>
    </div>

    <div class="selection-toolbar">
        <label>
            Electrical net

            <select
                    value={selectedNetId}
                    onchange={(event) =>
                    selectNet(
                        event.currentTarget.value
                    )
                }
            >
                <option value="">
                    All connections
                </option>

                {#each netIds as id}
                    <option value={id}>
                        {id}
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
                    )
                }
            >
                <option value="">
                    No selection
                </option>

                {#each scene.components as component (component.id)}
                    <option value={component.id}>
                        {component.instance.label}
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
                aria-label={`Physical wiring diagram for ${scene.board.name}`}
        >
            <rect
                    x="0"
                    y="0"
                    width={scene.width}
                    height={scene.height}
                    fill="#15191e"
            />

            <!-- Background drafting grid. -->

            {#each Array.from(
                { length: Math.ceil(scene.width / 40) },
                (_, index) => index * 40
            ) as x}
                <path
                        d={`M${x} 0 V${scene.height}`}
                        stroke="#ffffff"
                        opacity="0.035"
                        pointer-events="none"
                />
            {/each}

            {#each Array.from(
                { length: Math.ceil(scene.height / 40) },
                (_, index) => index * 40
            ) as y}
                <path
                        d={`M0 ${y} H${scene.width}`}
                        stroke="#ffffff"
                        opacity="0.035"
                        pointer-events="none"
                />
            {/each}

            <!-- Board body and header terminals. -->

            <PhysicalBoard
                    board={scene.board}
                    {highlightedTerminals}
            />

            <!--
                Draw the backend's actual routes.
                Transparent paths enlarge the
                clickable area of each wire.
            -->

            {#each scene.wires as wire (wire.id)}
                <g
                        role="button"
                        tabindex="0"
                        aria-label={`Select electrical net ${wire.netId}`}
                        aria-pressed={selectedNetId === wire.netId}
                        onclick={() => selectNet(wire.netId)}
                        onkeydown={(event) =>
                        activate(
                            event,
                            () => selectNet(wire.netId)
                        )
                    }
                        class="selectable"
                >
                    <title>
                        {wire.netId}
                                · {wire.fromNodeId}
                                → {wire.toNodeId}
                    </title>

                    <!-- Dark outline helps distinguish
                         overlapping colored paths. -->

                    <polyline
                            points={svgPoints(wire.points)}
                            fill="none"
                            stroke="#15191e"
                            stroke-width="7"
                            opacity={netOpacity(wire.netId)}
                            stroke-linejoin="round"
                            stroke-linecap="round"
                    />

                    <polyline
                            points={svgPoints(wire.points)}
                            fill="none"
                            stroke={wire.color}
                            stroke-width={
                            selectedNetId === wire.netId
                                ? 5
                                : 3
                        }
                            opacity={netOpacity(wire.netId)}
                            stroke-linejoin="round"
                            stroke-linecap="round"
                    />

                    <polyline
                            points={svgPoints(wire.points)}
                            fill="none"
                            stroke="transparent"
                            stroke-width="16"
                            pointer-events="stroke"
                    />
                </g>
            {/each}

            <!-- External component bodies. -->

            {#each scene.components as component (component.id)}
                <g
                        role="button"
                        tabindex="0"
                        aria-label={`Inspect ${component.instance.label}`}
                        aria-pressed={selectedComponentId === component.id}
                        onclick={() =>
                        selectComponent(component.id)
                    }
                        onkeydown={(event) =>
                        activate(
                            event,
                            () => selectComponent(component.id)
                        )
                    }
                        class="selectable"
                >
                    <title>
                        {component.instance.label}
                    </title>

                    <rect
                            x={component.bounds.x - 8}
                            y={component.bounds.y - 8}
                            width={component.bounds.width + 16}
                            height={component.bounds.height + 16}
                            fill="transparent"
                    />

                    <PhysicalComponent
                            {component}
                            selected={
                            selectedComponentId === component.id
                        }
                    />
                </g>
            {/each}

            <!-- Physical allocation nodes. -->

            {#each scene.nodes as item (item.node.id)}
                {#if item.node.kind === "junction"}
                    {#if showJunctions}
                        <g
                                opacity={
                                netOpacity(item.node.netId)
                            }
                        >
                            <title>
                                External distribution junction:
                                        {item.node.netId}
                            </title>

                            <circle
                                    cx={item.position.x}
                                    cy={item.position.y}
                                    r="9"
                                    fill="#15191e"
                                    stroke={nodeColor(item.node.netId)}
                                    stroke-width="2"
                            />

                            <circle
                                    cx={item.position.x}
                                    cy={item.position.y}
                                    r="4"
                                    fill={nodeColor(item.node.netId)}
                            />

                            <text
                                    x={item.position.x + 13}
                                    y={item.position.y - 12}
                                    fill="#d0d6dc"
                                    font-size="11"
                            >
                                Junction
                            </text>
                        </g>
                    {/if}

                {:else if showTerminals}
                    <g pointer-events="none">
                        <title>
                            {item.node.ownerId}.
                                    {item.node.terminalId}
                                    · {item.node.netId}
                        </title>

                        <circle
                                cx={item.position.x}
                                cy={item.position.y}
                                r="5"
                                fill={nodeColor(item.node.netId)}
                                stroke="#15191e"
                                stroke-width="2"
                                opacity={
                                netOpacity(item.node.netId)
                            }
                        />
                    </g>
                {/if}
            {/each}
        </svg>
    </div>

    <div class="legend">
        <span>
            <i style:background="#65A9E8"></i>
            Signal
        </span>

        <span>
            <i style:background="#929CA8"></i>
            Ground
        </span>

        <span>
            <i style:background="#E47769"></i>
            Power
        </span>

        <span>
            <i style:background="#DDB65F"></i>
            Intermediate
        </span>
    </div>

    <div class="statistics">
        <span>
            {scene.components.length}
            external components
        </span>

        <span>
            {scene.wires.length} wires
        </span>

        <span>
            {netIds.length} nets
        </span>

        <span>
            {junctionCount} junctions
        </span>
    </div>

    {#if selectedComponent}
        <section class="inspector">
            <div class="inspector-heading">
                <strong>
                    {selectedComponent.instance.label}
                </strong>

                {#if selectedComponent.generated}
                    <span class="generated">
                        Automatically generated
                    </span>
                {/if}
            </div>

            <dl>
                <dt>Component type</dt>
                <dd>
                    {selectedComponent.instance.definitionId}
                </dd>

                <dt>Variable</dt>
                <dd>
                    {selectedComponent.variable}
                </dd>

                {#each Object.entries(
                    selectedComponent.instance.parameters ?? {}
                ) as [key, value]}
                    <dt>
                        {key.replaceAll("_", " ")}
                    </dt>
                    <dd>{value}</dd>
                {/each}
            </dl>
        </section>
    {/if}

    {#if selectedNetId}
        <section class="inspector">
            <div class="inspector-heading">
                <strong>{selectedNetId}</strong>

                <span>
                    {selectedWires.length}
                    physical connections
                </span>
            </div>

            {#each selectedWires as wire (wire.id)}
                <div class="connection">
                    <span>{wire.fromNodeId}</span>
                    <span>↔</span>
                    <span>{wire.toNodeId}</span>
                </div>
            {/each}
        </section>
    {/if}

    {#if scene.components.length === 0}
        <p class="notice">
            No external components are required
            for this circuit.
        </p>
    {/if}

    {#if junctionCount > 0}
        <p class="notice">
            Junctions require suitable external
            distribution hardware.
        </p>
    {/if}

    <p class="notice">
        Illustrative wiring proposal. Wire crossings
        do not establish electrical connections.
        Verify board terminals, component packages,
        electrical limits and wiring before deployment.
    </p>
</section>

<style>
    .physical-view {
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
        background: #15191e;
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
        outline: 2px solid #e8bc55;
        outline-offset: 3px;
    }

    .legend,
    .statistics {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-md);
        font-size: 11px;
        color: var(--text-secondary);
    }

    .legend span {
        display: flex;
        align-items: center;
        gap: 6px;
    }

    .legend i {
        display: inline-block;
        width: 14px;
        height: 4px;
        border-radius: 2px;
    }

    .statistics {
        padding-bottom: var(--space-sm);
        border-bottom: 1px solid var(--border-color);
    }

    .inspector {
        padding: var(--space-md);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        background: var(--bg-workspace);
        font-size: 12px;
        min-width: 0;
    }

    .inspector-heading {
        display: flex;
        justify-content: space-between;
        flex-wrap: wrap;
        gap: var(--space-sm);
    }

    .generated {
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

    .connection {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 8px;
        margin-top: 8px;
        font-family: var(--font-code);
        font-size: 11px;
        overflow-wrap: anywhere;
    }

    .notice {
        margin: 0;
        color: #dfbc78;
        font-size: 11px;
        line-height: 1.5;
    }
</style>

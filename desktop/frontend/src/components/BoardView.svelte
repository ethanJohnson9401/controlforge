
<script lang="ts">
    import type {
        BoardDetails,
        BoardFeature,
        PhysicalTerminal
    } from "../services/board";

    interface Props {
        board: BoardDetails;
        selectedTerminal?: string;
        highlightedPins?: string[];
        onSelect?: (terminal: PhysicalTerminal) => void;
    }

    let {
        board,
        selectedTerminal = "",
        highlightedPins = [],
        onSelect
    }: Props = $props();

    let terminals = $derived(
        board.geometry.headers.flatMap(
            header => header.terminals
        )
    );

    let selected = $derived(
        terminals.find(
            terminal => terminal.id === selectedTerminal
        )
    );

    function isSelected(
        terminal: PhysicalTerminal
    ): boolean {
        return selectedTerminal === terminal.id;
    }

    function isRelated(
        terminal: PhysicalTerminal
    ): boolean {
        return Boolean(
            selected?.electricalId &&
            terminal.electricalId === selected.electricalId
        );
    }

    function isHighlighted(
        terminal: PhysicalTerminal
    ): boolean {
        return terminal.electricalId !== undefined &&
            highlightedPins.includes(terminal.electricalId);
    }

    function featureColor(
        feature: BoardFeature
    ): string {
        switch (feature.kind) {
            case "connector":
                return feature.id === "usb"
                    ? "#b6c0c7"
                    : "#282d32";

            case "microcontroller":
                return "#22262b";

            case "wireless-module":
                return "#b5bec3";

            case "led-matrix":
                return "#173e40";

            case "button":
                return "#8f989e";

            case "led":
                return "#ffd166";

            case "auxiliary-connector":
                return "#e2e4e2";

            default:
                return "#30383c";
        }
    }

    function featureTextColor(
        feature: BoardFeature
    ): string {
        if (
            feature.id === "usb" ||
            feature.kind === "wireless-module" ||
            feature.kind === "auxiliary-connector"
        ) {
            return "#25282c";
        }

        return "#f0f4f5";
    }

    function terminalColor(
        terminal: PhysicalTerminal
    ): string {
        if (isSelected(terminal)) {
            return "#f5cb62";
        }

        if (isRelated(terminal)) {
            return "#e2bd68";
        }

        if (isHighlighted(terminal)) {
            return "#79b7ff";
        }

        if (!terminal.connectable) {
            return "#737b84";
        }

        if (terminal.electricalId === "GND") {
            return "#a2aab3";
        }

        if (
            terminal.electricalId === "5V" ||
            terminal.electricalId === "3V3"
        ) {
            return "#ef7777";
        }

        return "#9bafb7";
    }

    function selectTerminal(
        terminal: PhysicalTerminal
    ) {
        onSelect?.(terminal);
    }
</script>

<div class="board-view">
    <svg
            viewBox="-65 -150 1130 1080"
            aria-label={`${board.name} physical connector layout`}
            role="group"
            xmlns="http://www.w3.org/2000/svg"
    >
        <g transform="scale(1 0.78)">
            <!-- PCB outline -->

            <path
                    d="M0 0 H950 L1000 65 V935 L950 1000 H0 Z"
                    class="pcb"
                    stroke="#8fa9ae"
                    stroke-width="3"
            />

            <!-- Physical features supplied by Go. -->

            {#each board.geometry.features as feature (feature.id)}
                <g>
                    <rect
                            x={feature.position.x}
                            y={feature.position.y}
                            width={feature.width}
                            height={feature.height}
                            rx="8"
                            fill={featureColor(feature)}
                            stroke="#829197"
                            stroke-width="2"
                    />

                    {#if feature.kind === "led-matrix"}
                        {#each Array.from(
                            { length: 96 },
                            (_, index) => index
                        ) as index}
                            <circle
                                    cx={
                                    feature.position.x +
                                    feature.width *
                                    ((index % 12) + 0.5) / 12
                                }
                                    cy={
                                    feature.position.y +
                                    feature.height *
                                    (Math.floor(index / 12) + 0.5) / 8
                                }
                                    r="8"
                                    fill="#d8d098"
                            />
                        {/each}
                    {:else if feature.kind === "button"}
                        <circle
                                cx={
                                feature.position.x +
                                feature.width / 2
                            }
                                cy={
                                feature.position.y +
                                feature.height / 2
                            }
                                r={
                                Math.min(
                                    feature.width,
                                    feature.height
                                ) / 3
                            }
                                fill="#d4d9dc"
                        />
                    {:else if feature.kind === "led"}
                        <text
                                x={
                                feature.position.x +
                                feature.width + 12
                            }
                                y={
                                feature.position.y +
                                feature.height
                            }
                                fill="#f0f4f5"
                                font-size="22"
                        >
                            {feature.label}
                        </text>
                    {:else}
                        <text
                                x={
                                feature.position.x +
                                feature.width / 2
                            }
                                y={
                                feature.position.y +
                                feature.height / 2
                            }
                                text-anchor="middle"
                                dominant-baseline="middle"
                                font-size={
                                Math.min(
                                    27,
                                    feature.width / 7
                                )
                            }
                                fill={featureTextColor(feature)}
                        >
                            {feature.label}
                        </text>
                    {/if}
                </g>
            {/each}

            <!-- Board identity. -->

            <text
                    x="440"
                    y="300"
                    font-size="35"
                    font-weight="600"
                    text-anchor="middle"
                    fill="#ffffff"
            >
                {board.manufacturer}
            </text>

            <text
                    x="440"
                    y="347"
                    font-size="29"
                    text-anchor="middle"
                    fill="#ffffff"
            >
                {board.name.replace(
                    board.manufacturer,
                    ""
                ).trim()}
            </text>

            <!-- Physical terminals. -->

            {#each terminals as terminal (terminal.id)}
                <g
                        role="button"
                        tabindex="0"
                        aria-label={
                        `${terminal.label}, ${terminal.id}`
                    }
                        aria-pressed={isSelected(terminal)}
                        class="terminal"
                        onclick={() =>
                        selectTerminal(terminal)
                    }
                        onkeydown={(event) => {
                        if (
                            event.key === "Enter" ||
                            event.key === " "
                        ) {
                            event.preventDefault();

                            selectTerminal(terminal);
                        }
                    }}
                >
                    <title>
                        {terminal.label}
                                — {terminal.id}
                    </title>

                    <rect
                            x={terminal.position.x - 17}
                            y={terminal.position.y - 22}
                            width="34"
                            height="44"
                            rx="4"
                            fill="#20262b"
                            stroke={terminalColor(terminal)}
                            stroke-width={
                            isSelected(terminal) ? 5 : 2
                        }
                    />

                    <rect
                            x={terminal.position.x - 7}
                            y={terminal.position.y - 10}
                            width="14"
                            height="20"
                            rx="2"
                            fill={
                            isSelected(terminal)
                                ? "#f5cb62"
                                : "#0f1417"
                        }
                    />

                    <text
                            x={terminal.position.x}
                            y={
                            terminal.position.y < 500
                                ? -17
                                : 1040
                        }
                            font-size="24"
                            fill="currentColor"
                            text-anchor={
                            terminal.position.y < 500
                                ? "start"
                                : "end"
                        }
                            transform={
                            `rotate(-65 ${
                                terminal.position.x
                            } ${
                                terminal.position.y < 500
                                    ? -17
                                    : 1040
                            })`
                        }
                    >
                        {terminal.label}
                    </text>

                    <!-- Larger invisible interaction target. -->

                    <rect
                            x={terminal.position.x - 19}
                            y={terminal.position.y - 28}
                            width="38"
                            height="56"
                            fill="transparent"
                    />
                </g>
            {/each}
        </g>
    </svg>

    <div class="legend">
        <span>
            <i class="selected-color"></i>
            Selected
        </span>

        <span>
            <i class="mapped-color"></i>
            Assigned GPIO
        </span>

        <span>
            <i class="restricted-color"></i>
            Restricted
        </span>
    </div>
</div>

<style>
    .board-view {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);

        min-width: 0;
        padding: var(--space-md);

        background: var(--bg-workspace);

        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    svg {
        display: block;
        width: 100%;
        height: auto;
        max-height: 430px;
    }

    .pcb {
        fill: #116b70;
    }

    .terminal {
        cursor: pointer;
        outline: none;
    }

    .terminal:hover > rect:first-of-type,
    .terminal:focus-visible > rect:first-of-type {
        stroke: #ffffff;
        stroke-width: 4;
    }

    .legend {
        display: flex;
        justify-content: center;
        flex-wrap: wrap;
        gap: var(--space-lg);

        color: var(--text-secondary);
        font-size: 11px;
    }

    .legend span {
        display: flex;
        align-items: center;
        gap: 5px;
    }

    .legend i {
        width: 8px;
        height: 8px;
        border-radius: 2px;
    }

    .selected-color {
        background: #f5cb62;
    }

    .mapped-color {
        background: #79b7ff;
    }

    .restricted-color {
        background: #737b84;
    }
</style>

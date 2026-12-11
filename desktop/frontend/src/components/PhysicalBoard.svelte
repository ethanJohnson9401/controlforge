
<script lang="ts">
    import type {
        PositionedBoard
    } from "../services/circuit";

    interface Props {
        board: PositionedBoard;
        highlightedTerminals?: string[];
    }

    let {
        board,
        highlightedTerminals = []
    }: Props = $props();

    let bounds = $derived(board.bounds);
    let geometry = $derived(board.geometry);

    let scaleX = $derived(
        bounds.width / geometry.width
    );

    let scaleY = $derived(
        bounds.height / geometry.height
    );

    function featureColor(kind: string): string {
        const value = kind.toLowerCase();

        if (value.includes("usb")) {
            return "#a8afb6";
        }

        if (value.includes("power") ||
            value.includes("barrel")) {
            return "#24282e";
        }

        if (value.includes("matrix")) {
            return "#154e55";
        }

        if (value.includes("reset") ||
            value.includes("button")) {
            return "#9ca5ae";
        }

        if (value.includes("led")) {
            return "#dfbd58";
        }

        return "#292e34";
    }

    function isHighlighted(id: string): boolean {
        return highlightedTerminals.includes(id);
    }
</script>

<g transform={`translate(${bounds.x} ${bounds.y})`}>
    <!--
        Illustrative board outline. The placement
        and feature coordinates come from Go.
    -->

    <path
            d={`
            M0 0
            H${bounds.width * 0.95}
            L${bounds.width} ${bounds.height * 0.065}
            V${bounds.height * 0.935}
            L${bounds.width * 0.95} ${bounds.height}
            H0 Z
        `}
            fill="#176970"
            stroke="#83a6ab"
            stroke-width="2"
    />

    {#each geometry.features as feature (feature.id)}
        {@const x = feature.position.x * scaleX}
        {@const y = feature.position.y * scaleY}
        {@const width = feature.width * scaleX}
        {@const height = feature.height * scaleY}

        <g>
            <title>{feature.label}</title>

            <rect
                    {x}
                    {y}
                    {width}
                    {height}
                    rx="3"
                    fill={featureColor(feature.kind)}
                    stroke="#8c989e"
                    stroke-width="0.8"
            />

            {#if feature.id.toLowerCase().includes("matrix")}
                {#each Array.from({ length: 96 }) as _, index}
                    <rect
                            x={x + (index % 12 + 0.25) * width / 12}
                            y={y + (Math.floor(index / 12) + 0.25) * height / 8}
                            width={width / 24}
                            height={height / 16}
                            rx="1"
                            fill="#bec8ba"
                    />
                {/each}
            {:else if width >= 85 && height >= 20}
                <text
                        x={x + width / 2}
                        y={y + height / 2 + 4}
                        text-anchor="middle"
                        font-size="10"
                        fill="#e0e5e7"
                >
                    {feature.label}
                </text>
            {/if}
        </g>
    {/each}

    <text
            x={bounds.width * 0.45}
            y={bounds.height * 0.32}
            text-anchor="middle"
            font-size="21"
            font-weight="600"
            fill="#ffffff"
    >
        {board.name}
    </text>

    {#each geometry.headers as header (header.id)}
        <g>
            <title>{header.name}</title>

            {#each header.terminals as terminal (terminal.id)}
                {@const x = terminal.position.x * scaleX}
                {@const y = terminal.position.y * scaleY}
                {@const upper = terminal.position.y < geometry.height / 2}

                <g>
                    <title>
                        {terminal.label}
                                {terminal.connectable
                                    ? ""
                                    : " (unavailable)"}
                    </title>

                    <rect
                            x={x - 8}
                            y={y - 8}
                            width="16"
                            height="16"
                            rx="2"
                            fill="#23282d"
                            stroke={isHighlighted(terminal.id)
                            ? "#e8bc55"
                            : "#59676d"}
                            stroke-width={isHighlighted(terminal.id)
                            ? 2.5
                            : 1}
                    />

                    <circle
                            cx={x}
                            cy={y}
                            r="3.5"
                            fill={terminal.connectable
                            ? "#c6ced1"
                            : "#72797f"}
                    />

                    <text
                            transform={`translate(${x} ${upper ? y - 12 : y + 12}) rotate(-60)`}
                            text-anchor={upper
                            ? "start"
                            : "end"}
                            font-size="11"
                            fill={isHighlighted(terminal.id)
                            ? "#e8bc55"
                            : "#d4dce0"}
                    >
                        {terminal.label}
                    </text>
                </g>
            {/each}
        </g>
    {/each}
</g>

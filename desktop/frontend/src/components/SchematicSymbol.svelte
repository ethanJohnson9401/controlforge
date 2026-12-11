
<script lang="ts">
    import type {
        SchematicSymbol
    } from "../services/circuit";

    interface Props {
        symbol: SchematicSymbol;
        selected?: boolean;
    }

    let {
        symbol,
        selected = false
    }: Props = $props();

    let bounds = $derived(symbol.bounds);
    let width = $derived(bounds.width);
    let height = $derived(bounds.height);

    const ink = "#343c34";
</script>

<g transform={`translate(${bounds.x} ${bounds.y})`}>
    {#if selected}
        <rect
                x="-10"
                y="-10"
                width={width + 20}
                height={height + 20}
                rx="4"
                fill="#f2ce70"
                fill-opacity="0.2"
                stroke="#b18a30"
                stroke-width="2"
                stroke-dasharray="6 4"
        />
    {/if}

    {#if symbol.kind === "board"}
        <rect
                x="0"
                y="0"
                {width}
                {height}
                fill="#f3e9c3"
                stroke={ink}
                stroke-width="2"
        />

        <text
                x={width / 2}
                y="-25"
                text-anchor="middle"
                font-size="17"
                font-weight="600"
                fill={ink}
        >
            {symbol.reference}
        </text>

        <text
                x={width / 2}
                y="24"
                text-anchor="middle"
                font-size="15"
                font-weight="600"
                fill={ink}
        >
            {symbol.name}
        </text>

        <text
                x={width / 2}
                y="42"
                text-anchor="middle"
                font-size="12"
                fill="#706b58"
        >
            {symbol.value}
        </text>

        {#each symbol.terminals as terminal (terminal.endpoint.terminalId)}
            {@const localX = terminal.position.x - bounds.x}
            {@const localY = terminal.position.y - bounds.y}

            <text
                    x={localX - 10}
                    y={localY + 4}
                    text-anchor="end"
                    font-size="13"
                    fill={ink}
            >
                {terminal.label}
            </text>
        {/each}

    {:else}
        <!--
            Electrical symbols use a normalized
            local coordinate system of 140 × 80.

            The left and right terminals are
            located at (0, 40) and (140, 40).
        -->

        <g
                transform={`scale(${width / 140} ${height / 80})`}
                stroke={ink}
                stroke-width="2"
                stroke-linejoin="round"
                stroke-linecap="round"
                fill="none"
        >
            {#if symbol.kind === "resistor"}
                <path d="M0 40 H35 M105 40 H140" />

                <rect
                        x="35"
                        y="27"
                        width="70"
                        height="26"
                        fill="#f7f8f4"
                />

            {:else if symbol.kind === "led"}
                <!-- Anode left, cathode right. -->

                <path d="M0 40 H47 M94 40 H140" />

                <path d="M47 20 V60 L92 40 Z" />

                <path d="M94 20 V60" />

                <!-- Light emission arrows. -->

                <path
                        d="
                        M72 19 L90 1
                        M81 1 H90 V10
                        M92 19 L110 1
                        M101 1 H110 V10
                    "
                        stroke-width="1.7"
                />

            {:else if symbol.kind === "push_button"}
                <path d="M0 40 H40 M100 40 H140" />

                <circle
                        cx="40"
                        cy="40"
                        r="4"
                        fill="#f7f8f4"
                />

                <circle
                        cx="100"
                        cy="40"
                        r="4"
                        fill="#f7f8f4"
                />

                <path
                        d="
                        M40 29 H100
                        M70 29 V10
                        M55 10 H85
                    "
                />

            {:else if symbol.kind === "switch"}
                <path d="M0 40 H40 M100 40 H140" />

                <circle
                        cx="40"
                        cy="40"
                        r="4"
                        fill="#f7f8f4"
                />

                <circle
                        cx="100"
                        cy="40"
                        r="4"
                        fill="#f7f8f4"
                />

                <path d="M44 37 L96 12" />

            {:else}
                <path d="M0 40 H25 M115 40 H140" />

                <rect
                        x="25"
                        y="15"
                        width="90"
                        height="50"
                />
            {/if}
        </g>

        <text
                x={width / 2}
                y="-18"
                text-anchor="middle"
                font-size="16"
                font-weight="600"
                fill={ink}
        >
            {symbol.reference}
        </text>

        <text
                x={width / 2}
                y={height + 12}
                text-anchor="middle"
                font-size="13"
                fill={ink}
        >
            {symbol.name}
        </text>

        <text
                x={width / 2}
                y={height + 29}
                text-anchor="middle"
                font-size="12"
                fill="#545d53"
        >
            {symbol.value}
        </text>

        {#if symbol.variable}
            <text
                    x={width / 2}
                    y={height + 45}
                    text-anchor="middle"
                    font-size="11"
                    fill="#777f73"
            >
                {symbol.variable}
                {symbol.generated ? " · Generated" : ""}
            </text>
        {/if}

        {#each symbol.terminals as terminal (terminal.endpoint.terminalId)}
            {@const localX = terminal.position.x - bounds.x}
            {@const localY = terminal.position.y - bounds.y}
            {@const left = localX < width / 2}

            <text
                    x={localX + (left ? 8 : -8)}
                    y={localY + 19}
                    text-anchor={left ? "start" : "end"}
                    font-size="11"
                    fill="#626b60"
            >
                {symbol.kind === "led"
                    ? terminal.endpoint.terminalId === "anode"
                        ? "A"
                        : "K"
                    : terminal.label}
            </text>
        {/each}
    {/if}
</g>


<script lang="ts">
    import type {
        PositionedComponent
    } from "../services/circuit";

    interface Props {
        component: PositionedComponent;
        selected?: boolean;
    }

    let {
        component,
        selected = false
    }: Props = $props();

    let type = $derived(
        component.instance.definitionId
    );

    let width = $derived(
        component.bounds.width
    );

    let height = $derived(
        component.bounds.height
    );

    let parameters = $derived(
        component.instance.parameters ?? {}
    );

    function formatResistance(
        resistance: number
    ): string {
        if (resistance >= 1000000) {
            return `${resistance / 1000000} MΩ`;
        }

        if (resistance >= 1000) {
            return `${resistance / 1000} kΩ`;
        }

        return `${resistance} Ω`;
    }

    let label = $derived(
        type === "resistor"
            ? formatResistance(
                parameters["resistance_ohm"] ?? 0
            )
            : component.variable
    );
</script>

<g transform={`translate(${component.bounds.x} ${component.bounds.y})`}>
    {#if selected}
        <rect
                x="-10"
                y="-10"
                width={width + 20}
                height={height + 20}
                rx="5"
                fill="#e8bc55"
                fill-opacity="0.08"
                stroke="#e8bc55"
                stroke-width="2"
                stroke-dasharray="6 4"
        />
    {/if}

    {#if type === "led"}
        <!-- Illustrative LED body and leads. -->

        <path
                d="M18 80 V40 M42 80 V40"
                stroke="#b8bec6"
                stroke-width="3"
                fill="none"
        />

        <path
                d="M8 48 V24 A22 22 0 0 1 52 24 V48 Z"
                fill="#c94848"
                stroke="#e58181"
                stroke-width="1.5"
        />

        <rect
                x="4"
                y="45"
                width="52"
                height="8"
                rx="2"
                fill="#df6464"
        />

        <ellipse
                cx="22"
                cy="18"
                rx="6"
                ry="11"
                fill="#ffffff"
                opacity="0.18"
        />

    {:else if type === "resistor"}
        <!-- Generic axial resistor representation. -->

        <path
                d="M0 15 H24 M96 15 H120"
                stroke="#b8bec6"
                stroke-width="3"
        />

        <rect
                x="24"
                y="3"
                width="72"
                height="24"
                rx="8"
                fill="#c4ae86"
                stroke="#958261"
                stroke-width="1.5"
        />

        <!--
            Neutral body details, not resistance
            color bands. The numeric value below
            is the authoritative resistance.
        -->

        <path
                d="M32 6 V24 M88 6 V24"
                stroke="#988563"
                stroke-width="2"
        />

    {:else if type === "push-button"}
        <!-- Illustrative two-contact push button. -->

        <path
                d="M0 35 H10 M70 35 H80"
                stroke="#b8bec6"
                stroke-width="3"
        />

        <rect
                x="10"
                y="5"
                width="60"
                height="60"
                rx="5"
                fill="#9da5ad"
                stroke="#c4c9ce"
        />

        <circle
                cx="40"
                cy="35"
                r="22"
                fill="#292e35"
                stroke="#666f79"
                stroke-width="2"
        />

        <circle
                cx="40"
                cy="35"
                r="16"
                fill="#353b43"
        />

    {:else if type === "spst-switch"}
        <!-- Generic maintained-contact switch. -->

        <path
                d="M20 45 V70 M70 45 V70"
                stroke="#b8bec6"
                stroke-width="4"
        />

        <rect
                x="5"
                y="34"
                width="80"
                height="20"
                rx="4"
                fill="#363c44"
                stroke="#7b858f"
        />

        <ellipse
                cx="45"
                cy="31"
                rx="19"
                ry="7"
                fill="#a9afb7"
        />

        <path
                d="M39 32 L55 4 Q60 0 65 6 L49 36 Z"
                fill="#b5bdc4"
                stroke="#828b94"
        />

    {:else}
        <!-- Fallback for future component types. -->

        <rect
                x="0"
                y="0"
                {width}
                {height}
                rx="4"
                fill="#454c55"
                stroke="#8a949f"
        />

        <text
                x={width / 2}
                y={height / 2}
                text-anchor="middle"
                fill="#e3e6e9"
                font-size="11"
        >
            {type}
        </text>
    {/if}

    <!--
        Every terminal position comes directly
        from the backend geometry catalog.
    -->

    {#each component.geometry.terminals as terminal (terminal.id)}
        <circle
                cx={terminal.position.x}
                cy={terminal.position.y}
                r="4"
                fill="#d6dbe0"
                stroke="#20252b"
                stroke-width="1.5"
        />

        <text
                x={terminal.position.x}
                y={terminal.position.y - 8}
                text-anchor="middle"
                fill="#c5ccd3"
                font-size="10"
        >
            {terminal.label}
        </text>
    {/each}

    <text
            x={width / 2}
            y={height + 20}
            text-anchor="middle"
            fill={selected ? "#e8bc55" : "#d1d7dd"}
            font-size="13"
            font-weight="500"
    >
        {label}
    </text>

    {#if component.generated}
        <text
                x={width / 2}
                y={height + 34}
                text-anchor="middle"
                fill="#929ca7"
                font-size="10"
        >
            Generated
        </text>
    {/if}
</g>

<script lang="ts">
    interface Props {
        orientation: "vertical" | "horizontal";
        value: number;
        min: number;
        max: number;
        onResize: (delta: number) => void;
        label: string;
    }

    let {
        orientation,
        value,
        min,
        max,
        onResize,
        label,
    }: Props = $props();

    let dragging = $state(false);
    let previousPosition = 0;

    function getPosition(event: PointerEvent): number {
        return orientation === "vertical"
            ? event.clientX
            : event.clientY;
    }

    function startDrag(event: PointerEvent) {
        if (event.button !== 0 || dragging) return;

        const target = event.currentTarget;

        if (!(target instanceof HTMLElement)) return;

        event.preventDefault();

        target.focus({ preventScroll: true });

        dragging = true;
        previousPosition = getPosition(event);

        target.setPointerCapture(event.pointerId);
    }

    function moveDrag(event: PointerEvent) {
        if (!dragging) return;

        const position = getPosition(event);
        const delta = position - previousPosition;

        previousPosition = position;

        onResize(delta);
    }

    function stopDrag() {
        dragging = false;
    }

    function handleKey(event: KeyboardEvent) {
        const step = event.shiftKey ? 50 : 10;

        if (orientation === "vertical") {
            if (event.key === "ArrowLeft") {
                event.preventDefault();
                onResize(-step);
            } else if (event.key === "ArrowRight") {
                event.preventDefault();
                onResize(step);
            }
        } else {
            if (event.key === "ArrowUp") {
                event.preventDefault();
                onResize(-step);
            } else if (event.key === "ArrowDown") {
                event.preventDefault();
                onResize(step);
            }
        }
    }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex (Intentionally focusable and keyboard-accessible window splitter) -->
<div
        class="splitter"
        class:vertical={orientation === "vertical"}
        class:horizontal={orientation === "horizontal"}
        class:dragging
        role="separator"
        tabindex={0}
        aria-label={label}
        aria-orientation={orientation}
        aria-valuenow={value}
        aria-valuemin={min}
        aria-valuemax={max}
        onpointerdown={startDrag}
        onpointermove={moveDrag}
        onpointerup={stopDrag}
        onpointercancel={stopDrag}
        onlostpointercapture={stopDrag}
        onkeydown={handleKey}
></div>

<style>
    .splitter {
        flex-shrink: 0;
        background: var(--border-color);
        transition: background 100ms;
        touch-action: none;
        user-select: none;
    }

    .vertical {
        width: 4px;
        cursor: col-resize;
    }

    .horizontal {
        height: 4px;
        cursor: row-resize;
    }

    .splitter:hover,
    .splitter:focus-visible,
    .dragging {
        background: var(--accent);
    }

    .splitter:focus {
        background: var(--accent);
        outline: 2px solid var(--accent);
        outline-offset: 1px;
    }
</style>

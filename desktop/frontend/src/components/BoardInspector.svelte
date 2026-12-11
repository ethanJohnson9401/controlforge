
<script lang="ts">
    import BoardView from "./BoardView.svelte";

    import {
        getBoardDetails
    } from "../services/board";

    import type {
        BoardDetails,
        PhysicalTerminal
    } from "../services/board";

    interface Props {
        boardId: string;
        highlightedPins?: string[];
    }

    let {
        boardId,
        highlightedPins = []
    }: Props = $props();

    let board =
        $state.raw<BoardDetails | null>(null);

    let selectedTerminal = $state("");

    let loading = $state(false);
    let error = $state("");

    let terminals = $derived(
        board?.geometry.headers.flatMap(
            header => header.terminals
        ) ?? []
    );

    let terminal = $derived(
        terminals.find(
            item => item.id === selectedTerminal
        )
    );

    let pin = $derived(
        board?.pins.find(
            item => item.id === terminal?.electricalId
        )
    );

    let rail = $derived(
        board?.powerRails.find(
            item => item.id === terminal?.electricalId
        )
    );

    let aliases = $derived(
        terminals.filter(
            item =>
                terminal?.electricalId &&
                item.electricalId === terminal.electricalId &&
                item.id !== terminal.id
        )
    );

    function formatVoltage(
        millivolts: number
    ): string {
        return `${millivolts / 1000} V`;
    }

    function formatCapability(
        capability: string
    ): string {
        const labels: Record<string, string> = {
            digital_input: "Digital input",
            digital_output: "Digital output",
            analog_input: "Analog input",
            analog_output: "Analog output (DAC)",
            pwm: "PWM",
            uart_rx: "UART RX",
            uart_tx: "UART TX",
            spi_cs: "SPI CS",
            spi_mosi: "SPI MOSI",
            spi_miso: "SPI MISO",
            spi_sck: "SPI SCK",
            i2c_sda: "I²C SDA",
            i2c_scl: "I²C SCL",
            can_rx: "CAN RX",
            can_tx: "CAN TX"
        };

        return labels[capability] ?? capability;
    }

    function inspectTerminal(
        item: PhysicalTerminal
    ) {
        selectedTerminal = item.id;
    }

    // Reload whenever the selected board changes.
    //
    // Ignore outdated responses if the user
    // switches boards while a request is pending.

    $effect(() => {
        const id = boardId;

        let cancelled = false;

        board = null;
        selectedTerminal = "";
        error = "";

        if (!id) {
            loading = false;
            return;
        }

        loading = true;

        void getBoardDetails(id)
            .then(result => {
                if (cancelled) return;

                board = result;

                selectedTerminal =
                    result.geometry.headers
                        .flatMap(header => header.terminals)
                        .find(
                            item => item.connectable
                        )?.id ?? "";
            })
            .catch(cause => {
                if (cancelled) return;

                error = cause instanceof Error
                    ? cause.message
                    : String(cause);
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
</script>

<section class="inspector">
    {#if loading}
        <p class="muted">
            Loading board profile...
        </p>
    {:else if error}
        <div class="error" role="alert">
            {error}
        </div>
    {:else if board}
        <header>
            <div>
                <h3>{board.name}</h3>

                <p class="muted">
                    {board.microcontroller}
                </p>
            </div>

            <span class="connector">
                {board.usbConnector}
            </span>
        </header>

        <div class="specifications">
            <div class="specification">
                <span>GPIO voltage</span>

                <strong>
                    {formatVoltage(
                        board.electrical.logicVoltageMv
                    )}
                </strong>
            </div>

            <div class="specification">
                <span>GPIO current rating</span>

                <strong>
                    {board.electrical.gpioCurrentMa} mA
                </strong>
            </div>

            <div class="specification">
                <span>Recommended VIN</span>

                <strong>
                    {board.electrical.recommendedVin.minMv / 1000}
                    –
                    {board.electrical.recommendedVin.maxMv / 1000}
                    V
                </strong>
            </div>

            <div class="specification">
                <span>Signal pins</span>

                <strong>
                    {board.pins.length}
                </strong>
            </div>
        </div>

        <BoardView
                {board}
                {selectedTerminal}
                {highlightedPins}
                onSelect={inspectTerminal}
        />

        <div class="terminal-selection">
            <label for="inspect-terminal">
                Inspect terminal
            </label>

            <select
                    id="inspect-terminal"
                    bind:value={selectedTerminal}
            >
                {#each board.geometry.headers as header}
                    <optgroup label={header.name}>
                        {#each header.terminals as item}
                            <option value={item.id}>
                                {item.label} — {item.id}
                            </option>
                        {/each}
                    </optgroup>
                {/each}
            </select>
        </div>

        {#if terminal}
            <div class="terminal-details">
                <div class="terminal-heading">
                    <strong>
                        {terminal.label}
                    </strong>

                    <span class="muted">
                        {terminal.id}
                    </span>
                </div>

                <dl>
                    <dt>Terminal type</dt>
                    <dd>{terminal.kind}</dd>

                    <dt>Electrical identifier</dt>
                    <dd>
                        {terminal.electricalId || "None"}
                    </dd>

                    <dt>Drawing position</dt>
                    <dd>
                        {terminal.position.x},
                        {terminal.position.y}
                    </dd>

                    <dt>Automatic connection</dt>
                    <dd>
                        {terminal.connectable
                            ? "Available for further validation"
                            : "Restricted"}
                    </dd>
                </dl>

                {#if pin}
                    <div class="capabilities">
                        {#each pin.capabilities as capability}
                            <span class="capability">
                                {formatCapability(capability)}
                            </span>
                        {/each}
                    </div>

                    <dl>
                        <dt>Logic voltage</dt>
                        <dd>
                            {formatVoltage(
                                pin.logicVoltageMv
                            )}
                        </dd>

                        <dt>GPIO current rating</dt>
                        <dd>
                            {pin.currentLimitMa} mA
                        </dd>
                    </dl>

                    {#if pin.reserved}
                        <p class="warning">
                            Reserved: {pin.reservedReason}
                        </p>
                    {/if}
                {/if}

                {#if rail}
                    <dl>
                        <dt>Power connection</dt>
                        <dd>{rail.kind}</dd>

                        <dt>Nominal voltage</dt>
                        <dd>
                            {rail.kind === "input"
                                ? "Supply-dependent"
                                : formatVoltage(rail.voltageMv)}
                        </dd>

                        <dt>Current budget</dt>
                        <dd>
                            {rail.currentLimitMa != null
                                ? `${rail.currentLimitMa} mA`
                                : "Not established"}
                        </dd>
                    </dl>
                {/if}

                {#if aliases.length > 0}
                    <div class="aliases">
                        <p class="muted">
                            Shared electrical connections
                        </p>

                        {#each aliases as alias}
                            <button
                                    onclick={() =>
                                    inspectTerminal(alias)
                                }
                            >
                                {alias.id}
                            </button>
                        {/each}
                    </div>
                {/if}
            </div>
        {/if}

        <div class="peripherals">
            <h4>Onboard peripherals</h4>

            {#each board.peripherals as peripheral}
                <div class="peripheral">
                    <span>
                        {peripheral.name}
                    </span>

                    {#if peripheral.pinId}
                        <span class="muted">
                            {peripheral.pinId}
                        </span>
                    {/if}
                </div>
            {/each}
        </div>

        <p class="notice">
            Illustrative board geometry.
            Not intended for mechanical manufacturing.
            Electrical compatibility requires separate validation.
        </p>
    {/if}
</section>

<style>
    .inspector {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);

        min-width: 0;
        padding: var(--space-md);

        background: var(--bg-toolbar);

        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-md);
    }

    h3, h4, p {
        margin: 0;
    }

    h3 {
        font-size: 16px;
        font-weight: 600;
    }

    h4 {
        font-size: 13px;
    }

    .muted {
        color: var(--text-secondary);
        font-size: 12px;
    }

    .connector,
    .capability {
        padding: 4px 7px;

        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);

        font-size: 11px;
    }

    .specifications {
        display: grid;
        grid-template-columns: repeat(
            2,
            minmax(0, 1fr)
        );

        gap: var(--space-sm);
    }

    .specification {
        display: flex;
        flex-direction: column;

        gap: 5px;
        padding: var(--space-md);

        background: var(--bg-workspace);
        border-radius: var(--radius-sm);
    }

    .specification span {
        color: var(--text-secondary);
        font-size: 11px;
    }

    .specification strong {
        font-size: 17px;
        font-weight: 600;
    }

    .terminal-selection {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
    }

    label {
        font-size: 12px;
        color: var(--text-secondary);
    }

    select {
        width: 100%;
        padding: var(--space-sm);

        color: inherit;
        background: var(--bg-workspace);

        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .terminal-details {
        display: flex;
        flex-direction: column;

        gap: var(--space-md);
        padding: var(--space-md);

        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .terminal-heading {
        display: flex;
        align-items: center;
        justify-content: space-between;
    }

    dl {
        display: grid;
        grid-template-columns: 1fr 1fr;

        gap: var(--space-sm);
        margin: 0;

        font-size: 12px;
    }

    dt {
        color: var(--text-secondary);
    }

    dd {
        margin: 0;
        overflow-wrap: anywhere;
    }

    .capabilities,
    .aliases {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-xs);
    }

    .aliases p {
        flex-basis: 100%;
    }

    .aliases button {
        font-size: 11px;
    }

    .peripherals {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
    }

    .peripheral {
        display: flex;
        align-items: center;
        justify-content: space-between;

        padding: var(--space-sm);

        background: var(--bg-workspace);

        font-size: 12px;
        border-radius: var(--radius-sm);
    }

    .notice {
        color: var(--text-muted);
        font-size: 11px;
        line-height: 1.5;
    }

    .warning {
        color: #e5bd76;
        font-size: 12px;
    }

    .error {
        color: #e57373;
        font-size: 13px;
        overflow-wrap: anywhere;
    }
</style>

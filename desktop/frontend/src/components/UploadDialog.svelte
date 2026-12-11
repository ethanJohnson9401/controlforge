
<script lang="ts">
    import { onMount } from "svelte";

    import {
        discoverDevices
    } from "../services/firmware";

    import type {
        DeviceDiscoveryResult,
        FirmwareDevice
    } from "../services/firmware";

    interface Props {
        source: string;
        hardware: string;

        onUpload: (
            device: FirmwareDevice,
            expectedFQBN: string
        ) => void;

        onClose: () => void;
    }

    let {
        source,
        hardware,
        onUpload,
        onClose
    }: Props = $props();

    let dialog: HTMLDialogElement;

    let discovering = $state(false);
    let discoveryError = $state("");

    let discovery =
        $state<DeviceDiscoveryResult | null>(null);

    let selectedAddress = $state("");

    let devices = $derived(
        discovery?.devices ?? []
    );

    let selectedDevice = $derived(
        devices.find(
            device =>
                device.address === selectedAddress &&
                device.compatible
        )
    );

    let canUpload = $derived(
        !discovering &&
        discovery?.success === true &&
        selectedDevice !== undefined
    );

    let disposed = false;

    onMount(() => {
        dialog.showModal();

        void refreshDevices();

        return () => {
            disposed = true;
            dialog.close();
        };
    });

    async function refreshDevices() {
        if (discovering) return;

        discovering = true;
        discoveryError = "";
        discovery = null;
        selectedAddress = "";

        try {
            const result = await discoverDevices(
                source,
                hardware
            );

            if (disposed) return;

            discovery = result;
        } catch (error) {
            if (disposed) return;

            discoveryError = error instanceof Error
                ? error.message
                : String(error);
        } finally {
            if (!disposed) {
                discovering = false;
            }
        }
    }

    function selectDevice(device: FirmwareDevice) {
        if (discovering || !device.compatible) {
            return;
        }

        selectedAddress = device.address;
    }

    function confirmUpload() {
        if (
            !canUpload ||
            !selectedDevice ||
            !discovery
        ) {
            return;
        }

        onUpload(
            selectedDevice,
            discovery.fqbn
        );
    }

    function cancel() {
        onClose();
    }
</script>

<dialog
        bind:this={dialog}
        aria-labelledby="upload-title"
        oncancel={(event) => {
    event.preventDefault();
    cancel();
  }}
>
    <div class="container">
        <header>
            <h2 id="upload-title">
                Upload Firmware
            </h2>

            <p>
                Select the Arduino that will receive the
                compiled project.
            </p>
        </header>

        {#if discovery?.boardName}
            <section class="target">
                <span>Project target</span>

                <strong>{discovery.boardName}</strong>

                <code>{discovery.fqbn}</code>
            </section>
        {/if}

        <section class="device-section">
            <div class="section-header">
                <h3>Connected devices</h3>

                <button
                        onclick={refreshDevices}
                        disabled={discovering}
                >
                    {discovering
                        ? "Discovering..."
                        : "Refresh"}
                </button>
            </div>

            {#if discovering}
                <p class="empty" role="status">
                    Searching for connected Arduino devices...
                </p>

            {:else if discoveryError}
                <div class="error" role="alert">
                    {discoveryError}
                </div>

            {:else if discovery && !discovery.success}
                <div class="error" role="alert">
                    <strong>Device discovery failed</strong>

                    <ul>
                        {#each discovery.errors ?? [] as error}
                            <li>{error}</li>
                        {/each}
                    </ul>
                </div>

            {:else if devices.length === 0}
                <p class="empty">
                    No connected communication ports were found.
                    Connect your Arduino and select Refresh.
                </p>

            {:else}
                <div class="device-list">
                    {#each devices as device (device.address)}
                        <label
                                class="device"
                                class:selected={
                selectedAddress === device.address
              }
                                class:unavailable={!device.compatible}
                        >
                            <input
                                    type="radio"
                                    name="firmware-device"
                                    value={device.address}
                                    checked={
                  selectedAddress === device.address
                }
                                    disabled={!device.compatible}
                                    onchange={() => selectDevice(device)}
                            />

                            <div class="device-details">
                                <strong>{device.boardName}</strong>

                                <code>{device.address}</code>

                                <span>
                  {device.protocolLabel
                  || device.protocol}
                </span>

                                {#if device.compatible}
                  <span class="compatible">
                    Compatible board
                  </span>
                                {:else if !device.identified}
                  <span class="warning">
                    Unidentified device
                  </span>
                                {:else}
                  <span class="warning">
                    Incompatible board
                  </span>
                                {/if}
                            </div>
                        </label>
                    {/each}
                </div>

                {#if !devices.some(device => device.compatible)}
                    <p class="warning notice">
                        No connected device matches the
                        project's configured board.
                    </p>
                {/if}
            {/if}
        </section>

        {#if selectedDevice}
            <section class="selection">
                <strong>Selected target</strong>

                <span>
          {selectedDevice.boardName}
                    — {selectedDevice.address}
        </span>
            </section>
        {/if}

        <section class="notice">
            ControlForge will compile the current editor
            contents before uploading. This operation replaces
            the selected Arduino's existing firmware.

            Source and hardware documents will not be
            automatically saved.
        </section>

        <footer>
            <button onclick={cancel}>
                Cancel
            </button>

            <button
                    class="primary"
                    onclick={confirmUpload}
                    disabled={!canUpload}
            >
                Build &amp; Upload
            </button>
        </footer>
    </div>
</dialog>

<style>
    dialog {
        width: min(720px, 92vw);
        max-height: 90vh;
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

    header p {
        margin-top: var(--space-sm);
        font-size: 13px;
        color: var(--text-secondary);
    }

    .target,
    .selection {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .target span,
    .target code,
    .selection span {
        font-size: 12px;
        color: var(--text-secondary);
    }

    .device-section {
        display: flex;
        flex-direction: column;
        gap: var(--space-md);
    }

    .section-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-md);
    }

    .device-list {
        display: flex;
        flex-direction: column;
        gap: var(--space-sm);
        max-height: 300px;
        overflow: auto;
    }

    .device {
        display: flex;
        align-items: flex-start;
        gap: var(--space-md);
        padding: var(--space-md);
        background: var(--bg-workspace);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        cursor: pointer;
    }

    .device:hover:not(.unavailable) {
        background: var(--bg-hover);
    }

    .device.selected {
        background: var(--bg-selection);
        border-color: var(--accent);
    }

    .device.unavailable {
        opacity: 0.65;
        cursor: not-allowed;
    }

    .device input {
        margin-top: 3px;
        accent-color: var(--accent);
    }

    .device-details {
        display: flex;
        flex-direction: column;
        gap: var(--space-xs);
        min-width: 0;
    }

    .device-details strong {
        font-size: 14px;
    }

    .device-details code,
    .device-details span {
        font-size: 12px;
        color: var(--text-secondary);
        overflow-wrap: anywhere;
    }

    .device-details .compatible {
        color: #81c995;
    }

    .device-details .warning,
    .warning {
        color: #e5b85c;
    }

    .error {
        padding: var(--space-md);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        background: var(--bg-workspace);
        color: #e57373;
        font-size: 13px;
        overflow-wrap: anywhere;
    }

    .error ul {
        margin-bottom: 0;
        padding-left: 20px;
    }

    .empty,
    .notice {
        color: var(--text-secondary);
        font-size: 12px;
        line-height: 1.6;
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
        cursor: not-allowed;
    }
</style>

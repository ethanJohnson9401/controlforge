
import {
    FirmwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    ToolchainInfo,
    FirmwareBuildResult,
    FirmwareDevice,
    DeviceDiscoveryResult,
    FirmwareUploadResult
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

export type {
    ToolchainInfo,
    FirmwareBuildResult,
    FirmwareDevice,
    DeviceDiscoveryResult,
    FirmwareUploadResult
};

export class FirmwareServiceError extends Error {
    constructor(message: string, cause?: unknown) {
        super(message, { cause });
        this.name = "FirmwareServiceError";
    }
}

async function execute<T>(
    operation: () => Promise<T>,
    message: string
): Promise<T> {
    try {
        return await operation();
    } catch (error) {
        const detail = error instanceof Error
            ? error.message
            : String(error);

        throw new FirmwareServiceError(
            `${message}: ${detail}`,
            error
        );
    }
}

export function detectToolchain(): Promise<ToolchainInfo> {
    return execute(
        () => FirmwareService.DetectToolchain(),
        "Unable to detect Arduino CLI"
    );
}

export function buildProject(
    source: string,
    hardware: string
): Promise<FirmwareBuildResult> {
    return execute(
        () => FirmwareService.BuildProject(
            source,
            hardware
        ),
        "Unable to build firmware"
    );
}

export function discoverDevices(
    source: string,
    hardware: string
): Promise<DeviceDiscoveryResult> {
    return execute(
        () => FirmwareService.DiscoverDevices(
            source,
            hardware
        ),
        "Unable to discover connected devices"
    );
}

export function uploadProject(
    source: string,
    hardware: string,
    address: string,
    hardwareId: string,
    expectedFQBN: string
): Promise<FirmwareUploadResult> {
    return execute(
        () => FirmwareService.UploadProject(
            source,
            hardware,
            address,
            hardwareId,
            expectedFQBN
        ),
        "Unable to upload firmware"
    );
}

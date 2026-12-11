
import {
    FirmwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    ToolchainInfo,
    FirmwareBuildResult
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

export type {
    ToolchainInfo,
    FirmwareBuildResult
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
        () => FirmwareService.BuildProject(source, hardware),
        "Unable to build firmware"
    );
}

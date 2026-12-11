import {
    HardwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    BoardInfo,
    HardwareVariable,
    HardwareMapping,
    HardwareConfiguration,
    HardwareVariablesResult
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

export type {
    BoardInfo,
    HardwareVariable,
    HardwareMapping,
    HardwareConfiguration,
    HardwareVariablesResult
};

export class HardwareServiceError extends Error {
    constructor(message: string, cause?: unknown) {
        super(message, { cause });
        this.name = "HardwareServiceError";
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

        throw new HardwareServiceError(
            `${message}: ${detail}`,
            error
        );
    }
}

export function listBoards(): Promise<BoardInfo[]> {
    return execute(
        () => HardwareService.ListBoards(),
        "Unable to retrieve supported boards"
    );
}

export function getBoard(id: string): Promise<BoardInfo> {
    return execute(
        () => HardwareService.GetBoard(id),
        "Unable to retrieve board capabilities"
    );
}

export function discoverVariables(
    source: string
): Promise<HardwareVariablesResult> {
    return execute(
        () => HardwareService.DiscoverVariables(source),
        "Unable to discover hardware variables"
    );
}

export function parseConfiguration(
    source: string
): Promise<HardwareConfiguration> {
    return execute(
        () => HardwareService.ParseConfiguration(source),
        "Unable to parse hardware configuration"
    );
}

export function serializeConfiguration(
    configuration: HardwareConfiguration
): Promise<string> {
    return execute(
        () => HardwareService.SerializeConfiguration(configuration),
        "Unable to serialize hardware configuration"
    );
}
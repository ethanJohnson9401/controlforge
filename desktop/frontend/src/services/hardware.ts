
import {
    HardwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    BoardInfo as RawBoardInfo,
    HardwareVariable,
    HardwareMapping,
    HardwareConfiguration as RawHardwareConfiguration,
    HardwareVariablesResult as RawHardwareVariablesResult
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import {
    normalizeArray
} from "./normalize";

export type {
    HardwareVariable,
    HardwareMapping
};

// Normalized board information.

export type BoardInfo = Omit<
    RawBoardInfo,
    "digitalPins" |
    "reservedPins" |
    "inputModes"
> & {
    digitalPins: NonNullable<
        RawBoardInfo["digitalPins"]
    >;

    reservedPins: NonNullable<
        RawBoardInfo["reservedPins"]
    >;

    inputModes: NonNullable<
        RawBoardInfo["inputModes"]
    >;
};

// Normalized hardware configuration.

export type HardwareConfiguration = Omit<
    RawHardwareConfiguration,
    "mappings"
> & {
    mappings: HardwareMapping[];
};

// Normalized variable discovery results.

export type HardwareVariablesResult = Omit<
    RawHardwareVariablesResult,
    "variables" | "errors"
> & {
    variables: HardwareVariable[];
    errors: string[];
};

export class HardwareServiceError extends Error {
    constructor(
        message: string,
        cause?: unknown
    ) {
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

// Model normalization.

export function normalizeBoardInfo(
    board: RawBoardInfo
): BoardInfo {
    return {
        ...board,

        digitalPins:
            normalizeArray(board.digitalPins),

        reservedPins:
            normalizeArray(board.reservedPins),

        inputModes:
            normalizeArray(board.inputModes)
    };
}

export function normalizeConfiguration(
    configuration: RawHardwareConfiguration
): HardwareConfiguration {
    return {
        ...configuration,

        mappings: normalizeArray(
            configuration.mappings
        )
    };
}

export function normalizeVariablesResult(
    result: RawHardwareVariablesResult
): HardwareVariablesResult {
    return {
        ...result,

        variables:
            normalizeArray(result.variables),

        errors:
            normalizeArray(result.errors)
    };
}

// Hardware service API.

export function listBoards():
    Promise<BoardInfo[]> {
    return execute(
        async () => {
            const result =
                await HardwareService.ListBoards();

            return normalizeArray(result).map(
                normalizeBoardInfo
            );
        },

        "Unable to retrieve supported boards"
    );
}

export function getBoard(
    id: string
): Promise<BoardInfo> {
    return execute(
        async () => {
            const result =
                await HardwareService.GetBoard(id);

            return normalizeBoardInfo(result);
        },

        "Unable to retrieve board capabilities"
    );
}

export function discoverVariables(
    source: string
): Promise<HardwareVariablesResult> {
    return execute(
        async () => {
            const result =
                await HardwareService.DiscoverVariables(
                    source
                );

            return normalizeVariablesResult(result);
        },

        "Unable to discover hardware variables"
    );
}

export function parseConfiguration(
    source: string
): Promise<HardwareConfiguration> {
    return execute(
        async () => {
            const result =
                await HardwareService.ParseConfiguration(
                    source
                );

            return normalizeConfiguration(result);
        },

        "Unable to parse hardware configuration"
    );
}

export function serializeConfiguration(
    configuration: HardwareConfiguration
): Promise<string> {
    return execute(
        () => HardwareService.SerializeConfiguration(
            configuration
        ),

        "Unable to serialize hardware configuration"
    );
}

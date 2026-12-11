
import {
    HardwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    HardwareMapping,
    HardwareConfiguration
} from "./hardware";

import { normalizeArray } from "./normalize";

// Infer raw models from the generated service API.

type RawDefinition = Awaited<
    ReturnType<typeof HardwareService.GetComponent>
>;

type RawAssignmentResult = Awaited<
    ReturnType<typeof HardwareService.CheckComponentAssignment>
>;

type RawConfigurationResult = Awaited<
    ReturnType<typeof HardwareService.CheckComponentConfiguration>
>;

type RawParameter = NonNullable<
    NonNullable<RawDefinition["parameters"]>[number]
>;

type RawTerminal = NonNullable<
    NonNullable<RawDefinition["terminals"]>[number]
>;

type RawDiagnostic = NonNullable<
    NonNullable<RawAssignmentResult["diagnostics"]>[number]
>;

// Normalized application models.

export type ComponentParameter = RawParameter;

export type ComponentTerminal = RawTerminal;

export type ComponentDiagnostic = RawDiagnostic;

export type ComponentDefinition = Omit<
    RawDefinition,
    "parameters" | "terminals"
> & {
    parameters: ComponentParameter[];
    terminals: ComponentTerminal[];
};

export type ComponentAssignmentResult = Omit<
    RawAssignmentResult,
    "diagnostics"
> & {
    diagnostics: ComponentDiagnostic[];
};

export type ComponentConfigurationResult = Omit<
    RawConfigurationResult,
    "assignments" | "errors"
> & {
    assignments: ComponentAssignmentResult[];
    errors: string[];
};

export type ComponentDirection =
    "" | "input" | "output" | "none";

export type ComponentConfiguration = NonNullable<
    HardwareMapping["component"]
>;

// Transport error handling.

export class ComponentServiceError extends Error {
    constructor(
        message: string,
        cause?: unknown
    ) {
        super(message, { cause });

        this.name = "ComponentServiceError";
    }
}

async function execute<T>(
    operation: () => Promise<T>,
    message: string
): Promise<T> {
    try {
        return await operation();
    } catch (cause) {
        const detail = cause instanceof Error
            ? cause.message
            : String(cause);

        throw new ComponentServiceError(
            `${message}: ${detail}`,
            cause
        );
    }
}

// Model normalization.

export function normalizeComponentDefinition(
    definition: RawDefinition
): ComponentDefinition {
    return {
        ...definition,

        parameters:
            normalizeArray(definition.parameters),

        terminals:
            normalizeArray(definition.terminals)
    };
}

export function normalizeAssignmentResult(
    result: RawAssignmentResult
): ComponentAssignmentResult {
    return {
        ...result,

        diagnostics:
            normalizeArray(result.diagnostics)
    };
}

export function normalizeConfigurationResult(
    result: RawConfigurationResult
): ComponentConfigurationResult {
    return {
        ...result,

        assignments:
            normalizeArray(result.assignments).map(
                normalizeAssignmentResult
            ),

        errors:
            normalizeArray(result.errors)
    };
}

// Service API.

export function listComponents(
    direction: ComponentDirection = ""
): Promise<ComponentDefinition[]> {
    return execute(
        async () => {
            const result =
                await HardwareService.ListComponents(
                    direction
                );

            return normalizeArray(result).map(
                normalizeComponentDefinition
            );
        },

        "Unable to retrieve component catalog"
    );
}

export function getComponent(
    id: string
): Promise<ComponentDefinition> {
    return execute(
        async () => {
            const result =
                await HardwareService.GetComponent(id);

            return normalizeComponentDefinition(
                result
            );
        },

        "Unable to retrieve component definition"
    );
}

export function checkComponentAssignment(
    boardID: string,
    mapping: HardwareMapping
): Promise<ComponentAssignmentResult> {
    return execute(
        async () => {
            const result =
                await HardwareService.CheckComponentAssignment(
                    boardID,
                    mapping
                );

            return normalizeAssignmentResult(
                result
            );
        },

        "Unable to check component compatibility"
    );
}

export function checkComponentConfiguration(
    configuration: HardwareConfiguration
): Promise<ComponentConfigurationResult> {
    return execute(
        async () => {
            const result =
                await HardwareService.CheckComponentConfiguration(
                    configuration
                );

            return normalizeConfigurationResult(
                result
            );
        },

        "Unable to validate component configuration"
    );
}

// Application-level helpers.

export function isAssignmentCompatible(
    result: ComponentAssignmentResult
): boolean {
    return result.status === "compatible" ||
        result.status === "conditional";
}

export function isConfigurationReady(
    result: ComponentConfigurationResult
): boolean {
    return result.compatible && result.complete;
}

import {
    Validate,
    ValidateProject,
    GenerateProject
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop/compilerservice";

import type {
    CompilationResult
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

export type { CompilationResult };

export interface ValidationResult {
    success: boolean;
    errors: string[];
}

export class CompilerServiceError extends Error {
    constructor(message: string, cause?: unknown) {
        super(message, { cause });
        this.name = "CompilerServiceError";
    }
}

async function execute<T>(
    operation: () => Promise<T>
): Promise<T> {
    try {
        return await operation();
    } catch (error) {
        throw new CompilerServiceError(
            "Unable to communicate with the compiler.",
            error
        );
    }
}

export function validate(
    source: string
): Promise<ValidationResult> {
    return execute(async () => {
            const result = await Validate(source);

            return {
                ...result,
                errors: result.errors ?? []
            };
        });
}

export function validateProject(
    source: string,
    hardware: string
): Promise<ValidationResult> {
    return execute(
        async () => {
            const result = await ValidateProject(
                source,
                hardware
            );

            return {
                ...result,
                errors: result.errors ?? []
            };
        }
    );
}

export function generateProject(
    source: string,
    hardware: string
): Promise<CompilationResult> {
    return execute(
        () => GenerateProject(source, hardware)
    );
}
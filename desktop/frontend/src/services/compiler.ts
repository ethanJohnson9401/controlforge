import {
    Validate,
    ValidateProject
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop/compilerservice";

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

async function execute(
    operation: () => Promise<ValidationResult>
): Promise<ValidationResult> {
    try {
        const result = await operation();

        return {
            success: result.success,
            errors: result.errors ?? []
        };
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
    return execute(() => Validate(source));
}

export function validateProject(
    source: string,
    hardware: string
): Promise<ValidationResult> {
    return execute(
        () => ValidateProject(source, hardware)
    );
}
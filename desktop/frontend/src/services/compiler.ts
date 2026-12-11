import { Validate } from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop/compilerservice";

// Frontend representation of a compiler validation result.
export interface ValidationResult {
    success: boolean;
    errors: string[];
}

// Represents an unexpected compiler service failure.
export class CompilerServiceError extends Error {
    constructor(message: string, cause?: unknown) {
        super(message, { cause });
        this.name = "CompilerServiceError";
    }
}

// Communicate with the Go compiler through Wails.
export async function validate(
    source: string
): Promise<ValidationResult> {
    try {
        const result = await Validate(source);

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

import {
    ProjectService,
    DialogService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    ProjectInfo
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

export type { ProjectInfo };

// Represents an unexpected project service failure.
export class ProjectServiceError extends Error {
    constructor(message: string, cause?: unknown) {
        super(message, { cause });
        this.name = "ProjectServiceError";
    }
}

// Execute a backend operation with consistent error handling.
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

        throw new ProjectServiceError(
            `${message}: ${detail}`,
            error
        );
    }
}

// Project lifecycle operations.

export function createProject(
    root: string,
    name: string
): Promise<ProjectInfo> {
    return execute(
        () => ProjectService.CreateProject(root, name),
        "Unable to create project"
    );
}

export function openProject(
    root: string
): Promise<ProjectInfo> {
    return execute(
        () => ProjectService.OpenProject(root),
        "Unable to open project"
    );
}

export function closeProject(): Promise<void> {
    return execute(
        () => ProjectService.CloseProject(),
        "Unable to close project"
    );
}

export function getProject(): Promise<ProjectInfo> {
    return execute(
        () => ProjectService.GetProject(),
        "Unable to retrieve project"
    );
}

export function hasProject(): Promise<boolean> {
    return execute(
        () => ProjectService.HasProject(),
        "Unable to determine project state"
    );
}

export function saveProject(): Promise<void> {
    return execute(
        () => ProjectService.SaveProject(),
        "Unable to save project configuration"
    );
}

// Structured Text document operations.

export function readSource(): Promise<string> {
    return execute(
        () => ProjectService.ReadSource(),
        "Unable to read source"
    );
}

export function saveSource(source: string): Promise<void> {
    return execute(
        () => ProjectService.SaveSource(source),
        "Unable to save source"
    );
}

// Hardware configuration operations.

export function readHardware(): Promise<string> {
    return execute(
        () => ProjectService.ReadHardware(),
        "Unable to read hardware configuration"
    );
}

export function saveHardware(source: string): Promise<void> {
    return execute(
        () => ProjectService.SaveHardware(source),
        "Unable to save hardware configuration"
    );
}

// Native directory selection.

export function selectProjectParent(): Promise<string> {
    return execute(
        () => DialogService.SelectProjectParent(),
        "Unable to select project location"
    );
}

export function selectProjectDirectory(): Promise<string> {
    return execute(
        () => DialogService.SelectProjectDirectory(),
        "Unable to select project directory"
    );
}

export function createProjectDocument(
    parent: string,
    name: string
) {
    return execute(
        () => ProjectService.CreateProjectDocument(parent, name),
        "Unable to create project"
    );
}

export function openProjectDocument(root: string) {
    return execute(
        () => ProjectService.OpenProjectDocument(root),
        "Unable to open project"
    );
}
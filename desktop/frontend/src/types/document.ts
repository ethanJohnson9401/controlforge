export type DocumentKind = "source" | "hardware";

export interface EditorDocument {
    kind: DocumentKind;
    filename: string;
    path: string;
    content: string;
    baseline: string;
}

export function createDocument(
    kind: DocumentKind,
    path: string,
    content: string
): EditorDocument {
    return {
        kind,
        filename: path.split(/[\\/]/).pop() || path,
        path,
        content,
        baseline: content
    };
}

export function isDocumentModified(
    document: EditorDocument
): boolean {
    return document.content !== document.baseline;
}

export function documentLanguage(
    kind: DocumentKind
): string {
    switch (kind) {
        case "source":
            return "Structured Text";

        case "hardware":
            return "YAML";
    }
}

export function documentIcon(
    kind: DocumentKind
): string {
    switch (kind) {
        case "source":
            return "ST";

        case "hardware":
            return "YML";
    }
}
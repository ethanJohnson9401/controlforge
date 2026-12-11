
import {
    snippetCompletion
} from "@codemirror/autocomplete";

import type {
    Completion,
    CompletionContext,
    CompletionResult
} from "@codemirror/autocomplete";

type VariableKind =
    | "VAR"
    | "VAR_INPUT"
    | "VAR_OUTPUT";

interface DeclaredVariable {
    name: string;
    dataType: "BOOL";
    kind: VariableKind;
}

const declarationBlocks =
    new Set<VariableKind>([
        "VAR",
        "VAR_INPUT",
        "VAR_OUTPUT"
    ]);

const reservedWords = new Set([
    "PROGRAM",
    "END_PROGRAM",
    "VAR",
    "VAR_INPUT",
    "VAR_OUTPUT",
    "END_VAR",
    "BOOL",
    "TRUE",
    "FALSE",
    "AND",
    "OR",
    "XOR",
    "NOT"
]);

const programKeyword: Completion = {
    label: "PROGRAM",
    type: "keyword",
    info: "Begins a Structured Text program."
};

const endProgramKeyword: Completion = {
    label: "END_PROGRAM",
    type: "keyword",
    info: "Terminates the current program."
};

const declarationKeywords: Completion[] = [
    {
        label: "VAR",
        type: "keyword",
        info: "Declares internal Boolean variables."
    },
    {
        label: "VAR_INPUT",
        type: "keyword",
        info: "Declares hardware input variables."
    },
    {
        label: "VAR_OUTPUT",
        type: "keyword",
        info: "Declares hardware output variables."
    }
];

const endVarKeyword: Completion = {
    label: "END_VAR",
    type: "keyword",
    info: "Terminates a variable declaration block."
};

const booleanType: Completion = {
    label: "BOOL",
    type: "type",
    detail: "Boolean",
    info: "A logical value containing TRUE or FALSE."
};

const booleanConstants: Completion[] = [
    {
        label: "TRUE",
        type: "constant",
        detail: "BOOL",
        info: "The logical true value."
    },
    {
        label: "FALSE",
        type: "constant",
        detail: "BOOL",
        info: "The logical false value."
    }
];

const unaryOperators: Completion[] = [
    {
        label: "NOT",
        type: "keyword",
        detail: "Unary operator",
        info: "Inverts a Boolean expression."
    }
];

const binaryOperators: Completion[] = [
    {
        label: "AND",
        type: "keyword",
        detail: "Boolean operator",
        info: "TRUE when both operands are TRUE."
    },
    {
        label: "OR",
        type: "keyword",
        detail: "Boolean operator",
        info: "TRUE when at least one operand is TRUE."
    },
    {
        label: "XOR",
        type: "keyword",
        detail: "Boolean operator",
        info: "TRUE when the operands differ."
    }
];

// Snippets deliberately use only syntax
// currently supported by ControlForge.

const programSnippet = snippetCompletion(
    [
        "PROGRAM ${ProgramName}",
        "",
        "VAR",
        "\t${VariableName} : BOOL;",
        "END_VAR",
        "",
        "${VariableName} := TRUE;",
        "",
        "END_PROGRAM",
        "${}"
    ].join("\n"),
    {
        label: "PROGRAM",
        displayLabel: "PROGRAM — template",
        type: "snippet",
        detail: "Complete program",
        info: "Inserts a complete Boolean program."
    }
);

const declarationSnippets: Completion[] = [
    ...Array.from(declarationBlocks).map(
        kind =>
            snippetCompletion(
                [
                    kind,
                    "\t${VariableName} : BOOL;",
                    "END_VAR",
                    "${}"
                ].join("\n"),
                {
                    label: kind,
                    displayLabel: `${kind} — template`,
                    type: "snippet",
                    detail: "Declaration block",
                    info: `Inserts a ${kind} block.`
                }
            )
    )
];

const booleanDeclarationSnippet =
    snippetCompletion(
        "${VariableName} : BOOL;${}",
        {
            label: "boolvar",
            displayLabel: "BOOL variable",
            type: "snippet",
            detail: "Variable declaration",
            info: "Declares a Boolean variable."
        }
    );

const assignmentSnippet =
    snippetCompletion(
        "${Target} := ${TRUE};${}",
        {
            label: "assign",
            type: "snippet",
            detail: "Assignment",
            info: "Assigns a Boolean expression to a variable."
        }
    );

// Remove comments and strings while preserving
// source length and line boundaries.
//
// This prevents incomplete or commented-out
// declarations from producing false suggestions.

export function maskNonCode(
    source: string
): string {
    return source.replace(
        /\/\/[^\r\n]*|\(\*[\s\S]*?(?:\*\)|$)|'(?:[^'$\r\n]|\$.)*(?:'|(?=\r?\n|$))|"(?:[^"$\r\n]|\$.)*(?:"|(?=\r?\n|$))/g,
        match => match.replace(
            /[^\r\n]/g,
            " "
        )
    );
}

export function collectDeclaredVariables(
    source: string
): DeclaredVariable[] {
    const code = maskNonCode(source);

    const blocks =
        /\b(VAR_INPUT|VAR_OUTPUT|VAR)\b([\s\S]*?)(?:\bEND_VAR\b|$)/gi;

    const variables =
        new Map<string, DeclaredVariable>();

    for (const block of code.matchAll(blocks)) {
        const kind =
            block[1].toUpperCase() as VariableKind;

        const declarations =
            /\b([A-Za-z_][A-Za-z0-9_]*)\s*:\s*BOOL\s*;/gi;

        for (
            const declaration of
            block[2].matchAll(declarations)
            ) {
            const name = declaration[1];
            const normalized = name.toUpperCase();

            if (reservedWords.has(normalized)) {
                continue;
            }

            if (variables.has(normalized)) {
                continue;
            }

            variables.set(normalized, {
                name,
                dataType: "BOOL",
                kind
            });
        }
    }

    return Array.from(variables.values());
}

function describeVariable(
    variable: DeclaredVariable
): string {
    switch (variable.kind) {
        case "VAR_INPUT":
            return "Hardware input variable";

        case "VAR_OUTPUT":
            return "Hardware output variable";

        default:
            return "Internal program variable";
    }
}

function variableCompletion(
    variable: DeclaredVariable
): Completion {
    return {
        label: variable.name,
        type: "variable",
        detail: variable.dataType,
        boost: 10,
        info:
            `${describeVariable(variable)}.\n` +
            `Declared in ${variable.kind}.`
    };
}

function getCurrentBlock(
    code: string
): VariableKind | null {
    const tokens =
        code.matchAll(
            /\b(VAR_INPUT|VAR_OUTPUT|VAR|END_VAR)\b/gi
        );

    let current: VariableKind | null = null;

    for (const token of tokens) {
        const keyword = token[0].toUpperCase();

        if (keyword === "END_VAR") {
            current = null;
        } else {
            current = keyword as VariableKind;
        }
    }

    return current;
}

// Main CodeMirror completion source.

export function structuredTextCompletions(
    context: CompletionContext
): CompletionResult | null {
    if (context.state.readOnly) {
        return null;
    }

    const source =
        context.state.doc.toString();

    const code = maskNonCode(source);

    const position = context.pos;

    // Suppress suggestions inside comments
    // and string literals.

    if (
        position > 0 &&
        source[position - 1] !== code[position - 1]
    ) {
        return null;
    }

    const word = context.matchBefore(
        /[A-Za-z_][A-Za-z0-9_]*/
    );

    if (!word && !context.explicit) {
        return null;
    }

    const from = word?.from ?? position;

    const line =
        context.state.doc.lineAt(position);

    const prefix = code.slice(
        line.from,
        from
    );

    const precedingCode =
        code.slice(0, from);

    const block =
        getCurrentBlock(precedingCode);

    const variables =
        collectDeclaredVariables(source);

    let options: Completion[] = [];

    // Empty document: offer a complete program.

    if (!precedingCode.trim()) {
        options = [
            programKeyword,
            programSnippet
        ];
    }

        // Do not suggest a reserved keyword where
    // the program's identifier belongs.

    else if (
        /\bPROGRAM\s+$/i.test(precedingCode)
    ) {
        return null;
    }

    // Inside a variable declaration block.

    else if (block !== null) {
        if (/(?<!:):\s*$/.test(prefix)) {
            options = [
                booleanType
            ];
        } else if (!prefix.trim()) {
            options = [
                endVarKeyword,
                booleanDeclarationSnippet
            ];
        } else {
            return null;
        }
    }

    // Inside an assignment expression.

    else if (prefix.includes(":=")) {
        const expression =
            prefix.slice(
                prefix.indexOf(":=") + 2
            );

        const operandExpected =
            !expression.trim() ||
            /(?:\(|\bAND|\bOR|\bXOR|\bNOT)\s*$/i
                .test(expression);

        if (operandExpected) {
            options = [
                ...variables.map(variableCompletion),
                ...booleanConstants,
                ...unaryOperators
            ];
        } else {
            options = [
                ...binaryOperators
            ];
        }
    }

        // Outside declaration blocks:
        // suggest writable variables and program
    // structure.

    else if (!prefix.trim()) {
        const writableVariables =
            variables.filter(
                variable =>
                    variable.kind !== "VAR_INPUT"
            );

        options = [
            ...writableVariables.map(
                variableCompletion
            ),
            endProgramKeyword,
            assignmentSnippet
        ];

        // The parser requires declarations
        // before executable statements.

        if (!precedingCode.includes(":=")) {
            options.push(
                ...declarationKeywords,
                ...declarationSnippets
            );
        }
    }

    if (options.length === 0) {
        return null;
    }

    // Include an identifier's remaining characters
    // when completing in the middle of a word.

    const suffix = source
        .slice(position)
        .match(/^[A-Za-z0-9_]*/)?.[0] ?? "";

    return {
        from,
        to: position + suffix.length,
        options
    };
}

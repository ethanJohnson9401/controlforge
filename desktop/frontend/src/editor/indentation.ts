
import {
    indentService
} from "@codemirror/language";

import {
    maskNonCode
} from "./completions";

const blockStart =
    /^(?:VAR_INPUT|VAR_OUTPUT|VAR)\b/i;

const blockEnd =
    /^END_VAR\b/i;

const programBoundary =
    /^(?:PROGRAM|END_PROGRAM)\b/i;

export const structuredTextIndentation =
    indentService.of((context, position) => {
        const document = context.state.doc;

        const currentLine =
            document.lineAt(position);

        const precedingCode = maskNonCode(
            context.state.sliceDoc(
                0,
                currentLine.from
            )
        );

        const currentCode = maskNonCode(
            context.state.sliceDoc(
                0,
                currentLine.to
            )
        ).slice(currentLine.from).trim();

        // Closing declarations and program
        // boundaries align at the left margin.

        if (
            blockEnd.test(currentCode) ||
            programBoundary.test(currentCode) ||
            blockStart.test(currentCode)
        ) {
            return 0;
        }

        let insideDeclarationBlock = false;

        for (
            const rawLine of
            precedingCode.split("\n")
            ) {
            const line = rawLine.trim();

            if (blockStart.test(line)) {
                insideDeclarationBlock = true;
            } else if (
                blockEnd.test(line) ||
                programBoundary.test(line)
            ) {
                insideDeclarationBlock = false;
            }
        }

        if (insideDeclarationBlock) {
            return context.unit;
        }

        return 0;
    });

export const structuredTextIndentOnInput =
    /^\s*(?:END_VAR|END_PROGRAM|VAR_INPUT|VAR_OUTPUT|VAR)$/i;

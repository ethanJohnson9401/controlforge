
import {
    StreamLanguage
} from "@codemirror/language";

import type {
    StreamParser
} from "@codemirror/language";

interface StructuredTextState {
    inBlockComment: boolean;
}

const keywords = new Set([
    "PROGRAM",
    "END_PROGRAM",
    "FUNCTION",
    "END_FUNCTION",
    "FUNCTION_BLOCK",
    "END_FUNCTION_BLOCK",

    "VAR",
    "VAR_INPUT",
    "VAR_OUTPUT",
    "VAR_IN_OUT",
    "VAR_TEMP",
    "VAR_GLOBAL",
    "VAR_EXTERNAL",
    "END_VAR",

    "CONSTANT",
    "RETAIN",
    "NON_RETAIN",

    "IF",
    "THEN",
    "ELSIF",
    "ELSE",
    "END_IF",

    "CASE",
    "OF",
    "END_CASE",

    "FOR",
    "TO",
    "BY",
    "DO",
    "END_FOR",

    "WHILE",
    "END_WHILE",

    "REPEAT",
    "UNTIL",
    "END_REPEAT",

    "RETURN",
    "EXIT",
    "CONTINUE",

    "TYPE",
    "END_TYPE",
    "STRUCT",
    "END_STRUCT",
    "ARRAY",
    "AT"
]);

const dataTypes = new Set([
    "BOOL",
    "BYTE",
    "WORD",
    "DWORD",
    "LWORD",

    "SINT",
    "INT",
    "DINT",
    "LINT",

    "USINT",
    "UINT",
    "UDINT",
    "ULINT",

    "REAL",
    "LREAL",

    "STRING",
    "WSTRING",

    "TIME",
    "LTIME",
    "DATE",
    "TIME_OF_DAY",
    "DATE_AND_TIME"
]);

const logicalOperators = new Set([
    "AND",
    "OR",
    "XOR",
    "NOT",
    "MOD"
]);

const constants = new Set([
    "TRUE",
    "FALSE"
]);

const parser: StreamParser<StructuredTextState> = {
    name: "Structured Text",

    startState() {
        return {
            inBlockComment: false
        };
    },

    copyState(state) {
        return {
            ...state
        };
    },

    token(stream, state) {
        // Continue a multiline comment.

        if (state.inBlockComment) {
            while (!stream.eol()) {
                if (stream.match("*)")) {
                    state.inBlockComment = false;
                    break;
                }

                stream.next();
            }

            return "comment";
        }

        // Whitespace.

        if (stream.eatSpace()) {
            return null;
        }

        // Single-line comments.

        if (stream.match("//")) {
            stream.skipToEnd();
            return "comment";
        }

        // IEC-style multiline comments.

        if (stream.match("(*")) {
            state.inBlockComment = true;

            while (!stream.eol()) {
                if (stream.match("*)")) {
                    state.inBlockComment = false;
                    break;
                }

                stream.next();
            }

            return "comment";
        }

        // String literals.

        if (stream.match(/'(?:[^'$]|\$.)*'/)) {
            return "string";
        }

        if (stream.match(/"(?:[^"$]|\$.)*"/)) {
            return "string";
        }

        // Incomplete string literals while typing.

        if (
            stream.peek() === "'" ||
            stream.peek() === '"'
        ) {
            stream.skipToEnd();
            return "string";
        }

        // Base-specific numbers.

        if (
            stream.match(
                /(?:2|8|16)#[0-9A-Fa-f_]+/
            )
        ) {
            return "number";
        }

        // Decimal and floating-point numbers.

        if (
            stream.match(
                /\d[\d_]*(?:\.\d[\d_]*)?(?:[eE][+-]?\d[\d_]*)?/
            )
        ) {
            return "number";
        }

        // Identifiers and language keywords.

        if (
            stream.match(
                /[A-Za-z_][A-Za-z0-9_]*/
            )
        ) {
            const word = stream
                .current()
                .toUpperCase();

            if (constants.has(word)) {
                return "bool";
            }

            if (logicalOperators.has(word)) {
                return "operator";
            }

            if (dataTypes.has(word)) {
                return "typeName";
            }

            if (keywords.has(word)) {
                return "keyword";
            }

            return "variableName";
        }

        // Assignment and comparison operators.

        if (
            stream.match(
                /:=|=>|<>|<=|>=|\*\*|[+\-*\/=<>]/
            )
        ) {
            return "operator";
        }

        // Parentheses and other delimiters.

        if (stream.match(/[()[\]{}]/)) {
            return "bracket";
        }

        if (stream.match(/[;:,.]/)) {
            return "punctuation";
        }

        // Always consume at least one character.

        stream.next();

        return null;
    },

    languageData: {
        commentTokens: {
            line: "//",
            block: {
                open: "(*",
                close: "*)"
            }
        },

        closeBrackets: {
            brackets: [
                "(",
                "[",
                "'",
                '"'
            ]
        }
    }
};

export const structuredTextLanguage =
    StreamLanguage.define(parser);

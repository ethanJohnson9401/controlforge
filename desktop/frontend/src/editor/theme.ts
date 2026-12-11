
import {
    EditorView
} from "@codemirror/view";

import {
    HighlightStyle,
    syntaxHighlighting
} from "@codemirror/language";

import {
    tags
} from "@lezer/highlight";

export const controlForgeHighlightStyle =
    HighlightStyle.define([
        {
            tag: tags.keyword,
            color: "#c792ea",
            fontWeight: "500"
        },
        {
            tag: tags.typeName,
            color: "#ffcb6b"
        },
        {
            tag: tags.variableName,
            color: "#d8dee9"
        },
        {
            tag: tags.bool,
            color: "#f78c6c"
        },
        {
            tag: tags.number,
            color: "#f78c6c"
        },
        {
            tag: tags.string,
            color: "#c3e88d"
        },
        {
            tag: tags.comment,
            color: "#788390",
            fontStyle: "italic"
        },
        {
            tag: tags.operator,
            color: "#89ddff"
        },
        {
            tag: tags.bracket,
            color: "#abb2bf"
        },
        {
            tag: tags.punctuation,
            color: "#abb2bf"
        },
        {
            tag: tags.propertyName,
            color: "#82aaff"
        },
        {
            tag: tags.function(tags.variableName),
            color: "#82aaff"
        },
        {
            tag: tags.invalid,
            color: "#ff5370"
        }
    ]);

export const controlForgeTheme =
    EditorView.theme(
        {
            "&": {
                height: "100%",
                color: "var(--text-primary, #d8dee9)",
                backgroundColor:
                    "var(--bg-workspace, #18191d)",
                fontSize: "14px"
            },

            "&.cm-focused": {
                outline: "none"
            },

            ".cm-scroller": {
                overflow: "auto",
                fontFamily:
                    "var(--font-code, monospace)",
                lineHeight: "1.65"
            },

            ".cm-content": {
                padding: "12px 0",
                caretColor: "#f5f5f5"
            },

            ".cm-line": {
                padding: "0 12px"
            },

            ".cm-cursor, .cm-dropCursor": {
                borderLeftColor: "#f5f5f5"
            },

            ".cm-gutters": {
                backgroundColor:
                    "var(--bg-sidebar, #202127)",
                color:
                    "var(--text-muted, #747783)",
                borderRight:
                    "1px solid var(--border-color)"
            },

            ".cm-lineNumbers .cm-gutterElement": {
                minWidth: "36px",
                padding: "0 10px 0 6px"
            },

            ".cm-activeLine": {
                backgroundColor: "#ffffff07"
            },

            ".cm-activeLineGutter": {
                backgroundColor: "#ffffff0a",
                color: "#d8dee9"
            },

            "&.cm-focused .cm-selectionBackground, .cm-selectionBackground": {
                backgroundColor: "#355174"
            },

            ".cm-selectionMatch": {
                backgroundColor: "#89ddff20"
            },

            ".cm-matchingBracket": {
                backgroundColor: "#89ddff30",
                outline: "1px solid #89ddff60"
            },

            ".cm-nonmatchingBracket": {
                backgroundColor: "#ff537033"
            },

            ".cm-searchMatch": {
                backgroundColor: "#ffcb6b30",
                outline: "1px solid #ffcb6b50"
            },

            ".cm-searchMatch.cm-searchMatch-selected": {
                backgroundColor: "#ffcb6b60"
            },

            ".cm-panels": {
                backgroundColor:
                    "var(--bg-toolbar, #25262b)",
                color: "inherit"
            },

            ".cm-panels.cm-panels-top": {
                borderBottom:
                    "1px solid var(--border-color)"
            },

            ".cm-panels.cm-panels-bottom": {
                borderTop:
                    "1px solid var(--border-color)"
            },

            ".cm-panel": {
                padding: "8px"
            },

            ".cm-textfield": {
                backgroundColor:
                    "var(--bg-workspace)",
                border:
                    "1px solid var(--border-color)",
                color: "inherit",
                padding: "4px 8px",
                borderRadius: "4px"
            },

            ".cm-button": {
                backgroundImage: "none",
                backgroundColor:
                    "var(--bg-toolbar)",
                border:
                    "1px solid var(--border-color)",
                color: "inherit",
                borderRadius: "4px"
            },

            ".cm-tooltip": {
                backgroundColor:
                    "var(--bg-toolbar)",
                color: "inherit",
                border:
                    "1px solid var(--border-color)"
            },

            ".cm-tooltip-autocomplete ul li[aria-selected]": {
                backgroundColor:
                    "var(--bg-selection)",
                color: "inherit"
            }
        },

        {
            dark: true
        }
    );

export const controlForgeSyntaxHighlighting =
    syntaxHighlighting(
        controlForgeHighlightStyle
    );


<script lang="ts">
    import { onMount, untrack } from "svelte";

    import { basicSetup } from "codemirror";

    import {
        Compartment,
        EditorState,
        Transaction
    } from "@codemirror/state";

    import {
        EditorView,
        keymap
    } from "@codemirror/view";

    import {
        indentWithTab,
        undo,
        redo,
        undoDepth,
        redoDepth,
        selectAll,
        isolateHistory
    } from "@codemirror/commands";

    import {
        openSearchPanel,
        gotoLine
    } from "@codemirror/search";

    import {
        autocompletion,
        closeCompletion,
        completionStatus,
        acceptCompletion,
        nextSnippetField,
        prevSnippetField
    } from "@codemirror/autocomplete";

    import {
        indentUnit
    } from "@codemirror/language";

    import {
        yaml
    } from "@codemirror/lang-yaml";

    import {
        structuredTextLanguage
    } from "../editor/structuredText";

    import {
        structuredTextCompletions
    } from "../editor/completions";

    import {
        structuredTextIndentation,
        structuredTextIndentOnInput
    } from "../editor/indentation";

    import {
        controlForgeTheme,
        controlForgeSyntaxHighlighting
    } from "../editor/theme";

    interface Props {
        source: string;
        language?: string;
        readonly?: boolean;
        active?: boolean;

        onSourceChange?: (
            content: string
        ) => void;

        onHistoryChange?: (
            canUndo: boolean,
            canRedo: boolean
        ) => void;
    }

    let {
        source = $bindable(""),
        language = "Structured Text",
        readonly = false,
        active = true,
        onSourceChange,
        onHistoryChange
    }: Props = $props();

    let host: HTMLDivElement;

    let view =
        $state.raw<EditorView | null>(null);

    const languageCompartment =
        new Compartment();

    const readonlyCompartment =
        new Compartment();

    const indentationCompartment =
        new Compartment();

    function getLanguageExtension(
        languageName: string
    ) {
        switch (
            languageName.trim().toLowerCase()
            ) {
            case "yaml":
            case "yml":
                return [
                    yaml()
                ];

            case "structured text":
            case "st":
                return [
                    structuredTextLanguage,

                    structuredTextIndentation,

                    structuredTextLanguage.data.of({
                        autocomplete:
                        structuredTextCompletions,

                        indentOnInput:
                        structuredTextIndentOnInput
                    }),

                    autocompletion({
                        activateOnTyping: true,
                        maxRenderedOptions: 12,
                        defaultKeymap: true
                    })
                ];

            default:
                return [];
        }
    }

    function getIndentation(
        languageName: string
    ) {
        const normalized =
            languageName.trim().toLowerCase();

        if (
            normalized === "yaml" ||
            normalized === "yml"
        ) {
            return indentUnit.of("  ");
        }

        return indentUnit.of("    ");
    }

    function getReadonlyExtensions(
        value: boolean
    ) {
        return [
            EditorState.readOnly.of(value),

            EditorView.editable.of(!value)
        ];
    }

    // Tab first accepts completions or advances
    // through a snippet. Otherwise, indent.

    const editorKeymap = keymap.of([
        {
            key: "Tab",

            run(editor) {
                if (editor.state.readOnly) {
                    return false;
                }

                if (
                    completionStatus(editor.state)
                    === "active"
                ) {
                    return acceptCompletion(editor);
                }

                if (nextSnippetField(editor)) {
                    return true;
                }

                return indentWithTab.run?.(
                    editor
                ) ?? false;
            },

            shift(editor) {
                if (editor.state.readOnly) {
                    return false;
                }

                if (prevSnippetField(editor)) {
                    return true;
                }

                return indentWithTab.shift?.(
                    editor
                ) ?? false;
            }
        }
    ]);

    function reportHistory(
        state: EditorState
    ) {
        onHistoryChange?.(
            undoDepth(state) > 0,
            redoDepth(state) > 0
        );
    }

    // Public editor commands.

    export function focusEditor(): void {
        if (!view || !active || readonly) {
            return;
        }

        view.focus();
    }

    export function undoEdit(): boolean {
        if (!view || readonly || !active) {
            return false;
        }

        view.focus();

        return undo(view);
    }

    export function redoEdit(): boolean {
        if (!view || readonly || !active) {
            return false;
        }

        view.focus();

        return redo(view);
    }

    export function findText(): boolean {
        if (!view || !active || readonly) {
            return false;
        }

        view.focus();

        return openSearchPanel(view);
    }

    export function goToLine(): boolean {
        if (!view || !active || readonly) {
            return false;
        }

        view.focus();

        return gotoLine(view);
    }

    export function selectAllText(): boolean {
        if (!view || !active || readonly) {
            return false;
        }

        view.focus();

        return selectAll(view);
    }

    // Each document retains its own editor
    // instance, selection and history.

    onMount(() => {
        const state = EditorState.create({
            doc: source,

            extensions: [
                editorKeymap,

                basicSetup,

                controlForgeTheme,

                controlForgeSyntaxHighlighting,

                EditorState.tabSize.of(4),

                indentationCompartment.of(
                    getIndentation(language)
                ),

                languageCompartment.of(
                    getLanguageExtension(language)
                ),

                readonlyCompartment.of(
                    getReadonlyExtensions(readonly)
                ),

                EditorView.contentAttributes.of({
                    "aria-label": `${language} editor`,
                    spellcheck: "false",
                    autocorrect: "off",
                    autocapitalize: "off"
                }),

                EditorView.updateListener.of(
                    update => {
                        if (update.docChanged) {
                            const content =
                                update.state.doc.toString();

                            if (content !== source) {
                                if (onSourceChange) {
                                    onSourceChange(content);
                                } else {
                                    source = content;
                                }
                            }
                        }

                        const oldUndo =
                            undoDepth(update.startState);

                        const newUndo =
                            undoDepth(update.state);

                        const oldRedo =
                            redoDepth(update.startState);

                        const newRedo =
                            redoDepth(update.state);

                        if (
                            oldUndo !== newUndo ||
                            oldRedo !== newRedo
                        ) {
                            reportHistory(update.state);
                        }
                    }
                )
            ]
        });

        view = new EditorView({
            state,
            parent: host
        });

        reportHistory(state);

        return () => {
            view?.destroy();
            view = null;
        };
    });

    // External document synchronization.

    $effect(() => {
        const currentView = view;
        const nextSource = source;

        if (!currentView) {
            return;
        }

        untrack(() => {
            const currentSource =
                currentView.state.doc.toString();

            if (currentSource === nextSource) {
                return;
            }

            currentView.dispatch({
                changes: {
                    from: 0,

                    to:
                    currentView.state.doc.length,

                    insert: nextSource
                },

                annotations: [
                    Transaction.addToHistory.of(true),

                    Transaction.userEvent.of(
                        "input.external"
                    ),

                    isolateHistory.of("full")
                ]
            });
        });
    });

    // Language configuration.

    $effect(() => {
        const currentView = view;
        const nextLanguage = language;

        if (!currentView) {
            return;
        }

        untrack(() => {
            currentView.dispatch({
                effects: [
                    languageCompartment.reconfigure(
                        getLanguageExtension(
                            nextLanguage
                        )
                    ),

                    indentationCompartment.reconfigure(
                        getIndentation(
                            nextLanguage
                        )
                    )
                ]
            });
        });
    });

    // Workspace locking.

    $effect(() => {
        const currentView = view;
        const nextReadonly = readonly;

        if (!currentView) {
            return;
        }

        untrack(() => {
            if (nextReadonly) {
                closeCompletion(currentView);
            }

            currentView.dispatch({
                effects:
                    readonlyCompartment.reconfigure(
                        getReadonlyExtensions(
                            nextReadonly
                        )
                    )
            });
        });
    });

    // Restore active editor focus.
    //
    // Close completion popups when switching
    // away from a document.

    $effect(() => {
        const currentView = view;
        const isActive = active;

        if (!currentView) {
            return;
        }

        if (!isActive) {
            untrack(() => {
                closeCompletion(currentView);
            });

            return;
        }

        const frame = requestAnimationFrame(() => {
            if (
                view !== currentView ||
                !active
            ) {
                return;
            }

            currentView.requestMeasure();

            if (
                !readonly &&
                !document.querySelector("dialog[open]")
            ) {
                currentView.focus();
            }
        });

        return () => {
            cancelAnimationFrame(frame);
        };
    });
</script>

<div
        class="editor-container"
        class:readonly
>
    <div
            class="editor-host"
            bind:this={host}
    ></div>
</div>

<style>
    .editor-container {
        display: flex;
        flex-direction: column;
        flex: 1;

        min-width: 0;
        min-height: 0;

        overflow: hidden;

        background: var(--bg-workspace);

        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
    }

    .editor-host {
        flex: 1;

        min-width: 0;
        min-height: 0;

        overflow: hidden;
    }

    .editor-host :global(.cm-editor) {
        height: 100%;
        min-height: 0;
    }

    .editor-container.readonly {
        opacity: 0.9;
    }
</style>

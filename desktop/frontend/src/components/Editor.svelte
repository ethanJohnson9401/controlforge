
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

    import { indentUnit } from "@codemirror/language";
    import { yaml } from "@codemirror/lang-yaml";

    import {
        structuredTextLanguage
    } from "../editor/structuredText";

    import {
        controlForgeTheme,
        controlForgeSyntaxHighlighting
    } from "../editor/theme";

    // Component properties.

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

    // CodeMirror instance.

    let host: HTMLDivElement;

    let view =
        $state.raw<EditorView | null>(null);

    // Compartments allow configuration changes
    // without recreating the editor.

    const languageCompartment =
        new Compartment();

    const readonlyCompartment =
        new Compartment();

    const indentationCompartment =
        new Compartment();

    // Language configuration.

    function getLanguageExtension(
        languageName: string
    ) {
        switch (
            languageName.trim().toLowerCase()
            ) {
            case "yaml":
            case "yml":
                return yaml();

            case "structured text":
            case "st":
                return structuredTextLanguage;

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

    // Report editor history availability
    // to the parent application.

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

    // Initialize CodeMirror.
    //
    // Each document owns a separate EditorView
    // and therefore independent editor history.

    onMount(() => {
        const state = EditorState.create({
            doc: source,

            extensions: [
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

                keymap.of([
                    indentWithTab
                ]),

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
                                // Send changes directly to the
                                // document associated with this editor.

                                if (onSourceChange) {
                                    onSourceChange(content);
                                } else {
                                    source = content;
                                }
                            }
                        }

                        // Only notify the parent when
                        // history availability changes.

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

    // Synchronize external document changes.
    //
    // Examples include graphical hardware
    // configuration updates.
    //
    // External changes are recorded as separate
    // undoable transactions.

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
                    to: currentView.state.doc.length,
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

    // Update syntax highlighting and indentation.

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

    // Update read-only mode without clearing
    // history or recreating the editor.

    $effect(() => {
        const currentView = view;
        const nextReadonly = readonly;

        if (!currentView) {
            return;
        }

        untrack(() => {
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

    // Restore the active editor after a tab switch.
    //
    // CodeMirror retains its internal selection,
    // cursor position and editor history.
    //
    // Restoring focus makes that selection active
    // again without requiring another mouse click.

    $effect(() => {
        const currentView = view;
        const isActive = active;

        if (!currentView || !isActive) {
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

            // Do not steal focus from an open dialog.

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

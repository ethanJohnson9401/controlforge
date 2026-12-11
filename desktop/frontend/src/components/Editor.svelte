
<script lang="ts">
    import {
        onMount,
        untrack
    } from "svelte";

    import {
        basicSetup
    } from "codemirror";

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
        indentWithTab
    } from "@codemirror/commands";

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
        controlForgeTheme,
        controlForgeSyntaxHighlighting
    } from "../editor/theme";

    interface Props {
        source: string;
        language?: string;
        readonly?: boolean;
    }

    let {
        source = $bindable(""),
        language = "Structured Text",
        readonly = false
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
                    "aria-label": "Source code editor",
                    spellcheck: "false",
                    autocorrect: "off",
                    autocapitalize: "off"
                }),

                EditorView.updateListener.of(
                    update => {
                        if (!update.docChanged) {
                            return;
                        }

                        const content =
                            update.state.doc.toString();

                        // Keep the Svelte document buffer
                        // synchronized with CodeMirror.

                        if (content !== source) {
                            source = content;
                        }
                    }
                )
            ]
        });

        view = new EditorView({
            state,
            parent: host
        });

        return () => {
            view?.destroy();
            view = null;
        };
    });

    // Synchronize external document changes.
    //
    // For example, the graphical hardware editor
    // can replace the YAML document contents.

    $effect(() => {
        const currentView = view;
        const nextSource = source;

        if (!currentView) return;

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

                annotations:
                    Transaction.addToHistory.of(false)
            });
        });
    });

    // Update syntax highlighting and indentation
    // when the document language changes.

    $effect(() => {
        const currentView = view;
        const nextLanguage = language;

        if (!currentView) return;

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

    // Preserve workspace locking during saves,
    // code generation, builds and uploads.

    $effect(() => {
        const currentView = view;
        const nextReadonly = readonly;

        if (!currentView) return;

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

        border:
                1px solid var(--border-color);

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

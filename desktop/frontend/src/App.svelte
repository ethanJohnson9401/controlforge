
<script lang="ts">
  import {
    validate,
    CompilerServiceError
  } from "./services/compiler";
  import Toolbar from "./components/Toolbar.svelte";
  import Editor from "./components/Editor.svelte";
  import Diagnostics from "./components/Diagnostics.svelte";
  import Sidebar from "./components/Sidebar.svelte";
  import StatusBar from "./components/StatusBar.svelte";
  import EditorTabs from "./components/EditorTabs.svelte";
  import Splitter from "./components/Splitter.svelte";
  import MenuBar from "./components/MenuBar.svelte";
  import type { Menu } from "./types/menu";
  import AboutDialog from "./components/AboutDialog.svelte";
  import { handleShortcut } from "./services/shortcuts";
  import type { Shortcut } from "./services/shortcuts";

  const initialSource = `PROGRAM LedOn

VAR_OUTPUT
    LED : BOOL;
END_VAR

LED := TRUE;

END_PROGRAM`;


  const MIN_SIDEBAR_WIDTH = 160;
  const MAX_SIDEBAR_WIDTH = 480;
  const MIN_DIAGNOSTICS_HEIGHT = 100;
  const MAX_DIAGNOSTICS_HEIGHT = 400;

  let documentBaseline = $state(initialSource);
  let diagnosticsHeight = $state(160);
  let sidebarWidth = $state(240);
  let source = $state(initialSource);
  let isModified = $derived(
          source !== documentBaseline
  );
  let errors = $state<string[]>([]);
  let success = $state(false);
  let validating = $state(false);
  let validatedSource = $state<string | null>(null);
  let hasValidated = $derived(validatedSource !== null);
  let isValidationCurrent = $derived(
          hasValidated && source === validatedSource
  );
  let needsValidation = $derived(
          hasValidated && !isValidationCurrent
  );
  let explorerVisible = $state(true);
  let diagnosticsVisible = $state(true);
  let aboutVisible = $state(false);

  let menus: Menu[] = $derived([
    {
      label: "File",
      items: [
        {
          label: "New Document",
          action: newDocument,
          disabled: validating,
          shortcut: "Ctrl+N"
        },
        { label: "Open Project...", disabled: true },
        { label: "Save", disabled: true },
        { label: "Save As...", disabled: true }
      ]
    },
    {
      label: "Edit",
      items: [
        { label: "Undo", disabled: true },
        { label: "Redo", disabled: true },
        { label: "Find...", disabled: true }
      ]
    },
    {
      label: "View",
      items: [
        {
          label: explorerVisible
                  ? "Hide Explorer"
                  : "Show Explorer",
          action: toggleExplorer,
          shortcut: "Ctrl+B"
        },
        {
          label: diagnosticsVisible
                  ? "Hide Diagnostics"
                  : "Show Diagnostics",
          action: toggleDiagnostics,
          shortcut: "Ctrl+J"
        },
        {
          label: "Reset Layout",
          action: resetLayout,
          shortcut: "Ctrl+Shift+R"
        }
      ]
    },
    {
      label: "Build",
      items: [
        {
          label: "Validate Source",
          action: validateSource,
          disabled: validating,
          shortcut: "F7"
        },
        {
          label: "Generate Arduino Code",
          disabled: true
        },
        {
          label: "Build Firmware",
          disabled: true
        },
        {
          label: "Upload Firmware",
          disabled: true
        }
      ]
    },
    {
      label: "Help",
      items: [
        {
          label: "About ControlForge",
          action: showAbout
        }
      ]
    }
  ]);

  async function validateSource() {
    if (validating) {
      return;
    }
    validating = true;

    // Capture the exact source being submitted.
    const submittedSource = source;

    try {
      const result = await validate(submittedSource);

      success = result.success;
      errors = result.errors;
      validatedSource = submittedSource;
    } catch (error) {
      success = false;

      if (error instanceof CompilerServiceError) {
        errors = [error.message];
      } else {
        errors = ["An unexpected application error occurred."];
      }

      console.error(error);
      validatedSource = submittedSource;
    } finally {
      validating = false;
    }
  }

  function resizeSidebar(delta: number) {
    sidebarWidth = Math.min(
            MAX_SIDEBAR_WIDTH,
            Math.max(
                    MIN_SIDEBAR_WIDTH,
                    sidebarWidth + delta
            )
    );
  }

  function resizeDiagnostics(delta: number) {
    diagnosticsHeight = Math.min(
            MAX_DIAGNOSTICS_HEIGHT,
            Math.max(
                    MIN_DIAGNOSTICS_HEIGHT,
                    diagnosticsHeight - delta
            )
    );
  }

  function toggleExplorer() {
    explorerVisible = !explorerVisible;
  }

  function toggleDiagnostics() {
    diagnosticsVisible = !diagnosticsVisible;
  }

  function resetLayout() {
    explorerVisible = true;
    diagnosticsVisible = true;

    sidebarWidth = 240;
    diagnosticsHeight = 160;
  }

  function showAbout() {
    aboutVisible = true;
  }

  function closeAbout() {
    aboutVisible = false;
  }

  function newDocument() {
    if (validating) return;

    if (
            isModified &&
            !window.confirm("Discard unsaved changes?")
    ) {
      return;
    }

    const template = `PROGRAM Main

VAR
    Example : BOOL;
END_VAR

Example := FALSE;

END_PROGRAM`;

    source = template;
    documentBaseline = template;

    errors = [];
    success = false;
    validatedSource = null;
  }


  const shortcuts: Shortcut[] = [
    {
      key: "n",
      mod: true,
      action: newDocument
    },
    {
      key: "F7",
      action: validateSource
    },
    {
      key: "b",
      mod: true,
      action: toggleExplorer
    },
    {
      key: "j",
      mod: true,
      action: toggleDiagnostics
    },
    {
      key: "r",
      mod: true,
      shift: true,
      action: resetLayout
    }
  ];

  function handleGlobalKey(event: KeyboardEvent) {
    // Do not execute workspace commands inside modal dialogs.
    if (
            aboutVisible ||
            document.querySelector("dialog[open]")
    ) {
      return;
    }

    handleShortcut(event, shortcuts);
  }


</script>

<svelte:window onkeydown={handleGlobalKey} />

<div class="application">
  <MenuBar menus={menus} />

  <Toolbar
          validating={validating}
          onValidate={validateSource}
  />


  <div class="workspace">
    {#if explorerVisible}
      <Sidebar width={sidebarWidth} />

      <Splitter
              orientation="vertical"
              label="Resize sidebar"
              value={sidebarWidth}
              min={MIN_SIDEBAR_WIDTH}
              max={MAX_SIDEBAR_WIDTH}
              onResize={resizeSidebar}
      />
    {/if}

    <main>
      <EditorTabs
              filename="main.st"
              modified={isModified}
      />

      <Editor bind:source={source} />

      {#if diagnosticsVisible}
        <Splitter
                orientation="horizontal"
                label="Resize diagnostics"
                value={diagnosticsHeight}
                min={MIN_DIAGNOSTICS_HEIGHT}
                max={MAX_DIAGNOSTICS_HEIGHT}
                onResize={resizeDiagnostics}
        />

        <Diagnostics
                errors={isValidationCurrent ? errors : []}
                success={isValidationCurrent && success}
                validating={validating}
                hasValidated={isValidationCurrent}
                height={diagnosticsHeight}
        />
      {/if}
    </main>
  </div>


  <StatusBar
          validating={validating}
          hasValidated={isValidationCurrent}
          success={isValidationCurrent && success}
          errorCount={isValidationCurrent ? errors.length : 0}
          needsValidation={needsValidation}
  />

  {#if aboutVisible}
    <AboutDialog onClose={closeAbout} />
  {/if}
</div>

<style>
  .application {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .workspace {
    display: flex;
    flex: 1;
    min-height: 0;
  }

  main {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0;
    min-height: 0;
    gap: var(--space-md);
    padding: var(--space-lg);
    overflow: hidden;
  }
</style>


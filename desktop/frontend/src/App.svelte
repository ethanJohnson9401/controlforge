
<script lang="ts">
  import {
    validate,
    CompilerServiceError
  } from "./services/compiler";

  import {
    createProjectDocument,
    openProjectDocument,
    closeProject,
    saveSource,
    selectProjectParent,
    selectProjectDirectory
  } from "./services/project";

  import type {
    ProjectInfo
  } from "./services/project";

  import Toolbar from "./components/Toolbar.svelte";
  import Editor from "./components/Editor.svelte";
  import Diagnostics from "./components/Diagnostics.svelte";
  import Sidebar from "./components/Sidebar.svelte";
  import StatusBar from "./components/StatusBar.svelte";
  import EditorTabs from "./components/EditorTabs.svelte";
  import Splitter from "./components/Splitter.svelte";
  import MenuBar from "./components/MenuBar.svelte";
  import AboutDialog from "./components/AboutDialog.svelte";
  import NewProjectDialog from "./components/NewProjectDialog.svelte";

  import type { Menu } from "./types/menu";

  import {
    handleShortcut
  } from "./services/shortcuts";

  import type {
    Shortcut
  } from "./services/shortcuts";

  import { onMount } from "svelte";

  import UnsavedChangesDialog
    from "./components/UnsavedChangesDialog.svelte";

  import {
    requestExit,
    onExitRequested
  } from "./services/lifecycle";

  const MIN_SIDEBAR_WIDTH = 160;
  const MAX_SIDEBAR_WIDTH = 480;
  const MIN_DIAGNOSTICS_HEIGHT = 100;
  const MAX_DIAGNOSTICS_HEIGHT = 400;

  // Workspace state.

  let activeProject = $state<ProjectInfo | null>(null);
  let projectBusy = $state(false);
  let projectError = $state("");
  let newProjectVisible = $state(false);

  // Document state.

  let source = $state("");
  let documentBaseline = $state("");

  let isModified = $derived(
          source !== documentBaseline
  );

  let editorFilename = $derived(
          activeProject
                  ? activeProject.entryPointPath
                  .split(/[\\/]/).pop() || "main.st"
                  : "Untitled.st"
  );

  // Compiler state.

  let errors = $state<string[]>([]);
  let success = $state(false);
  let validating = $state(false);
  let validatedSource = $state<string | null>(null);

  let hasValidated = $derived(
          validatedSource !== null
  );

  let isValidationCurrent = $derived(
          hasValidated && source === validatedSource
  );

  let needsValidation = $derived(
          hasValidated && !isValidationCurrent
  );

  // Layout state.

  let diagnosticsHeight = $state(160);
  let sidebarWidth = $state(240);

  let explorerVisible = $state(true);
  let diagnosticsVisible = $state(true);
  let aboutVisible = $state(false);

  let unsavedDialogVisible = $state(false);

  let pendingAction:
          (() => void | Promise<void>) | null = null;

  let busy = $derived(
          projectBusy ||
          validating ||
          newProjectVisible ||
          unsavedDialogVisible
  );

  // Project lifecycle.

  function withUnsavedProtection(
          action: () => void | Promise<void>
  ) {
    if (busy) return;

    if (!isModified) {
      void action();
      return;
    }

    pendingAction = action;
    unsavedDialogVisible = true;
  }

  function cancelPendingAction() {
    pendingAction = null;
    unsavedDialogVisible = false;
  }

  async function continuePendingAction() {
    const action = pendingAction;

    pendingAction = null;
    unsavedDialogVisible = false;

    if (action) {
      await action();
    }
  }

  async function saveAndContinue() {
    unsavedDialogVisible = false;

    const saved = await saveCurrentDocument();

    if (!saved) {
      pendingAction = null;
      return;
    }

    await continuePendingAction();
  }

  function resetValidation() {
    errors = [];
    success = false;
    validatedSource = null;
  }

  function applyProject(
          info: ProjectInfo,
          content: string
  ) {
    activeProject = info;
    source = content;
    documentBaseline = content;
    resetValidation();
  }

  function reportProjectError(error: unknown) {
    projectError = error instanceof Error
            ? error.message
            : String(error);

    console.error(error);
  }

  function showNewProject() {
    withUnsavedProtection(() => {
      newProjectVisible = true;
    });
  }

  async function createNewProject(name: string) {
    if (projectBusy || validating) return;

    newProjectVisible = false;
    projectBusy = true;
    projectError = "";

    try {
      const parent = await selectProjectParent();

      if (!parent) return;

      const document = await createProjectDocument(
              parent,
              name
      );

      applyProject(
              document.info,
              document.source
      );
    } catch (error) {
      reportProjectError(error);
    } finally {
      projectBusy = false;
    }
  }

  function openExistingProject() {
    withUnsavedProtection(openProjectInternal);
  }

  async function openProjectInternal() {
    if (busy) return;

    projectBusy = true;
    projectError = "";

    try {
      const root = await selectProjectDirectory();

      if (!root) return;

      const document = await openProjectDocument(root);

      applyProject(
              document.info,
              document.source
      );
    } catch (error) {
      reportProjectError(error);
    } finally {
      projectBusy = false;
    }
  }

  async function saveCurrentDocument(): Promise<boolean> {
    if (!activeProject || busy) return false;
    if (!isModified) return true;

    projectBusy = true;
    projectError = "";

    const submittedSource = source;

    try {
      await saveSource(submittedSource);

      documentBaseline = submittedSource;

      return true;
    } catch (error) {
      reportProjectError(error);

      return false;
    } finally {
      projectBusy = false;
    }
  }

  function closeCurrentProject() {
    if (!activeProject) return;

    withUnsavedProtection(closeProjectInternal);
  }

  async function closeProjectInternal() {
    if (!activeProject || busy) return;

    projectBusy = true;
    projectError = "";

    try {
      await closeProject();

      activeProject = null;
      source = "";
      documentBaseline = "";

      resetValidation();
    } catch (error) {
      reportProjectError(error);
    } finally {
      projectBusy = false;
    }
  }

  function exitApplication() {
    withUnsavedProtection(exitApplicationInternal);
  }

  async function exitApplicationInternal() {
    if (busy) return;

    projectBusy = true;
    projectError = "";

    try {
      await requestExit();
    } catch (error) {
      reportProjectError(error);
      projectBusy = false;
    }
  }

  onMount(() => {
    const unsubscribe = onExitRequested(() => {
      if (aboutVisible) {
        aboutVisible = false;
      }

      exitApplication();
    });

    return unsubscribe;
  });

  // Compiler operations.

  async function validateSource() {
    if (!activeProject || busy) return;

    validating = true;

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
        errors = [
          "An unexpected application error occurred."
        ];
      }

      console.error(error);
      validatedSource = submittedSource;
    } finally {
      validating = false;
    }
  }

  // Layout operations.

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

  // Application menus.

  let menus: Menu[] = $derived([
    {
      label: "File",
      items: [
        {
          label: "New Project...",
          action: showNewProject,
          disabled: busy,
          shortcut: "Ctrl+N"
        },
        {
          label: "Open Project...",
          action: openExistingProject,
          disabled: busy,
          shortcut: "Ctrl+O"
        },
        {
          label: "Save",
          action: saveCurrentDocument,
          disabled:
                  !activeProject ||
                  !isModified ||
                  busy,
          shortcut: "Ctrl+S"
        },
        {
          label: "Close Project",
          action: closeCurrentProject,
          disabled: !activeProject || busy
        },
        {
          label: "Exit",
          action: exitApplication,
          disabled: busy,
          shortcut: "Ctrl+Q"
        }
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
          disabled: !activeProject || busy,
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

  // Keyboard shortcuts.

  const shortcuts: Shortcut[] = [
    {
      key: "n",
      mod: true,
      action: showNewProject
    },
    {
      key: "o",
      mod: true,
      action: openExistingProject
    },
    {
      key: "s",
      mod: true,
      action: saveCurrentDocument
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
    },
    {
      key: "q",
      mod: true,
      action: exitApplication
    },
  ];

  function handleGlobalKey(event: KeyboardEvent) {
    if (
            aboutVisible ||
            newProjectVisible ||
            unsavedDialogVisible ||
            projectBusy ||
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
          busy={busy}
          hasProject={activeProject !== null}
          modified={isModified}
          onNew={showNewProject}
          onOpen={openExistingProject}
          onSave={saveCurrentDocument}
          onValidate={validateSource}
  />

  {#if projectError}
    <div class="project-error" role="alert">
      <span>{projectError}</span>

      <button onclick={() => projectError = ""}>
        Dismiss
      </button>
    </div>
  {/if}

  <div class="workspace">
    {#if explorerVisible}
      <Sidebar
              width={sidebarWidth}
              project={activeProject}
      />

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
      {#if activeProject}
        <EditorTabs
                filename={editorFilename}
                modified={isModified}
        />

        <Editor
                bind:source={source}
                readonly={projectBusy}
        />
      {:else}
        <section class="welcome">
          <h1>ControlForge</h1>

          <p>
            Structured Text Development Environment
          </p>

          <div class="welcome-actions">
            <button
                    onclick={showNewProject}
                    disabled={busy}
            >
              New Project
            </button>

            <button
                    onclick={openExistingProject}
                    disabled={busy}
            >
              Open Project
            </button>
          </div>
        </section>
      {/if}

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
          errorCount={
            isValidationCurrent
                ? errors.length
                : 0
        }
          needsValidation={needsValidation}
  />

  {#if aboutVisible}
    <AboutDialog onClose={closeAbout} />
  {/if}

  {#if newProjectVisible}
    <NewProjectDialog
            onCreate={createNewProject}
            onClose={() => newProjectVisible = false}
    />
  {/if}

  {#if unsavedDialogVisible}
    <UnsavedChangesDialog
            filename={editorFilename}
            onSave={saveAndContinue}
            onDiscard={continuePendingAction}
            onCancel={cancelPendingAction}
    />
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

  .project-error {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-md);
    padding: var(--space-md);
    background: var(--bg-toolbar);
    border-bottom: 1px solid var(--border-color);
    color: #e57373;
    font-size: 13px;
  }

  .welcome {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-lg);
    overflow: auto;
  }

  .welcome h1 {
    margin: 0;
    font-size: 32px;
    font-weight: 600;
  }

  .welcome p {
    margin: 0;
    color: var(--text-secondary);
  }

  .welcome-actions {
    display: flex;
    gap: var(--space-md);
  }
</style>

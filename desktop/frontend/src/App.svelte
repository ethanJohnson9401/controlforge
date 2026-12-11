
<script lang="ts">
  import { onMount } from "svelte";

  import {
    validateProject,
    generateProject,
    CompilerServiceError
  } from "./services/compiler";

  import type {
    CompilationResult
  } from "./services/compiler";

  import {
    createProjectDocument,
    openProjectDocument,
    closeProject,
    saveSource,
    saveHardware,
    selectProjectParent,
    selectProjectDirectory
  } from "./services/project";

  import type { ProjectInfo } from "./services/project";

  import {
    requestExit,
    onExitRequested
  } from "./services/lifecycle";

  import {
    createDocument,
    isDocumentModified,
    documentLanguage
  } from "./types/document";

  import type {
    DocumentKind,
    EditorDocument
  } from "./types/document";

  import {
    buildProject,
    uploadProject
  } from "./services/firmware";

  import type {
    FirmwareBuildResult,
    FirmwareDevice,
    FirmwareUploadResult
  } from "./services/firmware";

  import { handleShortcut } from "./services/shortcuts";
  import type { Shortcut } from "./services/shortcuts";
  import type { Menu } from "./types/menu";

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
  import UnsavedChangesDialog from "./components/UnsavedChangesDialog.svelte";
  import HardwareEditor from "./components/HardwareEditor.svelte";
  import BuildResults from "./components/BuildResults.svelte";
  import FirmwareResults from "./components/FirmwareResults.svelte";
  import UploadDialog from "./components/UploadDialog.svelte";
  import UploadResults from "./components/UploadResults.svelte";

  // Layout constraints.

  const MIN_SIDEBAR_WIDTH = 160;
  const MAX_SIDEBAR_WIDTH = 480;
  const MIN_DIAGNOSTICS_HEIGHT = 100;
  const MAX_DIAGNOSTICS_HEIGHT = 400;

  // Workspace state.

  let activeProject = $state<ProjectInfo | null>(null);
  let projectBusy = $state(false);
  let projectError = $state("");

  // Document state.

  let documents = $state<EditorDocument[]>([]);
  let activeKind = $state<DocumentKind>("source");

  let activeDocument = $derived(
          documents.find(item => item.kind === activeKind)
  );

  let sourceDocument = $derived(
          documents.find(item => item.kind === "source")
  );

  let hardwareDocument = $derived(
          documents.find(item => item.kind === "hardware")
  );

  let isModified = $derived(
          documents.some(isDocumentModified)
  );

  let activeModified = $derived(
          activeDocument
                  ? isDocumentModified(activeDocument)
                  : false
  );

  let modifiedFilenames = $derived(
          documents
                  .filter(isDocumentModified)
                  .map(item => item.filename)
                  .join(", ")
  );

  // Compiler state.

  let errors = $state<string[]>([]);
  let success = $state(false);

  let validating = $state(false);
  let generating = $state(false);
  let building = $state(false);
  let uploading = $state(false);

  let validatedSource = $state<string | null>(null);
  let validatedHardware = $state<string | null>(null);

  let hasValidated = $derived(
          validatedSource !== null &&
          validatedHardware !== null
  );

  let isValidationCurrent = $derived(
          hasValidated &&
          sourceDocument?.content === validatedSource &&
          hardwareDocument?.content === validatedHardware
  );

  let needsValidation = $derived(
          hasValidated && !isValidationCurrent
  );

  let compilationResult =
          $state<CompilationResult | null>(null);

  let firmwareResult =
          $state<FirmwareBuildResult | null>(null);

  let uploadResult =
          $state<FirmwareUploadResult | null>(null);

  let uploadTarget = $state("");

  // Capture the precise editor contents used for
  // device discovery and the subsequent upload.

  interface UploadSnapshot {
    projectRoot: string;
    source: string;
    hardware: string;
  }

  let uploadSnapshot =
          $state<UploadSnapshot | null>(null);

  // Layout state.

  let diagnosticsHeight = $state(160);
  let sidebarWidth = $state(240);

  let explorerVisible = $state(true);
  let diagnosticsVisible = $state(true);

  // Dialog state.

  let aboutVisible = $state(false);
  let newProjectVisible = $state(false);
  let unsavedDialogVisible = $state(false);
  let hardwareEditorVisible = $state(false);
  let buildResultsVisible = $state(false);
  let firmwareResultsVisible = $state(false);
  let uploadDialogVisible = $state(false);
  let uploadResultsVisible = $state(false);

  let pendingAction:
          (() => void | Promise<void>) | null = null;

  // Prevent overlapping workspace operations.

  let busy = $derived(
          projectBusy ||
          validating ||
          generating ||
          building ||
          uploading ||
          newProjectVisible ||
          unsavedDialogVisible ||
          hardwareEditorVisible ||
          buildResultsVisible ||
          firmwareResultsVisible ||
          uploadDialogVisible ||
          uploadResultsVisible ||
          aboutVisible
  );

  // Document selection.

  function selectDocument(kind: DocumentKind) {
    if (busy) return;

    if (documents.some(item => item.kind === kind)) {
      activeKind = kind;
    }
  }

  // Unsaved changes protection.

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

    const saved = await saveAllDocuments();

    if (!saved) {
      pendingAction = null;
      return;
    }

    await continuePendingAction();
  }

  // Workspace helpers.

  function resetValidation() {
    errors = [];
    success = false;

    validatedSource = null;
    validatedHardware = null;

    compilationResult = null;
    buildResultsVisible = false;

    firmwareResult = null;
    firmwareResultsVisible = false;

    uploadResult = null;
    uploadResultsVisible = false;

    uploadDialogVisible = false;
    uploadSnapshot = null;
    uploadTarget = "";
  }

  function applyProject(
          info: ProjectInfo,
          source: string,
          hardware: string
  ) {
    activeProject = info;

    documents = [
      createDocument(
              "source",
              info.entryPointPath,
              source
      ),
      createDocument(
              "hardware",
              info.hardwareConfigPath,
              hardware
      )
    ];

    activeKind = "source";

    resetValidation();
  }

  function reportProjectError(error: unknown) {
    projectError = error instanceof Error
            ? error.message
            : String(error);

    console.error(error);
  }

  async function runProjectOperation(
          operation: () => Promise<void>
  ): Promise<boolean> {
    projectBusy = true;
    projectError = "";

    try {
      await operation();
      return true;
    } catch (error) {
      reportProjectError(error);
      return false;
    } finally {
      projectBusy = false;
    }
  }

  // Project creation.

  function showNewProject() {
    withUnsavedProtection(() => {
      newProjectVisible = true;
    });
  }

  async function createNewProject(name: string) {
    if (
            projectBusy ||
            validating ||
            generating ||
            building ||
            uploading
    ) {
      return;
    }

    newProjectVisible = false;

    await runProjectOperation(async () => {
      const parent = await selectProjectParent();

      if (!parent) return;

      const document = await createProjectDocument(
              parent,
              name
      );

      applyProject(
              document.info,
              document.source,
              document.hardware
      );
    });
  }

  // Project opening.

  function openExistingProject() {
    withUnsavedProtection(openProjectInternal);
  }

  async function openProjectInternal() {
    if (busy) return;

    await runProjectOperation(async () => {
      const root = await selectProjectDirectory();

      if (!root) return;

      const document = await openProjectDocument(root);

      applyProject(
              document.info,
              document.source,
              document.hardware
      );
    });
  }

  // Document saving.

  async function saveDocument(
          document: EditorDocument
  ): Promise<void> {
    if (!isDocumentModified(document)) return;

    const content = document.content;

    switch (document.kind) {
      case "source":
        await saveSource(content);
        break;

      case "hardware":
        await saveHardware(content);
        break;
    }

    document.baseline = content;
  }

  async function saveDocuments(
          targets: EditorDocument[]
  ): Promise<boolean> {
    if (!activeProject || busy) return false;

    return runProjectOperation(async () => {
      for (const document of targets) {
        await saveDocument(document);
      }
    });
  }

  async function saveCurrentDocument(): Promise<boolean> {
    if (!activeDocument) return false;

    return saveDocuments([activeDocument]);
  }

  async function saveAllDocuments(): Promise<boolean> {
    return saveDocuments(documents);
  }

  // Project closing.

  function closeCurrentProject() {
    if (!activeProject) return;

    withUnsavedProtection(closeProjectInternal);
  }

  async function closeProjectInternal() {
    if (!activeProject || busy) return;

    await runProjectOperation(async () => {
      await closeProject();

      activeProject = null;
      documents = [];
      activeKind = "source";

      resetValidation();
    });
  }

  // Application lifecycle.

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
      // Never interrupt an active firmware upload
      // through an ordinary window-close request.

      if (uploading || building) {
        return;
      }

      if (aboutVisible) {
        aboutVisible = false;
      }

      if (buildResultsVisible) {
        closeBuildResults();
      }

      if (firmwareResultsVisible) {
        closeFirmwareResults();
      }

      if (uploadDialogVisible) {
        closeUploadDialog();
      }

      if (uploadResultsVisible) {
        closeUploadResults();
      }

      exitApplication();
    });

    return unsubscribe;
  });

  // Graphical hardware configuration.

  function showHardwareEditor() {
    if (
            busy ||
            !activeProject ||
            !sourceDocument ||
            !hardwareDocument
    ) {
      return;
    }

    activeKind = "hardware";
    hardwareEditorVisible = true;
  }

  function closeHardwareEditor() {
    hardwareEditorVisible = false;
  }

  function applyHardwareConfiguration(yaml: string) {
    if (!hardwareDocument) return;

    hardwareDocument.content = yaml;

    activeKind = "hardware";
    hardwareEditorVisible = false;
  }

  // Compiler helpers.

  function reportCompilerError(error: unknown) {
    success = false;

    errors = [
      error instanceof CompilerServiceError
              ? error.message
              : "An unexpected application error occurred."
    ];

    console.error(error);
  }

  function recordValidation(
          source: string,
          hardware: string,
          valid: boolean,
          diagnostics: string[]
  ) {
    validatedSource = source;
    validatedHardware = hardware;

    success = valid;
    errors = diagnostics;
  }

  // Project validation.

  async function validateSource() {
    if (
            !activeProject ||
            !sourceDocument ||
            !hardwareDocument ||
            busy
    ) {
      return;
    }

    validating = true;

    const submittedSource = sourceDocument.content;
    const submittedHardware = hardwareDocument.content;

    try {
      const result = await validateProject(
              submittedSource,
              submittedHardware
      );

      recordValidation(
              submittedSource,
              submittedHardware,
              result.success,
              result.errors ?? []
      );
    } catch (error) {
      reportCompilerError(error);

      validatedSource = submittedSource;
      validatedHardware = submittedHardware;
    } finally {
      validating = false;
    }
  }

  // Arduino code generation.

  async function generateArduinoCode() {
    if (
            !activeProject ||
            !sourceDocument ||
            !hardwareDocument ||
            busy
    ) {
      return;
    }

    generating = true;
    projectError = "";
    compilationResult = null;

    const submittedSource = sourceDocument.content;
    const submittedHardware = hardwareDocument.content;

    try {
      const result = await generateProject(
              submittedSource,
              submittedHardware
      );

      recordValidation(
              submittedSource,
              submittedHardware,
              result.success,
              result.errors ?? []
      );

      compilationResult = result;

      if (result.success) {
        buildResultsVisible = true;
      } else {
        diagnosticsVisible = true;
      }
    } catch (error) {
      reportCompilerError(error);

      validatedSource = submittedSource;
      validatedHardware = submittedHardware;
      diagnosticsVisible = true;
    } finally {
      generating = false;
    }
  }

  function closeBuildResults() {
    buildResultsVisible = false;
    compilationResult = null;
  }

  // Firmware compilation.

  async function buildFirmware() {
    if (
            busy ||
            !activeProject ||
            !sourceDocument ||
            !hardwareDocument
    ) {
      return;
    }

    building = true;
    projectError = "";
    firmwareResult = null;

    const submittedSource = sourceDocument.content;
    const submittedHardware = hardwareDocument.content;

    try {
      firmwareResult = await buildProject(
              submittedSource,
              submittedHardware
      );

      firmwareResultsVisible = true;
    } catch (error) {
      reportProjectError(error);
    } finally {
      building = false;
    }
  }

  function closeFirmwareResults() {
    firmwareResultsVisible = false;
    firmwareResult = null;
  }

  // Firmware device selection.

  function showUploadDialog() {
    if (
            busy ||
            !activeProject ||
            !sourceDocument ||
            !hardwareDocument
    ) {
      return;
    }

    projectError = "";
    uploadResult = null;

    uploadSnapshot = {
      projectRoot: activeProject.root,
      source: sourceDocument.content,
      hardware: hardwareDocument.content
    };

    uploadDialogVisible = true;
  }

  function closeUploadDialog() {
    uploadDialogVisible = false;
    uploadSnapshot = null;
  }

  // Firmware uploading.

  async function uploadFirmware(
          device: FirmwareDevice,
          expectedFQBN: string
  ) {
    if (
            uploading ||
            building ||
            projectBusy ||
            !uploadDialogVisible ||
            !uploadSnapshot ||
            !activeProject ||
            !sourceDocument ||
            !hardwareDocument
    ) {
      return;
    }

    if (!device.compatible || !expectedFQBN) {
      return;
    }

    const snapshot = {
      ...uploadSnapshot
    };

    // Do not upload if the workspace has changed
    // since selecting the target device.

    if (
            activeProject.root !== snapshot.projectRoot ||
            sourceDocument.content !== snapshot.source ||
            hardwareDocument.content !== snapshot.hardware
    ) {
      closeUploadDialog();

      reportProjectError(
              "Project contents changed. Select the device again."
      );

      return;
    }

    // Set the operation state before closing the
    // device dialog, keeping the workspace locked.

    uploading = true;
    uploadTarget = device.address;

    uploadDialogVisible = false;
    uploadSnapshot = null;

    uploadResult = null;
    projectError = "";

    try {
      uploadResult = await uploadProject(
              snapshot.source,
              snapshot.hardware,
              device.address,
              device.hardwareId,
              expectedFQBN
      );

      uploadResultsVisible = true;
    } catch (error) {
      reportProjectError(error);
    } finally {
      uploading = false;
      uploadTarget = "";
    }
  }

  function closeUploadResults() {
    uploadResultsVisible = false;
    uploadResult = null;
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

  // About dialog.

  function showAbout() {
    if (busy) return;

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
                  !activeModified ||
                  busy,
          shortcut: "Ctrl+S"
        },
        {
          label: "Save All",
          action: saveAllDocuments,
          disabled:
                  !activeProject ||
                  !isModified ||
                  busy,
          shortcut: "Ctrl+Shift+S"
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
      label: "Hardware",
      items: [
        {
          label: "Configure Hardware...",
          action: showHardwareEditor,
          disabled: !activeProject || busy,
          shortcut: "Ctrl+H"
        }
      ]
    },
    {
      label: "Build",
      items: [
        {
          label: "Validate Project",
          action: validateSource,
          disabled: !activeProject || busy,
          shortcut: "F7"
        },
        {
          label: "Generate Arduino Code",
          action: generateArduinoCode,
          disabled: !activeProject || busy,
          shortcut: "F8"
        },
        {
          label: "Build Firmware",
          action: buildFirmware,
          disabled: !activeProject || busy,
          shortcut: "F9"
        },
        {
          label: "Upload Firmware...",
          action: showUploadDialog,
          disabled: !activeProject || busy,
          shortcut: "F10"
        }
      ]
    },
    {
      label: "Help",
      items: [
        {
          label: "About ControlForge",
          action: showAbout,
          disabled: busy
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
      key: "s",
      mod: true,
      shift: true,
      action: saveAllDocuments
    },
    {
      key: "h",
      mod: true,
      action: showHardwareEditor
    },
    {
      key: "F7",
      action: validateSource
    },
    {
      key: "F8",
      action: generateArduinoCode
    },
    {
      key: "F9",
      action: buildFirmware
    },
    {
      key: "F10",
      action: showUploadDialog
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
    }
  ];

  function handleGlobalKey(event: KeyboardEvent) {
    if (
            busy ||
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
          modified={activeModified}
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

  {#if generating}
    <div class="operation-status" role="status">
      <span class="spinner"></span>

      Generating Arduino code and pinout report...
    </div>
  {/if}

  {#if building}
    <div class="operation-status" role="status">
      <span class="spinner"></span>

      Compiling firmware with Arduino CLI...
    </div>
  {/if}

  {#if uploading}
    <div class="operation-status" role="status">
      <span class="spinner"></span>

      <div class="operation-details">
        <strong>
          Building and uploading firmware...
        </strong>

        <span>
          Target: {uploadTarget}.
          Do not disconnect the Arduino.
        </span>
      </div>
    </div>
  {/if}

  <div class="workspace">
    {#if explorerVisible}
      <Sidebar
              width={sidebarWidth}
              project={activeProject}
              documents={documents}
              active={activeKind}
              disabled={busy}
              onSelect={selectDocument}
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
                documents={documents}
                active={activeKind}
                disabled={busy}
                onSelect={selectDocument}
        />

        <div class="document-toolbar">
          <span>
            {activeKind === "hardware"
                    ? "Hardware configuration"
                    : "Structured Text program"}
          </span>

          <div class="document-actions">
            {#if activeKind === "hardware"}
              <button
                      onclick={showHardwareEditor}
                      disabled={busy}
              >
                Configure Hardware...
              </button>
            {/if}

            <button
                    onclick={generateArduinoCode}
                    disabled={busy}
                    title="Generate Arduino code (F8)"
            >
              {generating
                      ? "Generating..."
                      : "Generate Arduino Code"}
            </button>

            <button
                    onclick={buildFirmware}
                    disabled={busy}
                    title="Build firmware (F9)"
            >
              {building
                      ? "Building..."
                      : "Build Firmware"}
            </button>

            <button
                    class="upload-button"
                    onclick={showUploadDialog}
                    disabled={busy}
                    title="Upload firmware (F10)"
            >
              {uploading
                      ? "Uploading..."
                      : "Upload Firmware"}
            </button>
          </div>
        </div>

        {#if activeDocument}
          {#key activeDocument.kind}
            <Editor
                    bind:source={activeDocument.content}
                    language={documentLanguage(
                activeDocument.kind
              )}
                    readonly={
                projectBusy ||
                generating ||
                building ||
                uploading ||
                uploadDialogVisible
              }
            />
          {/key}
        {/if}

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
                validating={validating || generating}
                hasValidated={isValidationCurrent}
                height={diagnosticsHeight}
        />
      {/if}
    </main>
  </div>

  <StatusBar
          validating={validating || generating}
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
            filename={modifiedFilenames}
            onSave={saveAndContinue}
            onDiscard={continuePendingAction}
            onCancel={cancelPendingAction}
    />
  {/if}

  {#if hardwareEditorVisible && sourceDocument && hardwareDocument}
    <HardwareEditor
            source={sourceDocument.content}
            hardware={hardwareDocument.content}
            onApply={applyHardwareConfiguration}
            onClose={closeHardwareEditor}
    />
  {/if}

  {#if buildResultsVisible && compilationResult}
    <BuildResults
            result={compilationResult}
            onClose={closeBuildResults}
    />
  {/if}

  {#if firmwareResultsVisible && firmwareResult}
    <FirmwareResults
            result={firmwareResult}
            onClose={closeFirmwareResults}
    />
  {/if}

  {#if uploadDialogVisible && uploadSnapshot}
    <UploadDialog
            source={uploadSnapshot.source}
            hardware={uploadSnapshot.hardware}
            onUpload={uploadFirmware}
            onClose={closeUploadDialog}
    />
  {/if}

  {#if uploadResultsVisible && uploadResult}
    <UploadResults
            result={uploadResult}
            onClose={closeUploadResults}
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

  .project-error span {
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .project-error button {
    flex-shrink: 0;
  }

  .operation-status {
    display: flex;
    align-items: center;
    gap: var(--space-md);
    padding: var(--space-md);
    background: var(--bg-toolbar);
    border-bottom: 1px solid var(--border-color);
    color: var(--text-secondary);
    font-size: 13px;
  }

  .operation-details {
    display: flex;
    flex-direction: column;
    gap: var(--space-xs);
  }

  .operation-details span {
    font-size: 12px;
  }

  .spinner {
    width: 14px;
    height: 14px;
    flex-shrink: 0;
    box-sizing: border-box;
    border: 2px solid var(--border-color);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation: none;
    }
  }

  .document-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-shrink: 0;
    flex-wrap: wrap;
    gap: var(--space-md);
    padding: var(--space-sm);
    background: var(--bg-toolbar);
    border: 1px solid var(--border-color);
    border-radius: var(--radius-sm);
  }

  .document-toolbar span {
    font-size: 13px;
    color: var(--text-secondary);
  }

  .document-actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-sm);
  }

  .upload-button:not(:disabled) {
    background: var(--accent);
    color: white;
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

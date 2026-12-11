package main

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// DialogService provides native operating system dialogs.
type DialogService struct {
	app *application.App
}

// SelectProjectParent selects the parent directory
// where a new project will be created.
func (s *DialogService) SelectProjectParent() (string, error) {
	return s.selectDirectory("Select Project Location")
}

// SelectProjectDirectory selects an existing
// ControlForge project directory.
func (s *DialogService) SelectProjectDirectory() (string, error) {
	return s.selectDirectory("Open ControlForge Project")
}

// selectDirectory displays a native directory picker.
func (s *DialogService) selectDirectory(title string) (string, error) {
	if s.app == nil {
		return "", errors.New("application is not initialized")
	}

	return s.app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

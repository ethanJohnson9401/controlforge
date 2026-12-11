package main

import (
	"errors"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// LifecycleService coordinates application termination.
type LifecycleService struct {
	app            *application.App
	exitAuthorized atomic.Bool
}

// RequestExit authorizes termination after the frontend
// has resolved any unsaved documents.
func (s *LifecycleService) RequestExit() error {
	if s.app == nil {
		return errors.New("application is not initialized")
	}

	s.exitAuthorized.Store(true)

	go s.app.Quit()

	return nil
}

// canExit reports whether the frontend has authorized
// application termination.
func (s *LifecycleService) canExit() bool {
	return s.exitAuthorized.Load()
}

// notifyExitRequested asks the frontend to resolve
// unsaved documents before exiting.
func (s *LifecycleService) notifyExitRequested() {
	if s.app == nil {
		return
	}

	s.app.Event.Emit(
		"controlforge:exit-requested",
		true,
	)
}

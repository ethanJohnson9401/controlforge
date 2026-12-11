package main

import (
	"embed"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[string]("time")

	application.RegisterEvent[bool](
		"controlforge:exit-requested",
	)
}

func main() {
	// Initialize application services.
	dialogService := &DialogService{}
	lifecycleService := &LifecycleService{}
	projectService := &ProjectService{}

	// Share the active project service with the firmware
	// service so builds use the currently opened workspace.
	firmwareService := &FirmwareService{
		projects: projectService,
	}

	// Create the Wails application.
	app := application.New(application.Options{
		Name:        "ControlForge",
		Description: "Structured Text Development Environment",

		Services: []application.Service{
			application.NewService(&GreetService{}),
			application.NewService(&CompilerService{}),
			application.NewService(projectService),
			application.NewService(dialogService),
			application.NewService(lifecycleService),
			application.NewService(&HardwareService{}),
			application.NewService(firmwareService),
		},

		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},

		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},

		// Prevent application termination until the frontend
		// has resolved any unsaved document changes.
		ShouldQuit: func() bool {
			if lifecycleService.canExit() {
				return true
			}

			lifecycleService.notifyExitRequested()

			return false
		},
	})

	// Connect services that require the application instance.
	dialogService.app = app
	lifecycleService.app = app

	// Create the main application window.
	window := app.Window.NewWithOptions(
		application.WebviewWindowOptions{
			Title:  "ControlForge",
			Width:  1280,
			Height: 800,

			Mac: application.MacWindow{
				InvisibleTitleBarHeight: 50,
				Backdrop:                application.MacBackdropTranslucent,
				TitleBar:                application.MacTitleBarHiddenInset,
			},

			BackgroundColour: application.NewRGB(6, 7, 15),
			URL:              "/",
		},
	)

	// Intercept native window-close requests to protect
	// unsaved Structured Text and hardware documents.
	window.RegisterHook(
		events.Common.WindowClosing,
		func(event *application.WindowEvent) {
			if lifecycleService.canExit() {
				return
			}

			event.Cancel()
			lifecycleService.notifyExitRequested()
		},
	)

	// Existing application time event.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)

			app.Event.Emit("time", now)

			time.Sleep(time.Second)
		}
	}()

	// Start the application event loop.
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

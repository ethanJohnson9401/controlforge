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
	dialogService := &DialogService{}
	lifecycleService := &LifecycleService{}

	app := application.New(application.Options{
		Name:        "ControlForge",
		Description: "Structured Text Development Environment",

		Services: []application.Service{
			application.NewService(&GreetService{}),
			application.NewService(&CompilerService{}),
			application.NewService(&ProjectService{}),
			application.NewService(dialogService),
			application.NewService(lifecycleService),
			application.NewService(&HardwareService{}),
		},

		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},

		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},

		ShouldQuit: func() bool {
			if lifecycleService.canExit() {
				return true
			}

			lifecycleService.notifyExitRequested()

			return false
		},
	})

	dialogService.app = app
	lifecycleService.app = app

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

	go func() {
		for {
			now := time.Now().Format(time.RFC1123)

			app.Event.Emit("time", now)

			time.Sleep(time.Second)
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

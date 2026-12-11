package main

import (
	"embed"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[string]("time")
}

func main() {
	dialogService := &DialogService{}

	app := application.New(application.Options{
		Name:        "ControlForge",
		Description: "Structured Text Development Environment",

		Services: []application.Service{
			application.NewService(&GreetService{}),
			application.NewService(&CompilerService{}),
			application.NewService(&ProjectService{}),
			application.NewService(dialogService),
		},

		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},

		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Provide the dialog service with the initialized application.
	dialogService.app = app

	app.Window.NewWithOptions(application.WebviewWindowOptions{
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
	})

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

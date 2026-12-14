package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	projects := &ProjectService{
		defaultDirectory: filepath.Join(home, "Documents", "Forester"),
		recent:           recentProjects{path: filepath.Join(config, "Forester", "recent.json")},
	}

	app := application.New(application.Options{
		Name:        "Forester",
		Description: "Приложение для создателей миров",
		Services: []application.Service{
			application.NewService(projects),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	projects.window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Forester",
		Width:            900,
		Height:           640,
		MinWidth:         420,
		MinHeight:        420,
		StartState:       application.WindowStateMaximised,
		BackgroundColour: application.NewRGB(18, 25, 20),
		URL:              "/",
		Windows:          application.WindowsWindow{Theme: application.Dark},
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

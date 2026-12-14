package desktop

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func Run(assets fs.FS) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	projects := newProjectService(filepath.Join(home, "Documents", "Forester"), filepath.Join(config, "Forester", "recent.json"))

	app := application.New(application.Options{
		Name:        "Forester",
		Description: "Приложение для создателей миров",
		ShouldQuit:  projects.canQuit,
		Services: []application.Service{
			application.NewService(projects),
			application.NewService(&FontService{}),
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
	projects.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !projects.canQuit() {
			event.Cancel()
		}
	})

	return app.Run()
}

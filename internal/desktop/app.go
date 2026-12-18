package desktop

import (
	"io/fs"
	"os"
	"path/filepath"

	"changeme/internal/i18n"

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
	configDirectory := filepath.Join(config, "Forester")
	userSettings := newUserSettingsService(filepath.Join(configDirectory, "settings.json"))
	projects := newProjectService(filepath.Join(home, "Documents", "Forester"), filepath.Join(configDirectory, "recent.json"))

	app := application.New(application.Options{
		Name:        "Forester",
		Description: i18n.Text("native_app_description"),
		ShouldQuit:  projects.canQuit,
		Services: []application.Service{
			application.NewService(projects),
			application.NewService(&FontService{}),
			application.NewService(userSettings),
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
		Frameless:        true,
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

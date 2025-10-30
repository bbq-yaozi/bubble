package wails

import (
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"
	"go.uber.org/dig"
)

var defaultApplicationOpts = &application.Options{
	Name:        "Bubble",
	Description: "A demo of using raw HTML & CSS",
	Services:    []application.Service{},
	Assets:      application.AssetOptions{},
	Mac: application.MacOptions{
		ApplicationShouldTerminateAfterLastWindowClosed: true,
	},
}

type App struct {
	*application.App
}

type AppParams struct {
	dig.In

	FrontFs  fs.FS                 `name:"web"`
	Opts     *application.Options  `optional:"true"`
	Services []application.Service `group:"service"`
}

func NewApplication(params AppParams) *App {
	if params.Opts == nil {
		params.Opts = defaultApplicationOpts
	}

	// Set the asset handler to use our embedded front-end files
	params.Opts.Assets.Handler = application.AssetFileServerFS(params.FrontFs)

	// Create the application
	app := application.New(*params.Opts)

	// Register any services
	for _, service := range params.Services {
		app.RegisterService(service)
	}
	return &App{
		app,
	}
}

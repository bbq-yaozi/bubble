package wails

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"go.uber.org/dig"
)

var DefaultWindowOpts = &application.WebviewWindowOptions{
	Title: "Bubble",
	Mac: application.MacWindow{
		InvisibleTitleBarHeight: 50,
		Backdrop:                application.MacBackdropTranslucent,
		TitleBar:                application.MacTitleBarHiddenInset,
	},
	BackgroundColour: application.NewRGB(27, 38, 54),
	URL:              "/",
}

type Window struct {
	*application.WebviewWindow
}

type WinParams struct {
	dig.In

	App  *App
	Opts *application.WebviewWindowOptions `optional:"true"`
}

func NewWindow(params WinParams) *Window {
	if params.Opts == nil {
		params.Opts = DefaultWindowOpts
	}

	// Create the window
	win := params.App.Window.NewWithOptions(*params.Opts)
	return &Window{
		win,
	}
}

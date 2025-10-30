package wails

import (
	"io"
	"io/fs"

	"github.com/pkg/errors"
	"github.com/wailsapp/wails/v3/pkg/application"
	"go.uber.org/dig"
)

type Systray struct {
	*application.SystemTray
}

type SystrayParams struct {
	dig.In

	Icons fs.FS `name:"icons"`
	App   *App
}

func NewSystray(params SystrayParams) *Systray {
	systray := params.App.SystemTray.New()

	if params.Icons != nil {
		iconFile, err := params.Icons.Open("appicon.png")
		if err != nil {
			panic(err)
		}

		data, err := io.ReadAll(iconFile)
		if err != nil {
			panic(errors.Wrap(err, "failed to read icon"))
		}
		systray.SetIcon(data)
	}

	systray.SetTooltip("Bubble")
	return &Systray{
		systray,
	}
}

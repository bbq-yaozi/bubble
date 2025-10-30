package wails

import (
	"github.com/bbq-yaozi/bubble/pkg/ioc"
	"go.uber.org/dig"
)

type Wails struct {
	dig.In

	App     *App
	Win     *Window
	Systray *Systray
}

func (a *Wails) Run() error {
	return a.App.Run()
}

var Providers = []ioc.Provider{
	ioc.Func(NewApplication),
	ioc.Func(NewWindow),
	ioc.Func(NewSystray),
}

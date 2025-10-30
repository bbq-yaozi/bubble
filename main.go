package main

import (
	"github.com/bbq-yaozi/bubble/assets"
	"github.com/bbq-yaozi/bubble/internal/service"
	"github.com/bbq-yaozi/bubble/pkg/ioc"
	"github.com/bbq-yaozi/bubble/pkg/wails"
)

func main() {
	var Ioc = ioc.New()

	Ioc.ProvideAll(assets.Providers...)
	Ioc.ProvideAll(wails.Providers...)
	Ioc.ProvideAll(service.Providers...)

	Ioc.Invoke(func(w wails.Wails) error {
		return w.Run()
	})
}

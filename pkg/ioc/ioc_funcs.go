package ioc

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"go.uber.org/dig"
)

type Provider struct {
	Fn   interface{}
	Opts []dig.ProvideOption
}

func Value[T any](value T) Provider {
	return Provider{
		Fn: func() T {
			return value
		},
		Opts: nil,
	}
}

func Named[T any](value T, name string) Provider {
	return Provider{
		Fn: func() T {
			return value
		},
		Opts: []dig.ProvideOption{
			dig.Name(name),
		},
	}
}

func Func(fn interface{}, options ...dig.ProvideOption) Provider {
	return Provider{
		Fn:   fn,
		Opts: options,
	}
}

func Service[T any](_ *T) Provider {
	return Provider{
		Fn: func(service *T) application.Service {
			return application.NewService(service)
		},
		Opts: []dig.ProvideOption{
			dig.Group("service"),
		},
	}
}

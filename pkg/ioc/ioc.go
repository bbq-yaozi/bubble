package ioc

import (
	"os"

	"github.com/pkg/errors"
	"go.uber.org/dig"
)

type Container struct {
	container *dig.Container
}

func New() *Container {
	return &Container{
		container: dig.New(),
	}
}

func (c *Container) Provide(provider Provider) {
	if err := c.container.Provide(provider.Fn, provider.Opts...); err != nil {
		panic(errors.Wrap(err, "failed to provide function"))
	}
}

func (c *Container) ProvideAll(providers ...Provider) {
	for _, provider := range providers {
		c.Provide(provider)
	}
}

func (c *Container) Invoke(function interface{}, opts ...dig.InvokeOption) {
	err := c.container.Invoke(function, opts...)
	if err != nil {
		panic(errors.Wrap(err, "failed to invoke function"))
	}
}
func (c *Container) Scope(name string, opts ...dig.ScopeOption) *dig.Scope {
	return c.container.Scope(name, opts...)
}

func (c *Container) Decorate(decorator interface{}, opts ...dig.DecorateOption) {
	err := c.container.Decorate(decorator, opts...)
	if err != nil {
		panic(errors.Wrap(err, "failed to decorate function"))
	}
}

func (c *Container) Visualize() {
	err := dig.Visualize(c.container, os.Stdout)
	if err != nil {
		panic(errors.Wrap(err, "failed to visualize ioc"))
	}
}

func (c *Container) String() string {
	return c.container.String()
}

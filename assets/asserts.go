package assets

import (
	"embed"
	"io/fs"

	"github.com/bbq-yaozi/bubble/pkg/ioc"
	"github.com/pkg/errors"
	"go.uber.org/dig"
)

//go:embed all:*
var embeddedFS embed.FS

var Providers = []ioc.Provider{
	subDir("web"),
	subDir("icons"),
}

func subDir(name string) ioc.Provider {
	return ioc.Provider{
		Fn: func() fs.FS {
			subFs, err := fs.Sub(embeddedFS, name)
			if err != nil {
				panic(errors.Wrapf(err, "failed to create sub fs for %s", name))
			}
			return subFs
		},
		Opts: []dig.ProvideOption{
			dig.Name(name),
		},
	}
}

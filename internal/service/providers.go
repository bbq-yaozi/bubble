package service

import "github.com/bbq-yaozi/bubble/pkg/ioc"

var Providers = []ioc.Provider{
	ioc.Func(NewGreetService),

	ioc.Service(&GreetService{}),
}

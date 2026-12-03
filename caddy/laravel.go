package caddy

import (
	"fmt"
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"

	laravel "go.laravel.com"
)

type OptionsFactory func() laravel.Options

type Laravel struct {
	app *laravel.App
}

var (
	optionsFactory OptionsFactory
	_              caddy.Module                = (*Laravel)(nil)
	_              caddy.Provisioner           = (*Laravel)(nil)
	_              caddy.CleanerUpper          = (*Laravel)(nil)
	_              caddyhttp.MiddlewareHandler = (*Laravel)(nil)
)

func SetOptionsFactory(factory OptionsFactory) {
	optionsFactory = factory
}

func GetOptions() laravel.Options {
	return optionsFactory()
}

func init() {
	caddy.RegisterModule(Laravel{})
}

func (Laravel) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID: "http.handlers.laravel",
		New: func() caddy.Module {
			return &Laravel{}
		},
	}
}

func (l *Laravel) Provision(ctx caddy.Context) error {
	options := GetOptions()
	options.Logger = ctx.Slogger()

	app, err := laravel.New(options)
	if err != nil {
		return fmt.Errorf("unable to provision handler: %w", err)
	}

	l.app = app

	return nil
}

func (l *Laravel) Cleanup() error {
	if l.app != nil {
		err := l.app.Close()
		if err != nil {
			return fmt.Errorf("unable to close handler: %w", err)
		}
	}

	return nil
}

func (l *Laravel) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
	next caddyhttp.Handler,
) error {
	l.app.ServeHTTP(w, r)

	return nil
}

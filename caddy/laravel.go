package caddy

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"

	laravel "go.laravel.com"

	"app/bootstrap"
)

func init() {
	caddy.RegisterModule(Laravel{})
}

type Laravel struct {
	app *laravel.App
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
	options := bootstrap.Options()
	options.Logger = ctx.Slogger()

	app, err := laravel.New(options)
	if err != nil {
		return err
	}

	l.app = app

	return nil
}

func (l *Laravel) Cleanup() error {
	if l.app != nil {
		return l.app.Close()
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

var (
	_ caddy.Module                = (*Laravel)(nil)
	_ caddy.Provisioner           = (*Laravel)(nil)
	_ caddy.CleanerUpper          = (*Laravel)(nil)
	_ caddyhttp.MiddlewareHandler = (*Laravel)(nil)
)

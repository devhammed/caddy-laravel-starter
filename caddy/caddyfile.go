package caddy

import (
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	httpcaddyfile.RegisterHandlerDirective("laravel", parseLaravel)

	httpcaddyfile.RegisterDirectiveOrder("laravel", httpcaddyfile.Before, "file_server")
}

func parseLaravel(
	h httpcaddyfile.Helper,
) (caddyhttp.MiddlewareHandler, error) {
	h.Next()

	if h.Next() {
		return nil, h.ArgErr()
	}

	return &Laravel{}, nil
}

package main

import (
	_ "time/tzdata"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"

	_ "github.com/caddyserver/caddy/v2/modules/standard"

	caddy "app/caddy"

	"app/bootstrap"
)

func main() {
	caddy.SetOptionsFactory(bootstrap.Options)

	caddycmd.Main()
}

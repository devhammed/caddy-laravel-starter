package main

import (
	_ "time/tzdata"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"
	caddylaravel "github.com/devhammed/caddy-laravel"

	_ "github.com/caddyserver/caddy/v2/modules/standard"

	"app/bootstrap"
)

func main() {
	caddylaravel.SetOptionsFactory(bootstrap.Options)

	caddycmd.Main()
}

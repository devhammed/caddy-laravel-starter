package main

import (
	caddy "app/caddy"

	"app/bootstrap"
)

func main() {
	caddy.Run(bootstrap.Options)
}

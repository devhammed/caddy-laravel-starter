package main

import (
	caddy "app/caddy"

	"app/bootstrap"
)

func main() {
	caddy.Main(bootstrap.Options)
}

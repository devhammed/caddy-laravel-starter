package caddy

import laravel "go.laravel.com"

var optionsFactory OptionsFactory

type OptionsFactory func() laravel.Options

func SetOptionsFactory(factory OptionsFactory) {
	optionsFactory = factory
}

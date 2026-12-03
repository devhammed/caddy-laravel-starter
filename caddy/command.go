package caddy

import (
	_ "time/tzdata"

	"os"

	"github.com/spf13/cobra"

	laravel "go.laravel.com"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"

	_ "github.com/caddyserver/caddy/v2/modules/standard"
)

var optionsFactory OptionsFactory

type OptionsFactory func() laravel.Options

func init() {
	caddycmd.RegisterCommand(caddycmd.Command{
		Name:  "laravel",
		Usage: "[command] [arguments...]",
		Short: "Run Laravel Go console commands",
		CobraFunc: func(cmd *cobra.Command) {
			cmd.DisableFlagParsing = true

			cmd.Args = cobra.ArbitraryArgs

			cmd.Run = func(cmd *cobra.Command, args []string) {
				if len(args) == 0 {
					args = []string{"list"}
				}

				originalArgs := os.Args
				defer func() {
					os.Args = originalArgs
				}()

				os.Args = append([]string{originalArgs[0]}, args...)

				laravel.Run(optionsFactory())
			}
		},
	})
}

func SetOptionsFactory(factory OptionsFactory) {
	optionsFactory = factory
}

func Run(factory OptionsFactory) {
	SetOptionsFactory(factory)

	caddycmd.Main()
}

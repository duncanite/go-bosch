// homeconnect finds BSH Home Connect appliances on the LAN and speaks to
// one; the command is internal/cli.
package main

import (
	"context"
	"os"

	"github.com/mycophonic/primordium/app"
	"github.com/mycophonic/primordium/app/shutdown"
	"go.farcloser.world/xhttp"

	"github.com/duncanite/go-bosch/internal/cli"
)

func main() {
	// The process's transport is what the account's client goes through.
	// The strictest Home Connect's servers take: a key exchange on a curve
	// alone, and the keys a public authority issues.
	posture := xhttp.Config{TLS: xhttp.Classical, Certificates: xhttp.AnyKeys}

	app.Main(&app.Options{Name: "homeconnect", HTTP: posture}, func(ctx context.Context) error {
		env := cli.Environment{Args: os.Args[1:], In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv}

		if code := cli.Run(ctx, env); code != cli.ExitOK {
			return shutdown.ExitError(code)
		}

		return nil
	})
}

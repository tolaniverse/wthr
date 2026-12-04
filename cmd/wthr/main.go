// Command wthr shows the weather in your terminal.
package main

import (
	"context"
	"os"

	"charm.land/fang/v2"

	"github.com/tolaniverse/wthr/internal/cli"
)

// Set by goreleaser via -ldflags.
var (
	version = "dev"
	commit  = ""
)

func main() {
	if err := fang.Execute(
		context.Background(),
		cli.NewRoot(version),
		fang.WithVersion(version),
		fang.WithCommit(commit),
		fang.WithNotifySignal(os.Interrupt),
	); err != nil {
		os.Exit(1)
	}
}

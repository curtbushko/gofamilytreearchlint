// Command gofamilytreearchlint checks disk resource boundaries in a Go repository.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return familytree.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
}

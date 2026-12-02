// Command gofamilytreearchlint wires the provisional familytree runner.
package main

import (
	"context"
	"os"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree"
)

func main() {
	os.Exit(familytree.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

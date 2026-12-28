// Standalone Flenoq command-line client.
package main

import (
	"github.com/Flenoq/flenoq-cli/internal/app"
	"os"
)

func main() { os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

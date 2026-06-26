package main

import (
	"os"

	"github.com/mariaclaramonteirop/versiona-go/internal/cli"
)

func main() {
	app := cli.New(os.Stdout, os.Stderr)
	os.Exit(app.Run(os.Args[1:]))
}

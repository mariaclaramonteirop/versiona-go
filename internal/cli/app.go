package cli

import (
	"fmt"
	"io"

	"github.com/mariaclaramonteirop/versiona-go/internal/commands"
)

const version = "0.1.0-dev"

type App struct {
	out io.Writer
	err io.Writer
}

func New(out, err io.Writer) App {
	return App{
		out: out,
		err: err,
	}
}

func (a App) Run(args []string) int {
	if len(args) == 0 {
		commands.Help(a.out)
		return 0
	}

	command := args[0]

	switch command {
	case "help", "-h", "--help":
		commands.Help(a.out)
		return 0
	case "--version":
		fmt.Fprintf(a.out, "versiona %s\n", version)
		return 0
	case "init", "add", "commit", "log", "status", "checkout":
		fmt.Fprintf(a.err, "Erro: comando %q ainda nao implementado.\n", command)
		return 1
	default:
		fmt.Fprintf(a.err, "Erro: comando desconhecido %q.\n\n", command)
		commands.Help(a.err)
		return 1
	}
}

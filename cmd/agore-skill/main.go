// Command agore-skill is the single binary entry point.
package main

import (
	"context"
	"io"
	"os"

	"github.com/charmbracelet/fang"

	"github.com/agore-dev/agore-skill/internal/cli"
)

// version is the CLI build version. Local builds keep the "dev" default;
// release builds inject the tag through -X main.version at link time.
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	app := cli.NewApp()
	app.Out = stdout
	app.Err = stderr
	command := cli.NewRootCmdWithApp(app)
	command.SetOut(stdout)
	command.SetErr(stderr)
	command.SetArgs(args)
	if err := fang.Execute(context.Background(), command, fang.WithoutCompletions(), fang.WithVersion(version)); err != nil {
		return 1
	}
	return 0
}

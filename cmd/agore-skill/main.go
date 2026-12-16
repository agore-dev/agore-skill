// Package main provides the CLI implementation.
package main

import (
	"context"
	"github.com/agore-dev/agore-skill/internal/cli"
	"github.com/charmbracelet/fang"
	"io"
	"os"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
func run(args []string, stdout, stderr io.Writer) int {
	cli.Version = version
	app := cli.NewApp()
	app.Out = stdout
	app.Err = stderr
	command := cli.NewRootCmd(app)
	command.SetOut(stdout)
	command.SetErr(stderr)
	command.SetArgs(args)
	if err := fang.Execute(context.Background(), command, fang.WithVersion(version), fang.WithoutCompletions(), fang.WithoutManpage()); err != nil {
		return 1
	}
	return 0
}

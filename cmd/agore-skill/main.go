// Package main provides the CLI implementation.
package main

import (
	"charm.land/lipgloss/v2"
	"context"
	"github.com/agore-dev/agore-skill/internal/cli"
	"github.com/charmbracelet/fang"
	"image/color"
	"io"
	"os"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func wantsNoColor(args []string) bool {
	if os.Getenv("NO_COLOR") != "" {
		return true
	}
	for _, arg := range args {
		if arg == "--no-color" || arg == "--no-color=true" {
			return true
		}
	}
	return false
}

func run(args []string, stdout, stderr io.Writer) int {
	app := cli.NewApp()
	app.Version = version
	app.Out = stdout
	app.Err = stderr
	command := cli.NewRootCmd(app)
	command.SetOut(stdout)
	command.SetErr(stderr)
	command.SetArgs(args)
	options := []fang.Option{fang.WithVersion(version), fang.WithoutCompletions(), fang.WithoutManpage()}
	if wantsNoColor(args) {
		var plain color.Color = lipgloss.NoColor{}
		options = append(options, fang.WithColorSchemeFunc(func(lipgloss.LightDarkFunc) fang.ColorScheme {
			return fang.ColorScheme{
				Base: plain, Title: plain, Description: plain, Codeblock: plain, Program: plain,
				DimmedArgument: plain, Comment: plain, Flag: plain, FlagDefault: plain, Command: plain,
				QuotedString: plain, Argument: plain, Help: plain, Dash: plain,
				ErrorHeader: [2]color.Color{plain, plain}, ErrorDetails: plain,
			}
		}))
	}
	if err := fang.Execute(context.Background(), command, options...); err != nil {
		return 1
	}
	return 0
}

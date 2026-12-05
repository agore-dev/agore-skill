package cli

import (
	"context"
	"fmt"
	"io"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/ui"
)

func newEvalCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:                "eval [args...]",
		Short:              "Run the separately distributed agore-eval engine",
		Args:               cobra.ArbitraryArgs,
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEval(cmd.Context(), app, args)
		},
	}
	return cmd
}

func runEval(ctx context.Context, app *App, args []string) error {
	path, err := app.lookPath("agore-eval")
	if err != nil || path == "" {
		_, writeErr := fmt.Fprintln(app.out(), ui.RenderEvalHint())
		return writeErr
	}
	run := app.RunCommand
	if run == nil {
		run = func(ctx context.Context, path string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
			cmd := exec.CommandContext(ctx, path, args...)
			cmd.Stdin = stdin
			cmd.Stdout = stdout
			cmd.Stderr = stderr
			return cmd.Run()
		}
	}
	if err := run(ctx, path, args, app.In, app.out(), app.errOut()); err != nil {
		return fmt.Errorf("agore-eval failed: %w", err)
	}
	return nil
}

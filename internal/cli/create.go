package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
)

var kebabNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CreateDefaults pre-populates the interactive create form.
type CreateDefaults struct {
	Name     string
	Template string
}

// CreateValues are the interactive create answers.
type CreateValues struct {
	Name     string
	What     string
	When     string
	Template string
}

type createOptions struct {
	Name        string
	Template    string
	Description string
	Dir         string
}

func newCreateCmd(app *App) *cobra.Command {
	opts := &createOptions{}
	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Scaffold a new Agent Skill",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				opts.Name = args[0]
			}
			return runCreate(cmd, app, opts)
		},
	}
	cmd.Flags().StringVarP(&opts.Template, "template", "t", "progressive", "scaffold template: progressive, minimal or scripted")
	cmd.Flags().StringVarP(&opts.Description, "description", "d", "", "skill description (required outside a TTY)")
	cmd.Flags().StringVar(&opts.Dir, "dir", "", "override the output parent directory")
	return cmd
}

func runCreate(cmd *cobra.Command, app *App, opts *createOptions) error {
	workdir, err := app.workdir()
	if err != nil {
		return err
	}
	configPath, err := app.configPath(cmd)
	if err != nil {
		return err
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	name := strings.TrimSpace(opts.Name)
	description := strings.TrimSpace(opts.Description)
	templateName := strings.TrimSpace(opts.Template)
	if templateName == "" {
		templateName = "progressive"
	}

	if (name == "" || description == "") && app.IsTTY {
		prompt := app.PromptCreate
		if prompt == nil {
			prompt = promptCreateHuh
		}
		values, err := prompt(CreateDefaults{Name: name, Template: templateName})
		if err != nil {
			return fmt.Errorf("create cancelled: %w", err)
		}
		name = strings.TrimSpace(values.Name)
		templateName = strings.TrimSpace(values.Template)
		if templateName == "" {
			templateName = "progressive"
		}
		if description == "" {
			description = composeDescription(values.What, values.When)
		}
	}
	if name == "" {
		return fmt.Errorf("skill name is required (pass it as an argument or use a TTY)")
	}
	if description == "" {
		return fmt.Errorf("--description is required outside a TTY")
	}
	if err := validateSkillName(name); err != nil {
		return err
	}

	rendered, err := skill.RenderTemplate(templateName, name, description)
	if err != nil {
		return err
	}

	parent := ""
	if opts.Dir != "" {
		parent = opts.Dir
		if !filepath.IsAbs(parent) {
			parent = filepath.Join(workdir, parent)
		}
	} else if usesSkillsGlob(cfg.Skill.Paths) {
		parent = filepath.Join(workdir, "skills")
	} else {
		parent = workdir
	}
	target := filepath.Join(parent, name)
	if info, err := os.Stat(target); err == nil {
		kind := "file"
		if info.IsDir() {
			kind = "directory"
		}
		return fmt.Errorf("target %s already exists as a %s; refusing to overwrite", target, kind)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect target %s: %w", target, err)
	}
	if err := skill.WriteTemplate(target, rendered); err != nil {
		return err
	}
	app.debug("created %s with template %s", target, templateName)
	rel, relErr := filepath.Rel(workdir, target)
	if relErr != nil {
		rel = target
	}
	if _, err := fmt.Fprintln(app.out(), ui.SuccessStyle.Render("✓ Created ")+ui.RelativeDisplay(rel)+ui.MutedStyle.Render(fmt.Sprintf(" (%s)", templateName))); err != nil {
		return err
	}
	for _, file := range rendered.Files {
		if _, err := fmt.Fprintln(app.out(), "  "+file.Path); err != nil {
			return err
		}
	}
	return nil
}

func validateSkillName(name string) error {
	if name == "" || len(name) > 64 || !kebabNameRe.MatchString(name) {
		return fmt.Errorf("skill name %q must be kebab-case (1-64 chars, e.g. demo-skill)", name)
	}
	return nil
}

func usesSkillsGlob(paths []string) bool {
	for _, path := range paths {
		cleaned := strings.TrimSuffix(filepath.ToSlash(strings.TrimSpace(path)), "/")
		if cleaned == "skills/*" || strings.HasPrefix(cleaned, "skills/*/") {
			return true
		}
	}
	return false
}

func composeDescription(what, when string) string {
	what = strings.TrimSpace(what)
	when = strings.TrimSpace(when)
	lower := strings.ToLower(when)
	if strings.HasPrefix(lower, "use when ") {
		when = strings.TrimSpace(when[len("use when "):])
	}
	if when == "" {
		return what
	}
	trigger := "Use when " + when
	if !strings.HasSuffix(trigger, ".") {
		trigger += "."
	}
	if what == "" {
		return trigger
	}
	what = strings.TrimSuffix(what, ".")
	return what + ". " + trigger
}

func promptCreateHuh(defaults CreateDefaults) (CreateValues, error) {
	values := CreateValues{
		Name:     defaults.Name,
		Template: defaults.Template,
	}
	if values.Template == "" {
		values.Template = "progressive"
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Skill Name").
				Description("kebab-case, for example demo-skill").
				Value(&values.Name).
				Validate(validateSkillName),
			huh.NewInput().
				Title("What does this skill do?").
				Value(&values.What),
			huh.NewInput().
				Title("When should the agent trigger this skill?").
				Value(&values.When).
				Validate(func(value string) error {
					if strings.TrimSpace(value) == "" {
						return fmt.Errorf("trigger conditions are required")
					}
					return nil
				}),
			huh.NewSelect[string]().
				Title("Template").
				Value(&values.Template).
				Options(
					huh.NewOption("progressive", "progressive"),
					huh.NewOption("scripted", "scripted"),
					huh.NewOption("minimal", "minimal"),
				),
		),
	).WithTheme(ui.FormTheme())
	if err := form.Run(); err != nil {
		return CreateValues{}, err
	}
	return values, nil
}

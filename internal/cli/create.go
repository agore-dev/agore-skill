package cli

import (
	"charm.land/huh/v2"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var kebabNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CreateDefaults is part of the public package API.
type CreateDefaults struct{ Name, Template string }
// CreateValues is part of the public package API.
type CreateValues struct{ Name, What, When, Template string }
type createOptions struct {
	Name, Template, Description, Dir string
}

func newCreateCmd(app *App) *cobra.Command {
	opts := &createOptions{}
	cmd := &cobra.Command{Use: "create [name]", Short: "Scaffold a new Agent Skill", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				opts.Name = args[0]
			}
			return runCreate(cmd, app, opts)
		}}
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
	name, description, templateName := strings.TrimSpace(opts.Name), strings.TrimSpace(opts.Description), strings.TrimSpace(opts.Template)
	if templateName == "" {
		templateName = "progressive"
	}
	if (name == "" || description == "") && app.IsTTY {
		values, err := app.PromptCreate(CreateDefaults{Name: name, Template: templateName})
		if err != nil {
			return fmt.Errorf("create cancelled: %w", err)
		}
		name, templateName = strings.TrimSpace(values.Name), strings.TrimSpace(values.Template)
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
	if _, err := fmt.Fprintln(app.Out, ui.Success("✓ Created ")+ui.RelativeDisplay(rel)+ui.Muted(fmt.Sprintf(" (%s)", templateName))); err != nil {
		return err
	}
	for _, file := range rendered.Files {
		if _, err := fmt.Fprintln(app.Out, "  "+file.Path); err != nil {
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
	for _, p := range paths {
		cleaned := strings.TrimSuffix(filepath.ToSlash(strings.TrimSpace(p)), "/")
		if cleaned == "skills/*" || strings.HasPrefix(cleaned, "skills/*/") {
			return true
		}
	}
	return false
}
func composeDescription(what, when string) string {
	what, when = strings.TrimSpace(what), strings.TrimSpace(when)
	if strings.HasPrefix(strings.ToLower(when), "use when ") {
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
	return strings.TrimSuffix(what, ".") + ". " + trigger
}
func promptCreateHuh(defaults CreateDefaults) (CreateValues, error) {
	values := CreateValues{Name: defaults.Name, Template: defaults.Template}
	if values.Template == "" {
		values.Template = "progressive"
	}
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Skill Name").Description("kebab-case, for example demo-skill").Value(&values.Name),
		huh.NewInput().Title("What does this skill do?").Value(&values.What),
		huh.NewInput().Title("When should the agent trigger this skill?").Value(&values.When),
		huh.NewSelect[string]().Title("Template").Value(&values.Template).Options(
			huh.NewOption("progressive", "progressive"), huh.NewOption("scripted", "scripted"), huh.NewOption("minimal", "minimal")),
	)).WithTheme(ui.FormTheme())
	if err := form.Run(); err != nil {
		return CreateValues{}, err
	}
	return values, nil
}

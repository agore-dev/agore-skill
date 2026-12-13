package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

type releaseOptions struct {
	Tag      string
	Skill    string
	Snapshot bool
	Clean    bool
}

func newReleaseCmd(app *App) *cobra.Command {
	opts := &releaseOptions{}
	cmd := &cobra.Command{
		Use:   "release",
		Short: "Lint, bundle and publish one skill release",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runRelease(cmd.Context(), cmd, app, opts)
		},
	}
	cmd.Flags().StringVar(&opts.Tag, "tag", "", "explicit release tag, for example diataxis/v1.2.0")
	cmd.Flags().StringVar(&opts.Skill, "skill", "", "skill to bundle with --snapshot")
	cmd.Flags().BoolVar(&opts.Snapshot, "snapshot", false, "local-only snapshot bundle (v0.0.0-snapshot, no git tag or GitHub release)")
	cmd.Flags().BoolVar(&opts.Clean, "clean", false, "remove dist/ before bundling")
	return cmd
}

func runRelease(ctx context.Context, cmd *cobra.Command, app *App, opts *releaseOptions) error {
	root, err := app.workdir()
	if err != nil {
		return err
	}
	configPath, err := app.configPath(cmd)
	if err != nil {
		return err
	}
	if !config.Exists(configPath) {
		return fmt.Errorf("%s not found; run agore-skill init before releasing", filepath.Base(configPath))
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	targets, err := workspace.Discover(root, cfg.Skill.Paths)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("no skills found under %s", root)
	}

	distDir := filepath.Join(root, "dist")
	if opts.Clean {
		if err := os.RemoveAll(distDir); err != nil {
			return fmt.Errorf("clean dist directory: %w", err)
		}
	}

	version := ""
	tag := ""
	target := workspace.Target{}
	if opts.Snapshot {
		version = "v0.0.0-snapshot"
		tag = version
		if opts.Skill != "" {
			selected, err := workspace.Select(root, cfg.Skill.Paths, []string{opts.Skill})
			if err != nil {
				return err
			}
			if len(selected) != 1 {
				return fmt.Errorf("--skill selected %d skills; exactly one is required", len(selected))
			}
			target = selected[0]
		} else if len(targets) == 1 {
			target = targets[0]
		} else {
			return fmt.Errorf("release --snapshot requires --skill in a workspace with %d skills", len(targets))
		}
	} else {
		tag = strings.TrimSpace(opts.Tag)
		if tag == "" && app.getenv("GITHUB_REF_TYPE") == "tag" {
			tag = strings.TrimSpace(app.getenv("GITHUB_REF_NAME"))
		}
		if tag == "" && opts.Skill != "" && app.usesDefaultDescribeTag() {
			candidate, tagErr := gitSkillTagPointsAt(root, opts.Skill)
			if tagErr == nil {
				tag = candidate
			}
		}
		if tag == "" {
			tag, err = app.describeTag(root)
			if err != nil {
				return err
			}
		}
		names := make([]string, 0, len(targets))
		for _, candidate := range targets {
			names = append(names, candidate.Name)
		}
		parsed, err := release.ParseReleaseTag(tag, names)
		if err != nil {
			return err
		}
		version = parsed.Version
		found := false
		for _, candidate := range targets {
			if candidate.Name == parsed.SkillName {
				target = candidate
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("tag %s targets skill %q which was not discovered", tag, parsed.SkillName)
		}
		clean, err := app.workingTreeClean(root)
		if err != nil {
			return err
		}
		if !clean {
			return fmt.Errorf("working tree is not clean; commit or stash changes before releasing %s", tag)
		}
	}

	repository := strings.TrimSpace(cfg.Project.Repository)
	if repository == "" {
		if remote, remoteErr := app.remoteURL(root); remoteErr == nil {
			repository = remote
		}
	}
	project := strings.TrimSpace(cfg.Project.Name)
	if project == "" {
		project = filepath.Base(root)
	}

	app.debug("bundling %s %s from %s", target.Name, version, target.Dir)
	bundle, err := release.BuildBundle(release.BuildOptions{
		Root:       root,
		SkillDir:   target.Dir,
		SkillName:  target.Name,
		RelPath:    target.RelPath,
		Version:    version,
		Tag:        tag,
		Snapshot:   opts.Snapshot,
		DistDir:    distDir,
		Exclude:    cfg.Skill.EffectiveExclude(),
		LintConfig: cfg.Skill.Lint,
		Repository: repository,
		Project:    project,
	})
	if err != nil {
		return err
	}

	if err := printBundle(app, bundle, version); err != nil {
		return err
	}

	if opts.Snapshot {
		return nil
	}

	if publisherEnabled(cfg, config.PublisherGitHub) {
		request := release.GitHubRequest{
			Repository: release.RepoSlug(repository, project),
			Tag:        tag,
			Title:      fmt.Sprintf("%s %s", target.Name, version),
			NotesFile:  bundle.ChangelogPath,
			Files:      []string{bundle.ZipPath, bundle.TarPath, bundle.ChecksumsPath, bundle.ChangelogPath},
		}
		if app.PublishGitHub != nil {
			err = app.PublishGitHub(ctx, request)
		} else {
			publisher := release.NewGitHubPublisher(app.getenv("GITHUB_TOKEN"), app.out(), app.errOut())
			err = publisher.Publish(ctx, request)
		}
		if err != nil {
			return err
		}
	}

	clawhubConfig, enabled := publisherConfig(cfg, config.PublisherClawhub)
	if !enabled {
		return nil
	}
	clawhubRequest := release.ClawhubRequest{
		ZipPath:       bundle.ZipPath,
		Version:       version,
		Slug:          clawhubConfig.Slug,
		ChangelogPath: bundle.ChangelogPath,
	}
	if app.PublishClawhub != nil {
		err = app.PublishClawhub(ctx, clawhubRequest)
	} else {
		publisher := release.NewClawhubPublisher(app.getenv("CLAWHUB_TOKEN"), app.out(), app.errOut())
		err = publisher.Publish(ctx, clawhubRequest)
	}
	if err != nil {
		return err
	}
	return printClawhub(app, target.Name, version)
}

func publisherEnabled(cfg config.Config, publisher string) bool {
	_, enabled := publisherConfig(cfg, publisher)
	return enabled
}

func publisherConfig(cfg config.Config, publisher string) (config.PublisherConfig, bool) {
	for _, candidate := range cfg.Skill.Release.Publishers {
		if candidate.Type == publisher {
			return candidate, true
		}
	}
	return config.PublisherConfig{}, false
}

func printBundle(app *App, bundle *release.Bundle, version string) error {
	if _, err := fmt.Fprintln(app.out(), ui.SuccessStyle.Render("✓ Bundled ")+bundle.SkillName+" "+version); err != nil {
		return err
	}
	for _, path := range []string{bundle.ZipPath, bundle.TarPath, bundle.ChecksumsPath, bundle.ChangelogPath} {
		if _, err := fmt.Fprintln(app.out(), "  "+path); err != nil {
			return err
		}
	}
	return nil
}

func printClawhub(app *App, skillName, version string) error {
	_, err := fmt.Fprintln(app.out(), ui.SuccessStyle.Render("✓ Published ")+skillName+" "+version+" to ClawHub")
	return err
}

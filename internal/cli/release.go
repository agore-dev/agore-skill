package cli

import (
	"context"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
	"path/filepath"
	"strings"
)

type releaseOptions struct {
	Tag, Skill      string
	Snapshot, Clean bool
}

func newReleaseCmd(app *App) *cobra.Command {
	opts := &releaseOptions{}
	cmd := &cobra.Command{Use: "release", Short: "Lint, bundle and publish one skill release", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return runRelease(cmd.Context(), cmd, app, opts) }}
	cmd.Flags().StringVar(&opts.Tag, "tag", "", "explicit release tag, for example diataxis/v1.2.0")
	cmd.Flags().StringVar(&opts.Skill, "skill", "", "skill to release; selects its tag on HEAD or disambiguates --snapshot")
	cmd.Flags().BoolVar(&opts.Snapshot, "snapshot", false, "local-only snapshot bundle (v0.0.0-snapshot, no git tag or upload)")
	cmd.Flags().BoolVar(&opts.Clean, "clean", false, "remove dist/ after the lint gate and before bundling")
	cmd.MarkFlagsMutuallyExclusive("tag", "snapshot")
	return cmd
}

func runRelease(ctx context.Context, cmd *cobra.Command, app *App, opts *releaseOptions) error {
	if opts.Snapshot && strings.TrimSpace(opts.Tag) != "" {
		return fmt.Errorf("--tag and --snapshot are mutually exclusive")
	}
	if !opts.Snapshot && strings.TrimSpace(opts.Tag) != "" && strings.TrimSpace(opts.Skill) != "" {
		return fmt.Errorf("--tag and --skill cannot be combined without --snapshot")
	}
	root, err := app.workdir()
	if err != nil {
		return err
	}
	configPath, err := app.configPath(cmd)
	if err != nil {
		return err
	}
	app.debug("loading config %s", configPath)
	if !config.Exists(configPath) && !opts.Snapshot {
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
	version, tag, target := "", "", workspace.Target{}
	if opts.Snapshot {
		version, tag = "v0.0.0-snapshot", "v0.0.0-snapshot"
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
		if tag == "" && app.LookupEnv("GITHUB_REF_TYPE") == "tag" {
			tag = strings.TrimSpace(app.LookupEnv("GITHUB_REF_NAME"))
		}
		if tag == "" && opts.Skill != "" {
			if candidate, tagErr := app.Git.SkillTagPointsAt(root, opts.Skill); tagErr == nil {
				tag = candidate
			}
		}
		if tag == "" {
			if tag, err = app.Git.DescribeTag(root); err != nil {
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
		for _, candidate := range targets {
			if candidate.Name == parsed.SkillName {
				target = candidate
				break
			}
		}
		if target.Dir == "" {
			return fmt.Errorf("tag %s targets skill %q which was not discovered", tag, parsed.SkillName)
		}
		clean, err := app.Git.WorkingTreeClean(root)
		if err != nil {
			return err
		}
		if !clean {
			return fmt.Errorf("working tree is not clean; commit or stash changes before releasing %s", tag)
		}
	}
	repository := strings.TrimSpace(cfg.Project.Repository)
	if repository == "" {
		if remote, remoteErr := app.Git.RemoteURL(root); remoteErr == nil {
			repository = remote
		}
	}
	repository = git.StripCredentials(repository)
	project := strings.TrimSpace(cfg.Project.Name)
	if project == "" {
		project = filepath.Base(root)
	}
	app.debug("bundling %s %s from %s", target.Name, version, target.Dir)
	bundle, err := release.BuildBundle(release.BuildOptions{
		Root: root, SkillDir: target.Dir, SkillName: target.Name, RelPath: target.RelPath,
		Version: version, Tag: tag, Snapshot: opts.Snapshot, DistDir: distDir, Clean: opts.Clean,
		Exclude: cfg.Skill.Exclude, LintConfig: cfg.Skill.Lint, Repository: repository, Project: project,
		Git: app.Git,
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
	for _, publisher := range cfg.Skill.Release.Publishers {
		switch publisher.Type {
		case config.PublisherGitHub:
			request := release.GitHubRequest{
				Repository: release.RepoSlug(repository, project), Tag: tag,
				Title: fmt.Sprintf("%s %s", target.Name, version), NotesFile: bundle.ChangelogPath,
				Files: []string{bundle.ZipPath, bundle.TarPath, bundle.ChecksumsPath, bundle.ChangelogPath},
			}
			app.debug("publishing %s to GitHub (%s)", tag, request.Repository)
			if err := app.PublishGitHub(ctx, request); err != nil {
				return err
			}
		case config.PublisherClawhub:
			files := make([]release.FileRef, 0, len(bundle.Files))
			files = append(files, bundle.Files...)
			request := release.ClawhubRequest{
				Root: root, SkillDir: target.Dir, Exclude: cfg.Skill.Exclude,
				Version: version, Slug: publisher.Slug, Owner: publisher.Owner, ChangelogPath: bundle.ChangelogPath, Files: files,
			}
			if publisher.Owner != "" {
				app.debug("publishing %s to ClawHub (owner %s)", tag, publisher.Owner)
			} else {
				app.debug("publishing %s to ClawHub", tag)
			}
			if err := app.PublishClawhub(ctx, request); err != nil {
				return err
			}
			if err := printClawhub(app, target.Name, version); err != nil {
				return err
			}
		}
	}
	return nil
}

func printBundle(app *App, bundle *release.Bundle, version string) error {
	if _, err := fmt.Fprintln(app.Out, app.UI.Success("✓ Bundled ")+bundle.SkillName+" "+version); err != nil {
		return err
	}
	for _, path := range []string{bundle.ZipPath, bundle.TarPath, bundle.ChecksumsPath, bundle.ChangelogPath} {
		if _, err := fmt.Fprintln(app.Out, "  "+path); err != nil {
			return err
		}
	}
	return nil
}

func printClawhub(app *App, skillName, version string) error {
	_, err := fmt.Fprintln(app.Out, app.UI.Success("✓ Published ")+skillName+" "+version+" to ClawHub")
	return err
}

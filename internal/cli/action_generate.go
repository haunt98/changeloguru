package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hashicorp/go-version"
	"github.com/pkg/diff"
	"github.com/pkg/diff/write"
	"github.com/urfave/cli/v3"

	"github.com/make-go-great/color-go"
	"github.com/make-go-great/ioe-go"
	"github.com/make-go-great/markdown-go"
	"github.com/make-go-great/rst-go"

	"github.com/haunt98/changeloguru/internal/changelog"
	"github.com/haunt98/changeloguru/internal/convention"
	"github.com/haunt98/changeloguru/internal/git"
)

const autoCommitMessageTemplate = "chore(changelog): generate %s"

var (
	ErrUnknownFiletype = errors.New("unknown filetype")
	ErrInvalidVersion  = errors.New("invalid version")
)

func (a *action) RunGenerate(ctx context.Context, c *cli.Command) error {
	a.getFlags(c)

	// Show help if there is no flags
	if c.NumFlags() == 0 {
		return cli.ShowSubcommandHelp(c)
	}

	// If user does not specific `flag to`, we automatically choose latest tag
	fallbackLatestTag := false

	if a.flags.interactive {
		fmt.Printf("Input version (%s):\n", flagVersionUsage)
		a.flags.version = ioe.ReadInput()

		if a.flags.interactiveFrom {
			fmt.Printf("Input from reference (%s):\n", flagFromUsage)
			a.flags.fromRef = ioe.ReadInputEmpty()
		}

		if a.flags.interactiveTo {
			fmt.Printf("Input to reference (%s):\n", flagToUsage)
			a.flags.toRef = ioe.ReadInputEmpty()
		} else {
			fallbackLatestTag = true
		}
	}

	repo, err := git.NewRepository(a.flags.repository)
	if err != nil {
		return err
	}

	tags, err := repo.SemVerTags()
	if err != nil {
		return err
	}

	ver, err := a.getVersion()
	if err != nil {
		return err
	}

	if len(tags) != 0 {
		if ver.LessThanOrEqual(tags[len(tags)-1].Version) {
			return fmt.Errorf("not latest version, expect > %s: %w", tags[len(tags)-1].Version.Original(), ErrInvalidVersion)
		}

		if fallbackLatestTag {
			a.flags.toRef = tags[len(tags)-1].Version.Original()
		}
	}

	color.PrintAppOK(name, fmt.Sprintf("Generate changelog from [%s] to [%s]", cmp.Or(a.flags.fromRef, "latest"), cmp.Or(a.flags.toRef, "oldest")))

	commits, err := repo.Log(a.flags.fromRef, a.flags.toRef)
	if err != nil {
		return err
	}

	conventionalCommits := a.getConventionalCommits(commits)

	finalOutput := a.getFinalOutput()
	finalOutput = filepath.Clean(finalOutput)

	if err := a.generateChangelog(conventionalCommits, finalOutput, ver.Original()); err != nil {
		return err
	}

	if err := a.doGit(ctx, finalOutput, ver.Original()); err != nil {
		return err
	}

	return nil
}

func (a *action) getConventionalCommits(commits []git.Commit) []convention.Commit {
	conventionalCommits := make([]convention.Commit, 0, len(commits))
	for _, commit := range commits {
		conventionalCommit, err := convention.NewCommit(commit)
		if err != nil {
			a.log("Failed to new conventional commits %+v: %s", commit, err)
			// Skip bad commit and move on
			continue
		}

		conventionalCommits = append(conventionalCommits, conventionalCommit)
	}

	return conventionalCommits
}

func (a *action) getFinalOutput() string {
	nameWithExt := a.flags.filename + "." + a.flags.filetype
	finalOutput := filepath.Join(a.flags.repository, a.flags.output, nameWithExt)

	a.log("Final output %s", finalOutput)

	return finalOutput
}

func (a *action) getVersion() (*version.Version, error) {
	if a.flags.version == "" {
		return nil, fmt.Errorf("empty version: %w", ErrInvalidVersion)
	}

	// I prefer having prefix `v` in version
	if !strings.HasPrefix(a.flags.version, "v") {
		a.flags.version = "v" + a.flags.version
	}

	v, err := version.NewVersion(a.flags.version)
	if err != nil {
		return nil, fmt.Errorf("version: failed to new version: %w", err)
	}

	a.log("Version %s", a.flags.version)

	return v, nil
}

func (a *action) generateChangelog(commits []convention.Commit, finalOutput, ver string) error {
	switch a.flags.filetype {
	case markdownFiletype:
		return a.generateMarkdownChangelog(finalOutput, ver, commits)
	case rstFiletype:
		return a.generateRSTChangelog(finalOutput, ver, commits)
	default:
		return fmt.Errorf("unknown filetype %s: %w", a.flags.filetype, ErrUnknownFiletype)
	}
}

func (a *action) generateMarkdownChangelog(output, ver string, commits []convention.Commit) error {
	// If changelog file already exist, parse markdown from exist file
	var oldNodes []markdown.Node
	bytes, err := os.ReadFile(output)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to read file %s: %w", output, err)
		}

		// Not found
	} else {
		oldNodes = changelog.ParseMarkdown(string(bytes))
	}

	// Generate markdown from commits
	nodes := changelog.GenerateMarkdown(commits, ver, time.Now())

	// Final changelog with new commits above old commits
	finalNodes := make([]markdown.Node, 0, len(nodes)+len(oldNodes))
	finalNodes = append(finalNodes, nodes...)
	finalNodes = append(finalNodes, oldNodes...)
	changelogText := markdown.GenerateText(finalNodes)

	// Demo run
	if a.flags.dryRun {
		if err := diff.Text("old", "new", string(bytes), changelogText, os.Stdout, write.TerminalColor()); err != nil {
			return fmt.Errorf("failed to diff old and new changelog: %w", err)
		}

		return nil
	}

	// Actually writing to changelog file
	if err := os.WriteFile(output, []byte(changelogText), 0o600); err != nil {
		return fmt.Errorf("failed to write file %s: %w", output, err)
	}

	return nil
}

func (a *action) generateRSTChangelog(output, ver string, commits []convention.Commit) error {
	// If changelog file already exist, parse markdown from exist file
	var oldNodes []rst.Node
	bytes, err := os.ReadFile(output)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to read file %s: %w", output, err)
		}

		// Not found
	} else {
		oldNodes = changelog.ParseRST(string(bytes))
	}

	// Generate markdown from commits
	nodes := changelog.GenerateRST(commits, ver, time.Now())

	// Final changelog with new commits above old commits
	finalNodes := make([]rst.Node, 0, len(nodes)+len(oldNodes))
	finalNodes = append(finalNodes, nodes...)
	finalNodes = append(finalNodes, oldNodes...)
	changelogText := rst.GenerateText(finalNodes)

	// Demo run
	if a.flags.dryRun {
		if err := diff.Text("old", "new", string(bytes), changelogText, os.Stdout, write.TerminalColor()); err != nil {
			return fmt.Errorf("failed to diff old and new changelog: %w", err)
		}

		return nil
	}

	// Actually writing to changelog file
	if err := os.WriteFile(output, []byte(changelogText), 0o600); err != nil {
		return fmt.Errorf("failed to write file %s: %w", output, err)
	}

	return nil
}

func (a *action) doGit(ctx context.Context, finalOutput, ver string) error {
	if !a.flags.autoGitCommit {
		return nil
	}

	output, err := filepath.Rel(a.flags.repository, finalOutput)
	if err != nil {
		return fmt.Errorf("failed to get relative path %s: %w", finalOutput, err)
	}

	if err := a.execCommandCombinedOutput(ctx, "git", "-C", a.flags.repository, "add", output); err != nil {
		return err
	}

	commitMsg := fmt.Sprintf(autoCommitMessageTemplate, ver)
	if err := a.execCommand(ctx, "git", "-C", a.flags.repository, "commit", "-m", commitMsg); err != nil {
		return err
	}

	if a.flags.autoGitTag {
		if err := a.execCommand(ctx, "git", "-C", a.flags.repository, "tag", "-a", ver, "-m", commitMsg); err != nil {
			return err
		}
	}

	if a.flags.autoGitPush {
		if err := a.execCommandCombinedOutput(ctx, "git", "-C", a.flags.repository, "push", "origin"); err != nil {
			return err
		}

		if a.flags.autoGitTag {
			if err := a.execCommandCombinedOutput(ctx, "git", "-C", a.flags.repository, "push", "origin", ver); err != nil {
				return err
			}
		}
	}

	return nil
}

// Wrap with dry run
func (a *action) execCommandCombinedOutput(ctx context.Context, cmds ...string) error {
	if a.flags.dryRun {
		log.Printf("%s", strings.Join(cmds, " "))
		return nil
	}

	// Safety check
	if len(cmds) < 2 {
		return nil
	}

	cmdOutput, err := exec.CommandContext(ctx, cmds[0], cmds[1:]...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("exec: failed to command: %s: %w", strings.Join(cmds, " "), err)
	}
	a.log("%s\n%s", strings.Join(cmds, " "), cmdOutput)

	return nil
}

func (a *action) execCommand(ctx context.Context, cmds ...string) error {
	if a.flags.dryRun {
		log.Printf("%s", strings.Join(cmds, " "))
		return nil
	}

	// Safety check
	if len(cmds) < 2 {
		return nil
	}

	cmd := exec.CommandContext(ctx, cmds[0], cmds[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("exec: failed to command: %s: %w", strings.Join(cmds, " "), err)
	}

	return nil
}

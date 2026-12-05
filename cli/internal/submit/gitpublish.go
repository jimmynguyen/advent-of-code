package submit

import (
	"bufio"
	"bytes"
	"context"
	stderrors "errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/workspace"
)

// PublishOptions configures post-Part-2 git commit and push automation.
type PublishOptions struct {
	In  io.Reader
	Out io.Writer
	Yes bool
}

// PublishCompletedDay automatically commits and pushes the day's files in solutions/inputs,
// then prompts for confirmation before committing and pushing the solution folder and
// updated submodule pointer in the parent repository.
func PublishCompletedDay(
	ctx context.Context,
	repoRoot string,
	year int,
	day int,
	opts PublishOptions,
) error {
	in := opts.In
	if in == nil {
		in = os.Stdin
	}
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}

	if err := publishInputsSubmodule(ctx, workspace.InputsDir(repoRoot), year, day, out); err != nil {
		return err
	}

	return publishParentRepo(ctx, repoRoot, year, day, in, out, opts.Yes)
}

func publishInputsSubmodule(
	ctx context.Context,
	inputsDir string,
	year int,
	day int,
	out io.Writer,
) error {
	if _, err := os.Stat(filepath.Join(inputsDir, ".git")); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return errors.Wrapf(err, "failed checking inputs submodule at %s", inputsDir)
	}

	padded := fmt.Sprintf("%02d", day)
	candidates := []string{
		fmt.Sprintf("%d/day%s.txt", year, padded),
		fmt.Sprintf("%d/day%s.md", year, padded),
	}

	var existing []string
	var hasTxt, hasMd bool
	for _, rel := range candidates {
		if _, err := os.Stat(filepath.Join(inputsDir, filepath.FromSlash(rel))); err == nil {
			existing = append(existing, rel)
			if strings.HasSuffix(rel, ".txt") {
				hasTxt = true
			} else if strings.HasSuffix(rel, ".md") {
				hasMd = true
			}
		}
	}
	if len(existing) == 0 {
		return nil
	}

	commitMsg := inputsCommitMessage(year, padded, hasTxt, hasMd)
	committed, err := stageCommitAndPush(ctx, inputsDir, existing, commitMsg)
	if err != nil {
		return errors.Wrap(err, "inputs submodule git publish failed")
	}
	if committed {
		_, _ = fmt.Fprintf(out, "Committed and pushed inputs submodule (%s)\n", commitMsg)
	}
	return nil
}

func publishParentRepo(
	ctx context.Context,
	repoRoot string,
	year int,
	day int,
	in io.Reader,
	out io.Writer,
	autoConfirm bool,
) error {
	solutionRel := workspace.SolutionDayRelPath(year, day)
	candidates := existingRelPaths(repoRoot, []string{solutionRel, "solutions/inputs"})
	if len(candidates) == 0 {
		return nil
	}

	statusArgs := append([]string{"status", "--porcelain", "--"}, candidates...)
	statusOut, err := runGit(ctx, repoRoot, statusArgs...)
	if err != nil {
		return errors.Wrap(err, "failed checking parent git status")
	}
	if strings.TrimSpace(statusOut) == "" {
		return nil
	}

	padded := fmt.Sprintf("%02d", day)
	commitMsg := fmt.Sprintf("feat: complete %d day%s challenge", year, padded)

	if !autoConfirm {
		_, _ = fmt.Fprintf(out, "Commit and push %s and solutions/inputs? [y/N]: ", solutionRel)
		if !readYesConfirmation(in) {
			_, _ = fmt.Fprintf(
				out,
				"Skipped parent commit/push. When ready:\n  git add %s && git commit -m %q && git push\n",
				strings.Join(candidates, " "),
				commitMsg,
			)
			return nil
		}
	}

	committed, err := stageCommitAndPush(ctx, repoRoot, candidates, commitMsg)
	if err != nil {
		return errors.Wrap(err, "parent repository git publish failed")
	}
	if committed {
		_, _ = fmt.Fprintf(out, "Committed and pushed parent repository (%s)\n", commitMsg)
	}
	return nil
}

func stageCommitAndPush(
	ctx context.Context,
	repoDir string,
	relPaths []string,
	commitMsg string,
) (bool, error) {
	addArgs := append([]string{"add", "--"}, relPaths...)
	if _, err := runGit(ctx, repoDir, addArgs...); err != nil {
		return false, err
	}

	hasStaged, err := hasStagedChanges(ctx, repoDir)
	if err != nil {
		return false, err
	}
	if !hasStaged {
		return false, nil
	}

	if _, err := runGit(ctx, repoDir, "commit", "-m", commitMsg); err != nil {
		return false, err
	}
	if _, err := runGit(ctx, repoDir, "push"); err != nil {
		return false, err
	}
	return true, nil
}

func hasStagedChanges(ctx context.Context, repoDir string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repoDir, "diff", "--cached", "--quiet")
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if stderrors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, errors.Wrap(err, "git diff --cached --quiet failed")
	}
	return false, nil
}

func runGit(ctx context.Context, repoDir string, args ...string) (string, error) {
	fullArgs := append([]string{"-C", repoDir}, args...)
	cmd := exec.CommandContext(ctx, "git", fullArgs...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return "", errors.Wrapf(err, "git %s (%s)", strings.Join(args, " "), strings.TrimSpace(errBuf.String()))
	}
	return outBuf.String(), nil
}

func existingRelPaths(root string, relPaths []string) []string {
	var existing []string
	for _, rel := range relPaths {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			existing = append(existing, rel)
		}
	}
	return existing
}

func inputsCommitMessage(year int, paddedDay string, hasTxt, hasMd bool) string {
	switch {
	case hasTxt && hasMd:
		return fmt.Sprintf("feat: add %d day%s input and prompt", year, paddedDay)
	case hasMd:
		return fmt.Sprintf("feat: add %d day%s prompt", year, paddedDay)
	default:
		return fmt.Sprintf("feat: add %d day%s input", year, paddedDay)
	}
}

func readYesConfirmation(in io.Reader) bool {
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

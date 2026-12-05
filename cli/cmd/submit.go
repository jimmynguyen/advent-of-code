package cmd

import (
	stderrors "errors"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/jimmynguyen/advent-of-code/cli/internal/prompt"
	"github.com/jimmynguyen/advent-of-code/cli/internal/submit"
	"github.com/jimmynguyen/advent-of-code/cli/internal/workspace"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func NewSubmit() *cobra.Command {
	return newSubmitWithOptions(submit.Options{}, prompt.Options{}, submit.PublishOptions{})
}

func newSubmitWithOptions(
	baseSubmitOpts submit.Options,
	basePromptOpts prompt.Options,
	basePublishOpts submit.PublishOptions,
) *cobra.Command {
	defaultYear, defaultDay := defaultYearAndDay()

	cmd := &cobra.Command{
		Use:     "submit [answer]",
		Aliases: []string{"sub"},
		Short:   "Submit an answer to https://adventofcode.com/{year}/day/{day}/answer",
		Args:    cobra.MaximumNArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return requireSessionCookie()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			year, err := cmd.Flags().GetInt(consts.FlagYear)
			if err != nil {
				return err
			}
			if err := days.ValidateYear(year); err != nil {
				return err
			}

			day, err := cmd.Flags().GetInt(consts.FlagDay)
			if err != nil {
				return err
			}
			if err := days.ValidateDay(day); err != nil {
				return err
			}

			part, err := cmd.Flags().GetInt(consts.FlagPart)
			if err != nil {
				return err
			}
			if part != 1 && part != 2 {
				return errors.Errorf("invalid --part=%d. Valid values: 1, 2", part)
			}

			flagAnswer, err := cmd.Flags().GetString(consts.FlagAnswer)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed(consts.FlagAnswer) && len(args) > 0 {
				return errors.New("cannot specify answer both via --answer and positional argument")
			}

			answer := strings.TrimSpace(flagAnswer)
			if len(args) > 0 {
				answer = strings.TrimSpace(args[0])
			}
			if answer == "" {
				return errors.New("answer is required (pass via --answer / -a or positional argument)")
			}

			fetchPrompt, err := cmd.Flags().GetBool(consts.FlagFetchPrompt)
			if err != nil {
				return err
			}
			runGit, err := cmd.Flags().GetBool(consts.FlagGit)
			if err != nil {
				return err
			}
			autoYes, err := cmd.Flags().GetBool(consts.FlagYes)
			if err != nil {
				return err
			}

			cmd.SilenceUsage = true

			sessionCookie := viper.GetString(consts.FlagSessionCookie)
			submitOpts := baseSubmitOpts
			submitOpts.SessionCookie = sessionCookie

			promptOpts := basePromptOpts
			promptOpts.SessionCookie = sessionCookie
			if promptOpts.Writer == nil {
				promptOpts.Writer = cmd.OutOrStdout()
			}

			repoRoot := findCurrentRepoRoot()

			res, err := submit.Run(cmd.Context(), year, day, part, answer, submitOpts)
			if err != nil {
				if stderrors.Is(err, submit.ErrAlreadyCompleted) {
					return handleAlreadyCompleted(
						cmd, year, day, part, repoRoot,
						fetchPrompt, runGit, autoYes,
						promptOpts, basePublishOpts,
					)
				}
				return err
			}
			if res.Outcome != submit.OutcomeCorrect {
				return nil
			}

			switch part {
			case 1:
				if fetchPrompt {
					_, _ = fmt.Fprintln(promptOpts.Writer)
					promptOpts.Part = 2
					if err := prompt.RunDay(cmd.Context(), year, day, "", promptOpts); err != nil {
						color.New(color.FgYellow).Fprintf(cmd.ErrOrStderr(), "Warning: failed fetching Part 2 prompt: %v\n", err)
					}
				}
			case 2:
				completeDay(cmd, year, day, repoRoot, nil, fetchPrompt, runGit, autoYes, promptOpts, basePublishOpts)
			}

			return nil
		},
	}

	cmd.Flags().IntP(consts.FlagYear, "y", defaultYear, "year")
	cmd.Flags().IntP(consts.FlagDay, "d", defaultDay, "day")
	cmd.Flags().IntP(consts.FlagPart, "p", 0, "puzzle part (1 or 2)")
	cmd.Flags().StringP(consts.FlagAnswer, "a", "", "answer to submit")
	cmd.Flags().Bool(consts.FlagFetchPrompt, true, "after accepted submit, print Part 2 (on -p 1) or save full day{DD}.md (on -p 2)")
	cmd.Flags().Bool(consts.FlagGit, true, "after accepted Part 2 submit inside repo, commit & push inputs and prompt to commit & push parent")
	cmd.Flags().Bool(consts.FlagYes, false, "auto-confirm committing & pushing the solution folder and submodule pointer in the parent repository")
	_ = cmd.MarkFlagRequired(consts.FlagPart)

	return cmd
}

func findCurrentRepoRoot() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	repoRoot, err := workspace.FindRepoRoot(cwd)
	if err != nil {
		return ""
	}
	return repoRoot
}

func handleAlreadyCompleted(
	cmd *cobra.Command,
	year int,
	day int,
	part int,
	repoRoot string,
	fetchPrompt bool,
	runGit bool,
	autoYes bool,
	promptOpts prompt.Options,
	basePublishOpts submit.PublishOptions,
) error {
	if !fetchPrompt {
		return errors.Errorf("part %d for %d day %d was rejected (already completed or wrong level); pass --fetch-prompt to inspect puzzle status", part, year, day)
	}

	pageHTML, err := prompt.FetchPage(cmd.Context(), year, day, promptOpts)
	if err != nil {
		return errors.Wrap(err, "submission rejected (already completed or wrong level) and failed inspecting puzzle page")
	}

	status, err := prompt.InspectHTML(pageHTML)
	if err != nil {
		return errors.Wrap(err, "submission rejected (already completed or wrong level) and failed parsing puzzle page")
	}

	if status.BothComplete {
		_, _ = fmt.Fprintln(promptOpts.Writer, color.YellowString("Both Part 1 and Part 2 for %d day %d are already completed.", year, day))
		completeDay(cmd, year, day, repoRoot, pageHTML, true, runGit, autoYes, promptOpts, basePublishOpts)
		return nil
	}

	if status.Part2Unlocked {
		if part == 1 {
			_, _ = fmt.Fprintln(promptOpts.Writer, color.YellowString("Part 1 for %d day %d is already completed. Showing Part 2:", year, day))
			_, _ = fmt.Fprintln(promptOpts.Writer)
			part2MD, err := prompt.ExtractArticles(pageHTML, 2, false)
			if err != nil {
				return errors.Wrap(err, "Part 1 is already completed, but failed rendering Part 2")
			}
			_, _ = fmt.Fprintln(promptOpts.Writer, part2MD)
			_, _ = fmt.Fprintf(promptOpts.Writer, "\nNext: run `aoc submit -p 2 <answer>`\n")
			return nil
		}
		return errors.Errorf("part %d for %d day %d was not accepted yet is not marked complete", part, year, day)
	}

	return errors.Errorf("part 1 for %d day %d must be solved before submitting part 2", year, day)
}

func completeDay(
	cmd *cobra.Command,
	year int,
	day int,
	repoRoot string,
	cachedHTML []byte,
	fetchPrompt bool,
	runGit bool,
	autoYes bool,
	promptOpts prompt.Options,
	basePublishOpts submit.PublishOptions,
) {
	if repoRoot == "" {
		return
	}

	if fetchPrompt {
		promptPath := workspace.PromptFilePath(repoRoot, year, day, false)
		var saveErr error
		if cachedHTML != nil {
			var fullMD string
			fullMD, saveErr = prompt.ExtractArticles(cachedHTML, 0, false)
			if saveErr == nil {
				saveErr = prompt.SaveMarkdown(fullMD, promptPath, year, day)
			}
		} else {
			promptOpts.Part = 0
			promptOpts.OverrideExisting = true
			saveErr = prompt.RunDay(cmd.Context(), year, day, promptPath, promptOpts)
		}
		if saveErr != nil {
			color.New(color.FgYellow).Fprintf(cmd.ErrOrStderr(), "Warning: failed saving completed prompt: %v\n", saveErr)
		}
	}

	if runGit {
		pubOpts := basePublishOpts
		if pubOpts.In == nil {
			pubOpts.In = cmd.InOrStdin()
		}
		if pubOpts.Out == nil {
			pubOpts.Out = cmd.OutOrStdout()
		}
		pubOpts.Yes = pubOpts.Yes || autoYes
		if err := submit.PublishCompletedDay(cmd.Context(), repoRoot, year, day, pubOpts); err != nil {
			color.New(color.FgYellow).Fprintf(cmd.ErrOrStderr(), "Warning: post-submit git step failed: %v\n", err)
		}
	}
}

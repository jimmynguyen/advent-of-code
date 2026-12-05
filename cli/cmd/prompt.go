package cmd

import (
	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/jimmynguyen/advent-of-code/cli/internal/prompt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func NewPrompt() *cobra.Command {
	return newPromptWithOptions(prompt.Options{})
}

func newPromptWithOptions(baseOpts prompt.Options) *cobra.Command {
	defaultYear, defaultDay := defaultYearAndDay()

	cmd := &cobra.Command{
		Use:     "prompt",
		Aliases: []string{"p"},
		Short:   "Fetch puzzle prompt from https://adventofcode.com/{year}/day/{day}",
		RunE: func(cmd *cobra.Command, args []string) error {
			year, err := cmd.Flags().GetInt(consts.FlagYear)
			if err != nil {
				return err
			}
			if err := days.ValidateYear(year); err != nil {
				return err
			}

			part, err := cmd.Flags().GetInt(consts.FlagPart)
			if err != nil {
				return err
			}
			if part < 0 || part > 2 {
				return errors.Errorf("invalid --part=%d. Valid values: 0 (all), 1, 2", part)
			}

			raw, err := cmd.Flags().GetBool(consts.FlagRaw)
			if err != nil {
				return err
			}
			save, err := cmd.Flags().GetBool(consts.FlagSave)
			if err != nil {
				return err
			}
			overrideExisting, err := cmd.Flags().GetBool(consts.FlagOverrideExisting)
			if err != nil {
				return err
			}
			daysSpec, err := cmd.Flags().GetString(consts.FlagDays)
			if err != nil {
				return err
			}
			outputDir, err := cmd.Flags().GetString(consts.FlagOutputDir)
			if err != nil {
				return err
			}
			filePath, err := cmd.Flags().GetString(consts.FlagFilePath)
			if err != nil {
				return err
			}
			delay, err := cmd.Flags().GetDuration(consts.FlagDelay)
			if err != nil {
				return err
			}

			opts := baseOpts
			opts.SessionCookie = viper.GetString(consts.FlagSessionCookie)
			opts.Part = part
			opts.Raw = raw
			opts.OverrideExisting = overrideExisting

			if part == 2 && opts.SessionCookie == "" {
				return errors.New("--part=2 requires a session cookie (-s, AOC_SESSION, or .aoc.yaml)")
			}

			if cmd.Flags().Changed(consts.FlagDays) || daysSpec != "" {
				if cmd.Flags().Changed(consts.FlagDay) {
					return errors.New("cannot specify both --days and --day")
				}
				if cmd.Flags().Changed(consts.FlagFilePath) || filePath != "" {
					return errors.New("cannot specify both --days and --file-path")
				}
				if save && (cmd.Flags().Changed(consts.FlagOutputDir) || outputDir != "") {
					return errors.New("cannot specify both --output-dir and --save")
				}
				if save {
					resolvedDir, err := resolveRepoInputsDir(year)
					if err != nil {
						return errors.New("--save requires running inside the repository to locate solutions/inputs/")
					}
					outputDir = resolvedDir
				} else if outputDir == "" {
					return errors.New("--output-dir (-o) or --save is required when using --days")
				}
				if delay < 0 {
					return errors.Errorf("invalid --delay=%s: must be non-negative", delay)
				}
				opts.Delay = delay

				daysList, err := days.Parse(daysSpec)
				if err != nil {
					return err
				}
				cmd.SilenceUsage = true
				return prompt.RunBulk(cmd.Context(), year, daysList, outputDir, opts)
			}

			if cmd.Flags().Changed(consts.FlagOutputDir) || outputDir != "" {
				return errors.New("cannot specify --output-dir without --days")
			}
			if save && (cmd.Flags().Changed(consts.FlagFilePath) || filePath != "") {
				return errors.New("cannot specify both --file-path and --save")
			}

			day, err := cmd.Flags().GetInt(consts.FlagDay)
			if err != nil {
				return err
			}
			if err := days.ValidateDay(day); err != nil {
				return err
			}

			if save {
				resolvedFile, err := resolveRepoPromptFile(year, day, raw)
				if err != nil {
					return errors.New("--save requires running inside the repository to locate solutions/inputs/")
				}
				filePath = resolvedFile
			}

			cmd.SilenceUsage = true
			return prompt.RunDay(cmd.Context(), year, day, filePath, opts)
		},
	}

	cmd.Flags().IntP(consts.FlagYear, "y", defaultYear, "year")
	cmd.Flags().IntP(consts.FlagDay, "d", defaultDay, "day")
	cmd.Flags().String(consts.FlagDays, "", "comma-separated days or ranges to bulk fetch (e.g. 18-25)")
	cmd.Flags().StringP(consts.FlagFilePath, "p", "", "output file path (prints to stdout when omitted)")
	cmd.Flags().StringP(consts.FlagOutputDir, "o", "", "output directory for bulk fetch (writes day{DD}.md)")
	cmd.Flags().Bool(consts.FlagSave, false, "save prompt to <repo>/solutions/inputs/{year}/day{DD}.md")
	cmd.Flags().Int(consts.FlagPart, 0, "puzzle part to render: 0 (all unlocked), 1, or 2")
	cmd.Flags().Bool(consts.FlagRaw, false, "output raw HTML instead of Markdown")
	cmd.Flags().Bool(consts.FlagOverrideExisting, false, "overwrite existing prompt files instead of skipping")
	cmd.Flags().Duration(consts.FlagDelay, defaultBulkDelay, "delay between consecutive requests in bulk mode")

	return cmd
}

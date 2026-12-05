package cmd

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/jimmynguyen/advent-of-code/cli/internal/download"
	"github.com/jimmynguyen/advent-of-code/cli/internal/initialize"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func NewInitialize() *cobra.Command {
	return newInitializeWithOptions(download.Options{})
}

func newInitializeWithOptions(baseDownloadOpts download.Options) *cobra.Command {
	defaultYear, defaultDay := defaultYearAndDay()

	cmd := &cobra.Command{
		Use:     "initialize",
		Aliases: []string{"init"},
		Short:   "Initialize a solution folder for a given year, day(s), and language",
		RunE: func(cmd *cobra.Command, args []string) error {
			year, err := cmd.Flags().GetInt(consts.FlagYear)
			if err != nil {
				return err
			}
			if err := days.ValidateYear(year); err != nil {
				return err
			}

			rawLang, err := cmd.Flags().GetString(consts.FlagLanguage)
			if err != nil {
				return err
			}
			lang, err := initialize.ParseLanguage(rawLang)
			if err != nil {
				return err
			}

			outputDir, err := cmd.Flags().GetString(consts.FlagOutputDir)
			if err != nil {
				return err
			}
			overrideExisting, err := cmd.Flags().GetBool(consts.FlagOverrideExisting)
			if err != nil {
				return err
			}
			downloadInput, err := cmd.Flags().GetBool(consts.FlagDownload)
			if err != nil {
				return err
			}
			delay, err := cmd.Flags().GetDuration(consts.FlagDelay)
			if err != nil {
				return err
			}

			var inputsDir string
			var dlOpts download.Options
			if downloadInput {
				if err := requireSessionCookie(); err != nil {
					return err
				}
				resolvedInputsDir, err := resolveRepoInputsDir(year)
				if err != nil {
					return errors.New("--download requires running inside the repository to locate solutions/inputs/")
				}
				if delay < 0 {
					return errors.Errorf("invalid --delay=%s: must be non-negative", delay)
				}
				inputsDir = resolvedInputsDir
				dlOpts = baseDownloadOpts
				dlOpts.SessionCookie = viper.GetString(consts.FlagSessionCookie)
				dlOpts.OverrideExisting = overrideExisting
				dlOpts.Delay = delay
			}

			opts := initialize.Options{
				Language:         lang,
				OutputDir:        outputDir,
				OverrideExisting: overrideExisting,
			}

			daysSpec, err := cmd.Flags().GetString(consts.FlagDays)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed(consts.FlagDays) || daysSpec != "" {
				if cmd.Flags().Changed(consts.FlagDay) {
					return errors.New("cannot specify both --days and --day")
				}
				daysList, err := days.Parse(daysSpec)
				if err != nil {
					return err
				}
				cmd.SilenceUsage = true
				if err := initialize.RunBulk(year, daysList, opts); err != nil {
					return err
				}
				if downloadInput {
					return download.RunBulk(cmd.Context(), year, daysList, inputsDir, dlOpts)
				}
				return nil
			}

			day, err := cmd.Flags().GetInt(consts.FlagDay)
			if err != nil {
				return err
			}
			if err := days.ValidateDay(day); err != nil {
				return err
			}

			cmd.SilenceUsage = true
			if err := initialize.RunDay(year, day, opts); err != nil {
				return err
			}
			if downloadInput {
				inputPath := filepath.Join(inputsDir, fmt.Sprintf("day%02d.txt", day))
				return download.RunDay(cmd.Context(), year, day, inputPath, dlOpts)
			}
			return nil
		},
	}

	cmd.Flags().IntP(consts.FlagYear, "y", defaultYear, "year")
	cmd.Flags().IntP(consts.FlagDay, "d", defaultDay, "day")
	cmd.Flags().String(consts.FlagDays, "", "comma-separated days or ranges to bulk initialize (e.g. 18-25 or 1-10,12-25)")
	cmd.Flags().StringP(consts.FlagLanguage, "l", string(initialize.LanguagePython), "solution language (python, go)")
	cmd.Flags().StringP(consts.FlagOutputDir, "o", "", "target year directory override (defaults to <repo>/solutions/<year>)")
	cmd.Flags().Bool(consts.FlagOverrideExisting, false, "overwrite existing scaffold files instead of skipping")
	cmd.Flags().Bool(consts.FlagDownload, false, "also download puzzle input(s) into <repo>/solutions/inputs/{year}/")
	cmd.Flags().Duration(consts.FlagDelay, defaultBulkDelay, "delay between consecutive download requests when using --days --download")

	return cmd
}

var _ = time.Second

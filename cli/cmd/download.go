package cmd

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/jimmynguyen/advent-of-code/cli/internal/download"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const defaultBulkDelay = 500 * time.Millisecond

func NewDownload() *cobra.Command {
	return newDownloadWithOptions(download.Options{})
}

func newDownloadWithOptions(baseOpts download.Options) *cobra.Command {
	defaultYear, defaultDay := defaultYearAndDay()

	cmd := &cobra.Command{
		Use:     "download",
		Aliases: []string{"dl"},
		Short:   "Download inputs from https://adventofcode.com/{year}/day/{day}/input",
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

			overrideExisting, err := cmd.Flags().GetBool(consts.FlagOverrideExisting)
			if err != nil {
				return err
			}
			raw, err := cmd.Flags().GetBool(consts.FlagRaw)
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
			opts.OverrideExisting = overrideExisting
			opts.Raw = raw

			if cmd.Flags().Changed(consts.FlagDays) || daysSpec != "" {
				if cmd.Flags().Changed(consts.FlagDay) {
					return errors.New("cannot specify both --days and --day")
				}
				if cmd.Flags().Changed(consts.FlagFilePath) || filePath != "" {
					return errors.New("cannot specify both --days and --file-path")
				}
				if outputDir == "" {
					resolvedDir, err := resolveRepoInputsDir(year)
					if err != nil {
						return errors.New("--output-dir (-o) is required when using --days outside repository")
					}
					outputDir = resolvedDir
				}

				daysList, err := download.ParseDays(daysSpec)
				if err != nil {
					return err
				}
				if delay < 0 {
					return errors.Errorf("invalid --delay=%s: must be non-negative", delay)
				}
				opts.Delay = delay
				cmd.SilenceUsage = true

				return download.RunBulk(cmd.Context(), year, daysList, outputDir, opts)
			}

			if cmd.Flags().Changed(consts.FlagOutputDir) || outputDir != "" {
				return errors.New("cannot specify --output-dir without --days")
			}

			day, err := cmd.Flags().GetInt(consts.FlagDay)
			if err != nil {
				return err
			}
			if err := days.ValidateDay(day); err != nil {
				return err
			}

			if filePath == "" {
				resolvedDir, err := resolveRepoInputsDir(year)
				if err != nil {
					return errors.New("--file-path (-p) is required for single-day download outside repository")
				}
				filePath = filepath.Join(resolvedDir, fmt.Sprintf("day%02d.txt", day))
			}

			cmd.SilenceUsage = true
			return download.RunDay(cmd.Context(), year, day, filePath, opts)
		},
	}

	cmd.Flags().IntP(consts.FlagYear, "y", defaultYear, "year")
	cmd.Flags().IntP(consts.FlagDay, "d", defaultDay, "day")
	cmd.Flags().StringP(consts.FlagFilePath, "p", "", "input file path (defaults to <repo>/solutions/inputs/{year}/day{DD}.txt)")
	cmd.Flags().String(consts.FlagDays, "", "comma-separated days or ranges to bulk download (e.g. 18-25 or 1-10,12-25)")
	cmd.Flags().StringP(consts.FlagOutputDir, "o", "", "output directory for bulk download (defaults to <repo>/solutions/inputs/{year})")
	cmd.Flags().Bool(consts.FlagOverrideExisting, false, "overwrite existing input files instead of skipping")
	cmd.Flags().Bool(consts.FlagRaw, false, "preserve exact response bytes without trimming trailing newlines")
	cmd.Flags().Duration(consts.FlagDelay, defaultBulkDelay, "delay between consecutive requests in bulk mode")

	return cmd
}

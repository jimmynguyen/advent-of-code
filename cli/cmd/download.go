package cmd

import (
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/download"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const defaultBulkDelay = 500 * time.Millisecond

func NewDownload() *cobra.Command {
	return newDownloadWithOptions(download.Options{})
}

func newDownloadWithOptions(baseOpts download.Options) *cobra.Command {
	currentYear := time.Now().Year()

	cmd := &cobra.Command{
		Use:     "download",
		Aliases: []string{"dl"},
		Short:   "Download inputs from https://adventofcode.com/{year}/day/{day}/input",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if viper.GetString(consts.FlagSessionCookie) == "" {
				return errors.Errorf("required flag %q (or AOC_SESSION) not set", consts.FlagSessionCookie)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			year := viper.GetInt(consts.FlagYear)
			if year < 2015 || year > currentYear {
				return errors.Errorf("invalid --year=%d. Valid range: [2015, %d]", year, currentYear)
			}

			opts := baseOpts
			opts.SessionCookie = viper.GetString(consts.FlagSessionCookie)
			opts.OverrideExisting = viper.GetBool(consts.FlagOverrideExisting)

			daysSpec := viper.GetString(consts.FlagDays)
			outputDir := viper.GetString(consts.FlagOutputDir)
			filePath := viper.GetString(consts.FlagFilePath)

			if cmd.Flags().Changed(consts.FlagDays) || daysSpec != "" {
				if cmd.Flags().Changed(consts.FlagDay) {
					return errors.New("cannot specify both --days and --day")
				}
				if cmd.Flags().Changed(consts.FlagFilePath) || filePath != "" {
					return errors.New("cannot specify both --days and --file-path")
				}
				if outputDir == "" {
					return errors.New("--output-dir (-o) is required when using --days")
				}

				days, err := download.ParseDays(daysSpec)
				if err != nil {
					return err
				}

				delay := viper.GetDuration(consts.FlagDelay)
				if delay < 0 {
					return errors.Errorf("invalid --delay=%s: must be non-negative", delay)
				}
				opts.Delay = delay

				return download.RunBulk(cmd.Context(), year, days, outputDir, opts)
			}

			if cmd.Flags().Changed(consts.FlagOutputDir) || outputDir != "" {
				return errors.New("cannot specify --output-dir without --days")
			}

			day := viper.GetInt(consts.FlagDay)
			if day < 1 || day > 25 {
				return errors.Errorf("invalid --day=%d. Valid range: [1, 25]", day)
			}

			if filePath == "" {
				return errors.New("--file-path (-p) is required for single-day download")
			}

			return download.RunDay(cmd.Context(), year, day, filePath, opts)
		},
	}

	defaultDay := 0
	if time.Now().Month() == 12 {
		defaultDay = time.Now().Day()
	}

	cmd.Flags().IntP(consts.FlagYear, "y", currentYear, "year")
	cmd.Flags().IntP(consts.FlagDay, "d", defaultDay, "day")
	cmd.Flags().StringP(consts.FlagFilePath, "p", "", "input file path (single-day mode)")
	cmd.Flags().String(consts.FlagDays, "", "comma-separated days or ranges to bulk download (e.g. 18-25 or 1-10,12-25)")
	cmd.Flags().StringP(consts.FlagOutputDir, "o", "", "output directory for bulk download (writes day{DD}.txt)")
	cmd.Flags().Bool(consts.FlagOverrideExisting, false, "overwrite existing input files instead of skipping")
	cmd.Flags().Duration(consts.FlagDelay, defaultBulkDelay, "delay between consecutive requests in bulk mode")

	viper.BindPFlags(cmd.Flags())

	return cmd
}

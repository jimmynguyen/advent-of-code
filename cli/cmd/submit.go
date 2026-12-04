package cmd

import (
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/jimmynguyen/advent-of-code/cli/internal/submit"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func NewSubmit() *cobra.Command {
	return newSubmitWithOptions(submit.Options{})
}

func newSubmitWithOptions(baseOpts submit.Options) *cobra.Command {
	currentYear := time.Now().Year()

	cmd := &cobra.Command{
		Use:     "submit [answer]",
		Aliases: []string{"sub"},
		Short:   "Submit an answer to https://adventofcode.com/{year}/day/{day}/answer",
		Args:    cobra.MaximumNArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if viper.GetString(consts.FlagSessionCookie) == "" {
				return errors.Errorf("required flag %q (or AOC_SESSION) not set", consts.FlagSessionCookie)
			}
			return nil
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

			opts := baseOpts
			opts.SessionCookie = viper.GetString(consts.FlagSessionCookie)

			_, err = submit.Run(cmd.Context(), year, day, part, answer, opts)
			return err
		},
	}

	cmd.Flags().IntP(consts.FlagYear, "y", currentYear, "year")
	cmd.Flags().IntP(consts.FlagDay, "d", days.DefaultDay(), "day")
	cmd.Flags().IntP(consts.FlagPart, "p", 0, "puzzle part (1 or 2)")
	cmd.Flags().StringP(consts.FlagAnswer, "a", "", "answer to submit")
	_ = cmd.MarkFlagRequired(consts.FlagPart)

	return cmd
}

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/jimmynguyen/advent-of-code/cli/internal/workspace"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func New() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "aoc",
		Short:         "Advent of Code CLI",
		SilenceErrors: false,
		SilenceUsage:  false,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initViperConfig(cmd)
		},
	}

	cmd.AddCommand(NewDownload())
	cmd.AddCommand(NewInitialize())
	cmd.AddCommand(NewPrompt())
	cmd.AddCommand(NewSubmit())

	cmd.PersistentFlags().StringP(consts.FlagSessionCookie, "s", "", "session cookie (or set AOC_SESSION / .aoc.yaml)")

	return cmd
}

func initViperConfig(cmd *cobra.Command) error {
	_ = viper.BindPFlag(consts.FlagSessionCookie, cmd.Root().PersistentFlags().Lookup(consts.FlagSessionCookie))
	viper.SetEnvPrefix("aoc")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	if cfgPath, set := os.LookupEnv("AOC_CONFIG"); set {
		if strings.TrimSpace(cfgPath) == "" {
			return nil
		}
		viper.SetConfigFile(cfgPath)
		if err := viper.ReadInConfig(); err != nil {
			return errors.Wrapf(err, "failed reading AOC_CONFIG=%s", cfgPath)
		}
		return nil
	}

	for _, candidate := range candidateConfigPaths() {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			viper.SetConfigFile(candidate)
			if err := viper.ReadInConfig(); err != nil {
				return errors.Wrapf(err, "failed reading config %s", candidate)
			}
			return nil
		}
	}

	return nil
}

func candidateConfigPaths() []string {
	var candidates []string
	if cwd, err := os.Getwd(); err == nil {
		if repoRoot, err := workspace.FindRepoRoot(cwd); err == nil {
			candidates = append(candidates,
				filepath.Join(repoRoot, ".aoc.yaml"),
				filepath.Join(repoRoot, ".aoc.yml"),
			)
		}
	}

	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		candidates = append(candidates,
			filepath.Join(xdg, "aoc", "config.yaml"),
			filepath.Join(xdg, "aoc", "config.yml"),
		)
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates,
			filepath.Join(home, ".config", "aoc", "config.yaml"),
			filepath.Join(home, ".config", "aoc", "config.yml"),
			filepath.Join(home, ".aoc.yaml"),
			filepath.Join(home, ".aoc.yml"),
		)
	}

	return candidates
}

func defaultYearAndDay() (int, int) {
	year := time.Now().Year()
	day := days.DefaultDay()

	if cwd, err := os.Getwd(); err == nil {
		inferredYear, inferredDay := workspace.InferYearDay(cwd)
		if inferredYear > 0 {
			year = inferredYear
		}
		if inferredDay > 0 {
			day = inferredDay
		}
	}

	return year, day
}

func requireSessionCookie() error {
	if viper.GetString(consts.FlagSessionCookie) == "" {
		return errors.Errorf("required flag %q (or AOC_SESSION / .aoc.yaml) not set", consts.FlagSessionCookie)
	}
	return nil
}

func resolveRepoInputsDir(year int) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", errors.Wrap(err, "failed getting working directory")
	}
	repoRoot, err := workspace.FindRepoRoot(cwd)
	if err != nil {
		return "", err
	}
	return workspace.InputYearDir(repoRoot, year), nil
}

func resolveRepoPromptFile(year, day int, raw bool) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", errors.Wrap(err, "failed getting working directory")
	}
	repoRoot, err := workspace.FindRepoRoot(cwd)
	if err != nil {
		return "", err
	}
	return workspace.PromptFilePath(repoRoot, year, day, raw), nil
}

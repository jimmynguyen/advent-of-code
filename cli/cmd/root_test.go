package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func setupTestRootCmd(t *testing.T, subcmds ...*cobra.Command) *cobra.Command {
	t.Helper()
	viper.Reset()
	if _, ok := os.LookupEnv("AOC_CONFIG"); !ok {
		t.Setenv("AOC_CONFIG", "")
	}

	root := &cobra.Command{
		Use:           "aoc",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initViperConfig(cmd)
		},
	}
	for _, sub := range subcmds {
		root.AddCommand(sub)
	}
	root.PersistentFlags().StringP(consts.FlagSessionCookie, "s", "", "session cookie")
	return root
}

func createFakeRepoDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	solDir := filepath.Join(root, "solutions")
	if err := os.MkdirAll(solDir, 0755); err != nil {
		t.Fatalf("creating solutions dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(solDir, "challenge.py"), []byte("# stub\n"), 0644); err != nil {
		t.Fatalf("writing challenge.py: %v", err)
	}
	return root
}

func TestConfigPrecedence(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), ".aoc.yaml")
	if err := os.WriteFile(cfgPath, []byte("session: from-config\n"), 0600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	// 1. Config file supplies session when env and flag are unset.
	t.Setenv("AOC_CONFIG", cfgPath)
	root := setupTestRootCmd(t, &cobra.Command{
		Use: "check",
		RunE: func(cmd *cobra.Command, args []string) error {
			if got := viper.GetString(consts.FlagSessionCookie); got != "from-config" {
				t.Fatalf("session = %q, want from-config", got)
			}
			return nil
		},
	})
	root.SetArgs([]string{"check"})
	if err := root.Execute(); err != nil {
		t.Fatalf("config run failed: %+v", err)
	}

	// 2. AOC_SESSION overrides config file.
	t.Setenv("AOC_SESSION", "from-env")
	rootEnv := setupTestRootCmd(t, &cobra.Command{
		Use: "check",
		RunE: func(cmd *cobra.Command, args []string) error {
			if got := viper.GetString(consts.FlagSessionCookie); got != "from-env" {
				t.Fatalf("session = %q, want from-env", got)
			}
			return nil
		},
	})
	rootEnv.SetArgs([]string{"check"})
	if err := rootEnv.Execute(); err != nil {
		t.Fatalf("env override run failed: %v", err)
	}

	// 3. Explicit --session flag overrides both AOC_SESSION and config file.
	rootFlag := setupTestRootCmd(t, &cobra.Command{
		Use: "check",
		RunE: func(cmd *cobra.Command, args []string) error {
			if got := viper.GetString(consts.FlagSessionCookie); got != "from-flag" {
				t.Fatalf("session = %q, want from-flag", got)
			}
			return nil
		},
	})
	rootFlag.SetArgs([]string{"check", "-s", "from-flag"})
	if err := rootFlag.Execute(); err != nil {
		t.Fatalf("flag override run failed: %v", err)
	}
}

func TestConfigInvalidYAML(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), ".aoc.yaml")
	if err := os.WriteFile(cfgPath, []byte("session: [unclosed\n"), 0600); err != nil {
		t.Fatalf("writing invalid config: %v", err)
	}
	t.Setenv("AOC_CONFIG", cfgPath)

	root := setupTestRootCmd(t, &cobra.Command{Use: "check", RunE: func(cmd *cobra.Command, args []string) error { return nil }})
	root.SetArgs([]string{"check"})
	if err := root.Execute(); err == nil {
		t.Fatal("expected error for invalid config YAML")
	}
}

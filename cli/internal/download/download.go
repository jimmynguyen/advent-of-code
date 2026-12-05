package download

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/aocclient"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/jimmynguyen/advent-of-code/cli/internal/days"
	"github.com/spf13/viper"
)

// Options configures single-day and bulk puzzle input downloads.
type Options struct {
	BaseURL          string
	SessionCookie    string
	HTTPClient       *http.Client
	Delay            time.Duration
	OverrideExisting bool
	Raw              bool
}

// ParseDays parses a comma-separated list of days or inclusive ranges (e.g. "18-25" or "1-10,12-25")
// into a sorted, deduplicated slice of day numbers in [1, 25].
func ParseDays(spec string) ([]int, error) {
	return days.Parse(spec)
}

// Run downloads a single day's input using global Viper configuration.
func Run(
	ctx context.Context,
	year int,
	day int,
	filePath string,
) error {
	return RunDay(ctx, year, day, filePath, Options{})
}

// RunDay downloads a single day's input to filePath using the provided options.
func RunDay(
	ctx context.Context,
	year int,
	day int,
	filePath string,
	opts Options,
) error {
	_, err := downloadDay(ctx, year, day, filePath, opts)
	return err
}

// RunBulk downloads puzzle inputs for all specified days into outputDir as day{DD}.txt files.
func RunBulk(
	ctx context.Context,
	year int,
	days []int,
	outputDir string,
	opts Options,
) error {
	if len(days) == 0 {
		return errors.New("no days specified for bulk download")
	}

	for i, day := range days {
		filePath := filepath.Join(outputDir, fmt.Sprintf("day%02d.txt", day))
		downloaded, err := downloadDay(ctx, year, day, filePath, opts)
		if err != nil {
			return err
		}

		if downloaded && i < len(days)-1 && opts.Delay > 0 {
			timer := time.NewTimer(opts.Delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}

	return nil
}

func downloadDay(
	ctx context.Context,
	year int,
	day int,
	filePath string,
	opts Options,
) (bool, error) {
	if _, err := os.Stat(filePath); err == nil {
		if !opts.OverrideExisting {
			fmt.Printf("Skipping existing input for year=%d, day=%d at %s\n", year, day, filePath)
			return false, nil
		}
	} else if !os.IsNotExist(err) {
		return false, errors.Wrapf(err, "failed to check existing file: filePath=%s", filePath)
	}

	sessionCookie := opts.SessionCookie
	if sessionCookie == "" {
		sessionCookie = viper.GetString(consts.FlagSessionCookie)
	}

	client := aocclient.Client{
		BaseURL:       opts.BaseURL,
		SessionCookie: sessionCookie,
		HTTPClient:    opts.HTTPClient,
	}

	body, err := client.Get(ctx, fmt.Sprintf("/%d/day/%d/input", year, day))
	if err != nil {
		return false, errors.Wrap(err, "failed to download input")
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return false, errors.Wrapf(err, "failed to create parent directory: filePath=%s", filePath)
	}

	content := strings.TrimRight(string(body), "\r\n")
	if opts.Raw {
		content = string(body)
	}
	err = os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return false, errors.Wrapf(err, "failed to write response body to file: filePath=%s", filePath)
	}

	fmt.Printf("Successfully downloaded input for year=%d, day=%d to %s\n", year, day, filePath)

	return true, nil
}

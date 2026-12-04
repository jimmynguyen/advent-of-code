package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"github.com/spf13/viper"
)

const (
	minDay = 1
	maxDay = 25
)

// Options configures single-day and bulk puzzle input downloads.
type Options struct {
	BaseURL          string
	SessionCookie    string
	HTTPClient       *http.Client
	Delay            time.Duration
	OverrideExisting bool
}

// ParseDays parses a comma-separated list of days or inclusive ranges (e.g. "18-25" or "1-10,12-25")
// into a sorted, deduplicated slice of day numbers in [1, 25].
func ParseDays(spec string) ([]int, error) {
	trimmedSpec := strings.TrimSpace(spec)
	if trimmedSpec == "" {
		return nil, errors.New("days specification cannot be empty")
	}

	seen := make(map[int]struct{})
	for _, token := range strings.Split(trimmedSpec, ",") {
		part := strings.TrimSpace(token)
		if part == "" {
			return nil, errors.Errorf("invalid days specification %q: empty token", spec)
		}

		if strings.Contains(part, "-") {
			bounds := strings.Split(part, "-")
			if len(bounds) != 2 {
				return nil, errors.Errorf("invalid day range %q", part)
			}

			start, err := parseDayNumber(strings.TrimSpace(bounds[0]))
			if err != nil {
				return nil, errors.Wrapf(err, "invalid range start in %q", part)
			}
			end, err := parseDayNumber(strings.TrimSpace(bounds[1]))
			if err != nil {
				return nil, errors.Wrapf(err, "invalid range end in %q", part)
			}
			if start > end {
				return nil, errors.Errorf("invalid day range %q: start (%d) > end (%d)", part, start, end)
			}

			for d := start; d <= end; d++ {
				seen[d] = struct{}{}
			}
			continue
		}

		day, err := parseDayNumber(part)
		if err != nil {
			return nil, err
		}
		seen[day] = struct{}{}
	}

	days := make([]int, 0, len(seen))
	for d := range seen {
		days = append(days, d)
	}
	sort.Ints(days)
	return days, nil
}

func parseDayNumber(raw string) (int, error) {
	day, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.Wrapf(err, "invalid day %q", raw)
	}
	if day < minDay || day > maxDay {
		return 0, errors.Errorf("invalid day=%d. Valid range: [%d, %d]", day, minDay, maxDay)
	}
	return day, nil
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

	baseURL := strings.TrimRight(opts.BaseURL, "/")
	if baseURL == "" {
		baseURL = consts.AdventOfCodeURL
	}

	sessionCookie := opts.SessionCookie
	if sessionCookie == "" {
		sessionCookie = viper.GetString(consts.FlagSessionCookie)
	}

	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	url := fmt.Sprintf("%s/%d/day/%d/input", baseURL, year, day)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, errors.Wrapf(err, "failed to build request: url=%s", url)
	}

	request.AddCookie(&http.Cookie{
		Name:     "session",
		Value:    sessionCookie,
		Domain:   ".adventofcode.com",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
	})

	response, err := client.Do(request)
	if err != nil {
		return false, errors.Wrapf(err, "failed to download input: url=%s", url)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return false, errors.Wrapf(err, "failed to read response body: url=%s", url)
	}

	if response.StatusCode != http.StatusOK {
		return false, errors.Errorf("failed to download input: status=%d, url=%s, response=%v", response.StatusCode, url, response)
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return false, errors.Wrapf(err, "failed to create parent directory: filePath=%s", filePath)
	}

	err = os.WriteFile(filePath, []byte(strings.TrimSpace(string(body))), 0644)
	if err != nil {
		return false, errors.Wrapf(err, "failed to write response body to file: filePath=%s", filePath)
	}

	fmt.Printf("Successfully downloaded input for year=%d, day=%d to %s\n", year, day, filePath)

	return true, nil
}

package days

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-faster/errors"
)

const (
	MinYear = 2015
	MinDay  = 1
	MaxDay  = 25
)

// DefaultDay returns the current day of the month during December, or 0 otherwise.
func DefaultDay() int {
	now := time.Now()
	if now.Month() == 12 {
		return now.Day()
	}
	return 0
}

// ValidateYear ensures year is within [MinYear, currentYear].
func ValidateYear(year int) error {
	currentYear := time.Now().Year()
	if year < MinYear || year > currentYear {
		return errors.Errorf("invalid --year=%d. Valid range: [%d, %d]", year, MinYear, currentYear)
	}
	return nil
}

// ValidateDay ensures day is within [MinDay, MaxDay].
func ValidateDay(day int) error {
	if day < MinDay || day > MaxDay {
		return errors.Errorf("invalid --day=%d. Valid range: [%d, %d]", day, MinDay, MaxDay)
	}
	return nil
}

// Parse parses a comma-separated list of days or inclusive ranges (e.g. "18-25" or "1-10,12-25")
// into a sorted, deduplicated slice of day numbers in [1, 25].
func Parse(spec string) ([]int, error) {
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

	result := make([]int, 0, len(seen))
	for d := range seen {
		result = append(result, d)
	}
	sort.Ints(result)
	return result, nil
}

func parseDayNumber(raw string) (int, error) {
	day, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.Wrapf(err, "invalid day %q", raw)
	}
	if day < MinDay || day > MaxDay {
		return 0, errors.Errorf("invalid day=%d. Valid range: [%d, %d]", day, MinDay, MaxDay)
	}
	return day, nil
}

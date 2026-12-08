package window

import (
	"fmt"
	"time"
)

// Options defines the user-supplied time range flags.
type Options struct {
	Yesterday bool
	Date      string
	Days      int
	Since     string
	Until     string
}

// Range represents a resolved [From, To] time window.
type Range struct {
	From     time.Time
	To       time.Time
	Timezone string
}

// Resolve computes the [From, To] window in now's location.
func Resolve(now time.Time, opts Options) (Range, error) {
	loc := now.Location()
	tz := loc.String()

	if opts.Days < 0 {
		return Range{}, fmt.Errorf("--days must be a positive integer")
	}

	modeCount := 0
	if opts.Yesterday {
		modeCount++
	}
	if opts.Date != "" {
		modeCount++
	}
	if opts.Days > 0 {
		modeCount++
	}
	if opts.Since != "" || opts.Until != "" {
		modeCount++
	}
	if modeCount > 1 {
		return Range{}, fmt.Errorf("use only one of --yesterday, --date, --days, or --since/--until")
	}

	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	switch {
	case opts.Yesterday:
		from := startOfToday.AddDate(0, 0, -1)
		to := startOfToday.Add(-time.Nanosecond)
		return Range{From: from, To: to, Timezone: tz}, nil

	case opts.Date != "":
		d, err := time.ParseInLocation("2006-01-02", opts.Date, loc)
		if err != nil {
			return Range{}, fmt.Errorf("invalid --date %q (expected YYYY-MM-DD): %w", opts.Date, err)
		}
		from := d
		to := d.AddDate(0, 0, 1).Add(-time.Nanosecond)
		if to.After(now) && !from.After(now) {
			to = now
		}
		return Range{From: from, To: to, Timezone: tz}, nil

	case opts.Days > 0:
		from := startOfToday.AddDate(0, 0, -(opts.Days - 1))
		return Range{From: from, To: now, Timezone: tz}, nil

	case opts.Since != "" || opts.Until != "":
		var from, to time.Time
		var err error
		if opts.Since != "" {
			from, err = parseTimeArg(opts.Since, loc, false)
			if err != nil {
				return Range{}, fmt.Errorf("invalid --since %q: %w", opts.Since, err)
			}
		} else {
			from = startOfToday
		}
		if opts.Until != "" {
			to, err = parseTimeArg(opts.Until, loc, true)
			if err != nil {
				return Range{}, fmt.Errorf("invalid --until %q: %w", opts.Until, err)
			}
		} else {
			to = now
		}
		if from.After(to) {
			return Range{}, fmt.Errorf("--since (%s) cannot be after --until (%s)", from.Format(time.RFC3339), to.Format(time.RFC3339))
		}
		return Range{From: from, To: to, Timezone: tz}, nil

	default:
		return Range{From: startOfToday, To: now, Timezone: tz}, nil
	}
}

func parseTimeArg(raw string, loc *time.Location, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.In(loc), nil
	}
	if d, err := time.ParseInLocation("2006-01-02", raw, loc); err == nil {
		if endOfDay {
			return d.AddDate(0, 0, 1).Add(-time.Nanosecond), nil
		}
		return d, nil
	}
	return time.Time{}, fmt.Errorf("expected YYYY-MM-DD or RFC3339")
}

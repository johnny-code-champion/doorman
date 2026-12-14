package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/johnny-code-champion/doorman/internal/reading"
	"github.com/johnny-code-champion/doorman/internal/wire"
)

const (
	minWatchInterval = 5 * time.Second
	maxWatchInterval = time.Hour
)

type watchOptions struct {
	history     int
	interval    time.Duration
	changesOnly bool
	bell        bool
	json        bool
	format      string
	formatSet   bool
	help        bool
	version     bool
}

type readingFetcher interface {
	Fetch(int) (reading.Reading, error)
}

type watchState struct {
	occupancy bool
	people    int
}

func (s watchState) changed(next watchState) bool {
	return s.occupancy != next.occupancy || s.people != next.people
}

func stateOf(r reading.Reading) watchState {
	return watchState{occupancy: r.Occupancy, people: r.People}
}

func parseWatch(args []string) (watchOptions, error) {
	opts := watchOptions{history: 60, interval: 60 * time.Second}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			opts.json = true
		case a == "--format":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("missing value for --format")
			}
			i++
			opts.format = args[i]
			opts.formatSet = true
		case strings.HasPrefix(a, "--format="):
			opts.format = strings.TrimPrefix(a, "--format=")
			opts.formatSet = true
		case a == "--changes-only":
			opts.changesOnly = true
		case a == "--bell":
			opts.bell = true
		case a == "-h" || a == "--help":
			opts.help = true
		case a == "--version":
			opts.version = true
		case a == "--history" && i+1 < len(args):
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return opts, fmt.Errorf("invalid history: %s", args[i])
			}
			if n < 1 {
				n = 60
			}
			opts.history = n
		case strings.HasPrefix(a, "--history="):
			value := strings.TrimPrefix(a, "--history=")
			n, err := strconv.Atoi(value)
			if err != nil {
				return opts, fmt.Errorf("invalid history: %s", value)
			}
			if n < 1 {
				n = 60
			}
			opts.history = n
		case a == "--interval" && i+1 < len(args):
			i++
			d, err := time.ParseDuration(args[i])
			if err != nil {
				return opts, fmt.Errorf("invalid interval: %s", args[i])
			}
			if d < minWatchInterval || d > maxWatchInterval {
				return opts, fmt.Errorf("interval must be between %s and %s", minWatchInterval, maxWatchInterval)
			}
			opts.interval = d
		case strings.HasPrefix(a, "--interval="):
			value := strings.TrimPrefix(a, "--interval=")
			d, err := time.ParseDuration(value)
			if err != nil {
				return opts, fmt.Errorf("invalid interval: %s", value)
			}
			if d < minWatchInterval || d > maxWatchInterval {
				return opts, fmt.Errorf("interval must be between %s and %s", minWatchInterval, maxWatchInterval)
			}
			opts.interval = d
		case strings.HasPrefix(a, "-"):
			return opts, fmt.Errorf("unknown flag: %s", a)
		default:
			return opts, fmt.Errorf("unexpected argument: %s", a)
		}
	}
	if opts.json && opts.formatSet {
		return opts, fmt.Errorf("choose one of --format or --json")
	}
	return opts, nil
}

func runWatchCommand(args []string) int {
	opts, err := parseWatch(args)
	if err != nil {
		fmt.Fprintln(os.Stdout, "watch: "+err.Error())
		return 1
	}
	if opts.help {
		watchUsage()
		return 0
	}
	if opts.version {
		fmt.Println("doorman " + version)
		return 0
	}
	if opts.formatSet {
		if _, err := (reading.Reading{}).Format(opts.format, opts.history); err != nil {
			fmt.Fprintln(os.Stdout, "watch: "+err.Error())
			return 1
		}
	}

	base := os.Getenv("DOORMAN_API")
	if base == "" {
		base = "https://api.doorman.run"
	}
	c := wire.Client{
		Version: version,
		Base:    strings.TrimRight(base, "/"),
	}

	ticker := time.NewTicker(opts.interval)
	defer ticker.Stop()
	if err := watch(context.Background(), c, opts, ticker.C, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stdout, err)
		return 1
	}
	return 0
}

func watch(ctx context.Context, f readingFetcher, opts watchOptions, ticks <-chan time.Time, out, errOut io.Writer) error {
	var last watchState
	haveLast := false
	first := true

	for {
		r, err := f.Fetch(opts.history)
		if err != nil {
			fmt.Fprintln(errOut, err)
		} else {
			next := stateOf(r)
			changed := haveLast && last.changed(next)
			if first || !opts.changesOnly || changed {
				if !first && !opts.json && !opts.formatSet {
					fmt.Fprintln(out)
				}
				if err := writeReading(out, r, opts); err != nil {
					fmt.Fprintln(errOut, err)
				}
				if !first && opts.bell && changed {
					fmt.Fprint(errOut, "\a")
				}
			}
			last = next
			haveLast = true
			first = false
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticks:
		}
	}
}

func writeReading(w io.Writer, r reading.Reading, opts watchOptions) error {
	if opts.json {
		_, _ = w.Write(r.JSONLine())
		_, _ = io.WriteString(w, "\n")
		return nil
	}
	if opts.formatSet {
		out, err := r.Format(opts.format, opts.history)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, out)
		return nil
	}
	fmt.Fprintln(w, r.Human(opts.history))
	return nil
}

func watchUsage() {
	fmt.Print(`doorman watch - live office occupancy

usage: doorman watch [--history MINUTES] [--interval DURATION] [--changes-only] [--bell] [--json | --format TEMPLATE]

  --history N       minutes of history to include (default 60)
  --interval D      poll interval, 5s to 1h (default 60s)
  --changes-only    print only when occupancy or headcount changes
  --bell            ring the terminal bell when occupancy or headcount changes
  --json            print one JSON object per line
  --format F        print a one-line template using {{.Field}} tokens
  --version         print the version
  -h, --help        print this help
`)
}

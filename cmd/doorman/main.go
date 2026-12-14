package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	v "github.com/johnny-code-champion/doorman/internal/version"
	"github.com/johnny-code-champion/doorman/internal/wire"
)

const version = v.V

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 && args[0] == "watch" {
		return runWatchCommand(args[1:])
	}
	return runReading(args)
}

func runReading(args []string) int {
	history := 60
	jsonOut := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			jsonOut = true
		case a == "--history" && i+1 < len(args):
			i++
			if n, err := strconv.Atoi(args[i]); err == nil {
				history = n
			}
		case strings.HasPrefix(a, "--history="):
			if n, err := strconv.Atoi(strings.TrimPrefix(a, "--history=")); err == nil {
				history = n
			}
		case a == "--version":
			fmt.Println("doorman " + version)
			return 0
		case a == "-h" || a == "--help":
			usage()
			return 0
		}
	}
	if history < 1 {
		history = 60
	}

	base := os.Getenv("DOORMAN_API")
	if base == "" {
		base = "https://api.doorman.run"
	}
	c := wire.Client{
		Version: version,
		Base:    strings.TrimRight(base, "/"),
	}

	r, err := c.Fetch(history)
	if err != nil {
		fmt.Println(err)
		return 1
	}

	if jsonOut {
		_, _ = os.Stdout.Write(append(r.JSON(), '\n'))
		return 0
	}
	fmt.Println(r.Human(history))
	return 0
}

func usage() {
	fmt.Print(`doorman - office occupancy from the terminal

usage: doorman [--history MINUTES] [--json]
       doorman watch [--history MINUTES] [--interval DURATION] [--changes-only] [--bell] [--json]

  --history N   minutes of history to include (default 60)
  --json        print the raw reading as JSON
  --version     print the version

  watch         poll and print readings until interrupted
`)
}

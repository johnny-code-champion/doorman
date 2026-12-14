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
	history := 60
	jsonOut := false

	args := os.Args[1:]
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
			return
		case a == "-h" || a == "--help":
			usage()
			return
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
		os.Exit(1)
	}

	if jsonOut {
		_, _ = os.Stdout.Write(append(r.JSON(), '\n'))
		return
	}
	fmt.Println(r.Human(history))
}

func usage() {
	fmt.Print(`doorman - office occupancy from the terminal

usage: doorman [--history MINUTES] [--json]

  --history N   minutes of history to include (default 60)
  --json        print the raw reading as JSON
  --version     print the version
`)
}

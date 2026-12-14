// Package reading formats one office-presence reading.
package reading

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Sample is one point of the recent history.
type Sample struct {
	T     string `json:"t"`
	Count int    `json:"count"`
}

// Reading is one presence reading from the feed.
type Reading struct {
	Occupancy    bool     `json:"occupancy"`
	People       int      `json:"people"`
	LastActivity string   `json:"last_activity"`
	NoiseLevel   int      `json:"noise_level"`
	Updated      string   `json:"updated"`
	History      []Sample `json:"history"`
}

// Human renders the compact block printed by the CLI.
func (r Reading) Human(historyMinutes int) string {
	var b strings.Builder
	b.WriteString("office: ")
	if r.Occupancy {
		b.WriteString(fmt.Sprintf("occupied - %d in", r.People))
	} else {
		b.WriteString("empty - nobody in")
	}
	if r.LastActivity != "" {
		b.WriteString(", last activity " + r.LastActivity)
	}
	b.WriteString("\nnoise: " + strconv.Itoa(r.NoiseLevel) + "/100")
	b.WriteString("\n" + windowLabel(historyMinutes) + ": " + bars(r.History, historyMinutes))
	if t, err := time.Parse(time.RFC3339, r.Updated); err == nil {
		b.WriteString("\nupdated: " + t.Local().Format("15:04"))
	} else if r.Updated != "" {
		b.WriteString("\nupdated: " + r.Updated)
	}
	return b.String()
}

var bar = [...]rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

func windowLabel(minutes int) string {
	if minutes <= 60 {
		return "last hour"
	}
	if minutes%60 == 0 {
		return fmt.Sprintf("last %dh", minutes/60)
	}
	return fmt.Sprintf("last %dm", minutes)
}

func bars(hist []Sample, minutes int) string {
	if len(hist) == 0 {
		return "no history yet"
	}
	top := 0
	for _, s := range hist {
		c := s.Count
		if c < 0 {
			c = 0
		}
		if c > top {
			top = c
		}
	}
	if top == 0 {
		if minutes <= 60 {
			return "nobody all hour"
		}
		return "nobody in range"
	}
	var b strings.Builder
	for _, s := range hist {
		c := s.Count
		if c < 0 {
			c = 0
		}
		i := int(float64(c) * float64(len(bar)-1) / float64(top))
		if i < 0 {
			i = 0
		}
		if i >= len(bar) {
			i = len(bar) - 1
		}
		b.WriteRune(bar[i])
	}
	return b.String()
}

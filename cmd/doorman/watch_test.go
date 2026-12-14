package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johnny-code-champion/doorman/internal/reading"
)

type fakeResult struct {
	r   reading.Reading
	err error
}

type fakeFetcher struct {
	mu     sync.Mutex
	seq    []fakeResult
	calls  int
	called chan int
}

func (f *fakeFetcher) Fetch(int) (reading.Reading, error) {
	f.mu.Lock()
	i := f.calls
	f.calls++
	f.mu.Unlock()
	if f.called != nil {
		f.called <- f.calls
	}
	if i >= len(f.seq) {
		return reading.Reading{}, errors.New("unexpected fetch")
	}
	return f.seq[i].r, f.seq[i].err
}

func TestParseWatch(t *testing.T) {
	opts, err := parseWatch([]string{"--history", "120", "--interval", "30s", "--changes-only", "--bell", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.history != 120 || opts.interval != 30*time.Second || !opts.changesOnly || !opts.bell || !opts.json {
		t.Fatalf("opts = %+v", opts)
	}
}

func TestParseWatchDefaults(t *testing.T) {
	opts, err := parseWatch(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.history != 60 || opts.interval != 60*time.Second || opts.changesOnly || opts.bell || opts.json {
		t.Fatalf("opts = %+v", opts)
	}
}

func TestParseWatchInvalidInterval(t *testing.T) {
	for _, value := range []string{"1s", "2h", "soon"} {
		if _, err := parseWatch([]string{"--interval", value}); err == nil {
			t.Fatalf("interval %q accepted", value)
		}
	}
}

func TestParseWatchUnknownFlag(t *testing.T) {
	if _, err := parseWatch([]string{"--nope"}); err == nil {
		t.Fatal("unknown flag accepted")
	}
}

func TestWatchChangesOnly(t *testing.T) {
	f := &fakeFetcher{
		seq: []fakeResult{
			{r: reading.Reading{}},
			{r: reading.Reading{}},
			{r: reading.Reading{Occupancy: true, People: 2}},
			{r: reading.Reading{Occupancy: true, People: 2}},
		},
		called: make(chan int),
	}
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- watch(ctx, f, watchOptions{history: 60, changesOnly: true}, ticks, &out, &errOut)
	}()

	for i := 0; i < 4; i++ {
		if got := <-f.called; got != i+1 {
			t.Fatalf("call = %d want %d", got, i+1)
		}
		if i < 3 {
			ticks <- time.Now()
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "office:"); got != 2 {
		t.Fatalf("printed %d readings:\n%s", got, out.String())
	}
}

func TestWatchBellOnChange(t *testing.T) {
	f := &fakeFetcher{
		seq: []fakeResult{
			{r: reading.Reading{}},
			{r: reading.Reading{Occupancy: true, People: 1}},
			{r: reading.Reading{Occupancy: true, People: 1}},
		},
		called: make(chan int),
	}
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- watch(ctx, f, watchOptions{history: 60, bell: true}, ticks, &out, &errOut)
	}()

	for i := 0; i < 3; i++ {
		<-f.called
		if i < 2 {
			ticks <- time.Now()
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "office:"); got != 3 {
		t.Fatalf("printed %d readings", got)
	}
	if errOut.String() != "\a" {
		t.Fatalf("bell = %q", errOut.String())
	}
}

func TestWatchJSONLine(t *testing.T) {
	f := &fakeFetcher{
		seq:    []fakeResult{{r: reading.Reading{Occupancy: true, People: 1}}},
		called: make(chan int),
	}
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- watch(ctx, f, watchOptions{history: 60, json: true}, ticks, &out, &errOut)
	}()

	<-f.called
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSuffix(out.String(), "\n")
	if strings.Contains(line, "\n") {
		t.Fatalf("output is not one line: %q", out.String())
	}
	var r reading.Reading
	if err := json.Unmarshal([]byte(line), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Occupancy || r.People != 1 {
		t.Fatalf("reading = %+v", r)
	}
}

func TestWatchErrorRecovery(t *testing.T) {
	f := &fakeFetcher{
		seq: []fakeResult{
			{err: errors.New("feed: status 503")},
			{r: reading.Reading{}},
		},
		called: make(chan int),
	}
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- watch(ctx, f, watchOptions{history: 60, changesOnly: true}, ticks, &out, &errOut)
	}()

	<-f.called
	ticks <- time.Now()
	<-f.called
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut.String(), "feed: status 503") {
		t.Fatalf("error missing:\n%s", errOut.String())
	}
	if got := strings.Count(out.String(), "office:"); got != 1 {
		t.Fatalf("printed %d readings", got)
	}
}

func TestParseWatchFormat(t *testing.T) {
	opts, err := parseWatch([]string{"--format", "{{.Status}} {{.People}}"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.formatSet || opts.format != "{{.Status}} {{.People}}" || opts.json {
		t.Fatalf("opts = %+v", opts)
	}
	if _, err := parseWatch([]string{"--json", "--format", "{{.Status}}"}); err == nil {
		t.Fatal("json + format accepted")
	}
}

func TestWatchFormat(t *testing.T) {
	f := &fakeFetcher{
		seq: []fakeResult{
			{r: reading.Reading{}},
			{r: reading.Reading{Occupancy: true, People: 2}},
		},
		called: make(chan int),
	}
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- watch(ctx, f, watchOptions{history: 60, changesOnly: true, format: "{{.Status}}/{{.People}}", formatSet: true}, ticks, &out, &errOut)
	}()

	<-f.called
	ticks <- time.Now()
	<-f.called
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "out/0\nin/2\n" {
		t.Fatalf("output = %q", got)
	}
}

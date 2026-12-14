package reading

import (
	"strings"
	"testing"
	"time"
)

func TestFormatFields(t *testing.T) {
	updated := "2026-12-14T14:32:00Z"
	r := Reading{
		Occupancy: true, People: 3, LastActivity: "2m ago",
		NoiseLevel: 42, Updated: updated,
		History: []Sample{{T: "14:25", Count: 1}, {T: "14:30", Count: 2}},
	}
	got, err := r.Format("{{.Status}} {{.People}} {{.Noise}} {{.LastActivity}} {{.Timestamp}} {{.Window}}", 60)
	if err != nil {
		t.Fatal(err)
	}
	want := "in 3 42 2m ago " + updated + " last hour"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	local, _ := time.Parse(time.RFC3339, updated)
	got, err = r.Format("{{.Updated}}", 60)
	if err != nil {
		t.Fatal(err)
	}
	if got != local.Local().Format("15:04") {
		t.Fatalf("updated = %q", got)
	}

	got, err = r.Format("x {{.History}} y", 60)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "x ") || !strings.HasSuffix(got, " y") {
		t.Fatalf("history = %q", got)
	}
}

func TestFormatEmptyHistory(t *testing.T) {
	got, err := (Reading{}).Format("{{.History}}", 60)
	if err != nil {
		t.Fatal(err)
	}
	if got != "no history yet" {
		t.Fatalf("history = %q", got)
	}
}

func TestFormatEmpty(t *testing.T) {
	got, err := (Reading{}).Format("", 60)
	if err != nil || got != "" {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestFormatUnknownField(t *testing.T) {
	if _, err := (Reading{}).Format("{{.Nope}}", 60); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestFormatMalformed(t *testing.T) {
	if _, err := (Reading{}).Format("{{.Status", 60); err == nil {
		t.Fatal("malformed format accepted")
	}
}

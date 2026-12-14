package reading

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestJSONRoundTrip(t *testing.T) {
	want := Reading{
		Occupancy: true, People: 2, LastActivity: `a"b`, NoiseLevel: 3,
		Updated: "2026-12-14T00:00:00Z",
		History: []Sample{{T: "13:00", Count: 1}, {T: "13:05", Count: 0}},
	}
	data := want.JSON()
	if !json.Valid(data) {
		t.Fatalf("invalid json: %s", data)
	}
	var got Reading
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestJSONLine(t *testing.T) {
	want := Reading{
		Occupancy: true, People: 2, LastActivity: `a"b`, NoiseLevel: 3,
		Updated: "2026-12-14T00:00:00Z",
		History: []Sample{{T: "13:00", Count: 1}, {T: "13:05", Count: 0}},
	}
	data := want.JSONLine()
	if !json.Valid(data) {
		t.Fatalf("invalid json: %s", data)
	}
	if bytes.Contains(data, []byte("\n")) {
		t.Fatalf("line contains newline: %s", data)
	}
	var got Reading
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestParseNullHistory(t *testing.T) {
	r, err := Parse([]byte(`{"occupancy":false,"people":0,"last_activity":"","noise_level":0,"updated":"","history":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.History != nil {
		t.Fatalf("history = %#v", r.History)
	}
	if string(r.JSON()) == "" {
		t.Fatal("empty json")
	}
}

func TestParseEscapes(t *testing.T) {
	r, err := Parse([]byte(`{"occupancy":true,"people":1,"last_activity":"a\"b\u00e9","noise_level":2,"updated":"x","history":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.LastActivity != "a\"bé" {
		t.Fatalf("activity = %q", r.LastActivity)
	}
	if r.History == nil || len(r.History) != 0 {
		t.Fatalf("history = %#v", r.History)
	}
}

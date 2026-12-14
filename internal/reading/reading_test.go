package reading

import "testing"

func TestWindowLabel(t *testing.T) {
	cases := map[int]string{15: "last hour", 60: "last hour", 120: "last 2h", 90: "last 90m"}
	for in, want := range cases {
		if got := windowLabel(in); got != want {
			t.Fatalf("windowLabel(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestBars(t *testing.T) {
	if got := bars(nil, 60); got != "no history yet" {
		t.Fatalf("empty = %q", got)
	}
	if got := bars([]Sample{{Count: 0}}, 360); got != "nobody in range" {
		t.Fatalf("zero = %q", got)
	}
}

func TestBarsMalformedCounts(t *testing.T) {
	if got := bars([]Sample{{Count: -5}, {Count: 1}}, 60); got != "▁█" {
		t.Fatalf("negative = %q", got)
	}
	if got := bars([]Sample{{Count: -5}, {Count: -1}}, 60); got != "nobody all hour" {
		t.Fatalf("all negative = %q", got)
	}
	huge := int(^uint(0) >> 1)
	if got := bars([]Sample{{Count: 1}, {Count: huge}}, 60); len([]rune(got)) != 2 {
		t.Fatalf("huge = %q", got)
	}
}

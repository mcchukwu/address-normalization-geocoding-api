package main

import (
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	values := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
	}
	cases := []struct {
		p    float64
		want time.Duration
	}{
		{0, 10 * time.Millisecond},
		{0.5, 30 * time.Millisecond},
		{0.95, 50 * time.Millisecond},
		{1, 50 * time.Millisecond},
	}
	for _, c := range cases {
		if got := percentile(values, c.p); got != c.want {
			t.Errorf("percentile(%v): got %v want %v", c.p, got, c.want)
		}
	}
	if got := percentile(nil, 0.5); got != 0 {
		t.Errorf("empty: got %v", got)
	}
}

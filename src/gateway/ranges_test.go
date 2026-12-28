package main

import (
	"slices"
	"testing"
)

func TestRanges(t *testing.T) {
	for name, test := range map[string]struct {
		added    []span
		expected ranges
		covers   bool
	}{
		"nothing":       {nil, nil, false},
		"everything":    {[]span{{0, 10}}, ranges{{0, 10}}, true},
		"in order":      {[]span{{0, 4}, {4, 10}}, ranges{{0, 10}}, true},
		"out of order":  {[]span{{7, 10}, {0, 3}, {3, 7}}, ranges{{0, 10}}, true},
		"overlapping":   {[]span{{0, 6}, {4, 10}, {2, 3}}, ranges{{0, 10}}, true},
		"hole":          {[]span{{0, 4}, {5, 10}}, ranges{{0, 4}, {5, 10}}, false},
		"end missing":   {[]span{{0, 9}}, ranges{{0, 9}}, false},
		"start missing": {[]span{{1, 10}}, ranges{{1, 10}}, false},
		"empty spans":   {[]span{noBytes, {5, 5}}, nil, false},
	} {
		var r ranges
		for _, one := range test.added {
			r = r.with(one)
		}
		if !slices.Equal(r, test.expected) || r.covers(10) != test.covers {
			t.Errorf("%s: got %v, %v", name, r, r.covers(10))
		}
		value, err := r.Value()
		var read ranges
		if err != nil || read.Scan(value) != nil || !slices.Equal(read, r) {
			t.Errorf("%s: %v was stored as %v, %v", name, r, value, err)
		}
	}
	var many ranges
	for i := range int64(2 * maxRanges) {
		many = many.with(span{2 * i, 2*i + 1})
	}
	if len(many) != maxRanges {
		t.Errorf("%d ranges are kept", len(many))
	}
}

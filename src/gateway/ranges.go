package main

import (
	"cmp"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"slices"
)

// maxRanges limits what one file can take in the database. A download manager uses a few dozen ranges.
const maxRanges = 1000

// span is a part of a file: its first byte, and the byte after its last one.
type span [2]int64

// ranges is a set of bytes: sorted spans that do not touch each other.
type ranges []span

// with returns the set after the addition of a span.
func (r ranges) with(added span) ranges {
	if added[0] >= added[1] {
		return r
	}
	sorted := append(slices.Clone(r), added)
	slices.SortFunc(sorted, func(a, b span) int { return cmp.Compare(a[0], b[0]) })
	merged := sorted[:1]
	for _, next := range sorted[1:] {
		if last := &merged[len(merged)-1]; next[0] <= last[1] {
			last[1] = max(last[1], next[1])
		} else {
			merged = append(merged, next)
		}
	}
	if len(merged) > maxRanges {
		return r
	}
	return merged
}

// covers tells whether the set contains every byte of a file.
func (r ranges) covers(size int64) bool {
	return size == 0 || len(r) == 1 && r[0][0] == 0 && r[0][1] >= size
}

// Value and Scan store the set in the database.
func (r ranges) Value() (driver.Value, error) {
	if r == nil {
		return "[]", nil
	}
	text, err := json.Marshal([]span(r))
	return string(text), err
}

func (r *ranges) Scan(value any) error {
	text, ok := value.(string)
	if !ok {
		return errors.New("a set of ranges is not a text")
	}
	return json.Unmarshal([]byte(text), (*[]span)(r))
}

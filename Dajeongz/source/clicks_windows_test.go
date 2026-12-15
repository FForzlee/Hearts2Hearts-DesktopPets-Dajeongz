package main

import (
	"testing"
	"time"
)

func TestTripleClick(t *testing.T) {
	for _, tc := range []struct {
		name, targets string
		times         []int
		wantAt        int
	}{
		{"kong", "KKKKK", []int{0, 100, 200, 300, 400}, 3},
		{"stell at interval limit", "SSS", []int{0, 500, 1000}, 3},
		{"alternating", "KSKSK", []int{0, 10, 20, 30, 40}, 0},
		{"switch", "KKSSS", []int{0, 10, 20, 30, 40}, 5},
		{"timeout", "KKKKK", []int{0, 100, 601, 700, 800}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var seq clickSequence
			for i, target := range tc.targets {
				p := &kong
				if target == 'S' {
					p = &stell
				}
				if got := seq.record(p, time.UnixMilli(int64(tc.times[i])), 500*time.Millisecond); got != (i+1 == tc.wantAt) {
					t.Fatalf("click %d: hide = %v", i+1, got)
				}
			}
		})
	}
}

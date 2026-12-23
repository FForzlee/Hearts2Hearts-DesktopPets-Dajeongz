package main

import "testing"

func TestStartupVisibility(t *testing.T) {
	if !kong.visible() || stell.visible() {
		t.Fatalf("startup visibility: KONG=%t, STELLNYANG=%t", kong.visible(), stell.visible())
	}
}

func TestRecoverDisplayPositions(t *testing.T) {
	primary := rect{0, 0, 1200, 900}
	secondary := rect{-1200, -80, 0, 820}
	primaryOnly := func(point) rect { return primary }
	both := func(p point) rect {
		if p.x < 0 {
			return secondary
		}
		return primary
	}
	for _, tc := range []struct {
		name             string
		cached, os, want point
		areaAt           func(point) rect
	}{
		{"unaffected secondary", point{-800, 200}, point{-800, 200}, point{-800, 200}, both},
		{"spanning the seam", point{-80, 200}, point{-80, 200}, point{-80, 200}, both},
		{"removed secondary", point{-800, 200}, point{-800, 200}, point{0, 200}, primaryOnly},
		{"Windows already moved the window", point{-800, 200}, point{450, 320}, point{450, 320}, primaryOnly},
		{"work area shrank", point{100, 710}, point{100, 710}, point{100, 692}, primaryOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := recoverPosition(tc.cached, tc.os, tc.areaAt).target; got != tc.want {
				t.Fatalf("target = %v, want %v", got, tc.want)
			}
		})
	}
	lead := recoverPosition(point{1500, 300}, point{1500, 300}, primaryOnly)
	other := recoverPosition(point{1660, 340}, point{1660, 340}, primaryOnly)
	a, b := fitLockedPair(lead, other, primaryOnly)
	if a != (point{848, 300}) || b != (point{1008, 340}) {
		t.Errorf("locked staggered pair = %v, %v", a, b)
	}
	lead = recoverPosition(point{100, 300}, point{100, 300}, both)
	other = recoverPosition(point{-2300, 340}, point{-2300, 340}, both)
	a, b = fitLockedPair(lead, other, both)
	if a != lead.original || b != (point{-1200, 340}) {
		t.Errorf("pair exceeds one screen = %v, %v", a, b)
	}
}

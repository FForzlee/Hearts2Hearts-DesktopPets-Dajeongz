package main

import "testing"

func TestEdgeTargets(t *testing.T) {
	// A display left of the primary, with a taskbar on its left edge.
	area := rect{-1872, -120, 0, 960}
	for _, tc := range []struct {
		name                 string
		raw, companion, want point
	}{
		{"top left", point{-1910, -150}, point{}, point{-1860, -108}},
		{"top right", point{-205, -92}, point{}, point{-204, -108}},
		{"middle left", point{-1910, 284}, point{}, point{-1860, 316}},
		{"middle right", point{-236, 348}, point{}, point{-204, 316}},
		{"middle left dragging lower pet", point{-1670, 344}, point{-160, -96}, point{-1700, 364}},
		{"middle right dragging upper pet", point{-370, 290}, point{160, 96}, point{-364, 268}},
		{"bottom left", point{-1830, 700}, point{}, point{-1860, 728}},
		{"bottom right", point{-230, 750}, point{}, point{-204, 728}},
		{"drag left pet", point{-390, 620}, point{160, 96}, point{-364, 632}},
		{"drag right pet", point{-230, 716}, point{-160, -96}, point{-204, 728}},
		{"companion above and left", point{-1700, -8}, point{-160, -96}, point{-1700, -12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var drag edgeDrag
			got := drag.move(tc.raw, tc.companion, area)
			if got != tc.want || drag.held.area != area {
				t.Fatalf("snap = %v, held area = %v; want %v on %v", got, drag.held.area, tc.want, area)
			}
		})
	}
}

func TestMiddleDrag(t *testing.T) {
	area := rect{0, 0, 1200, 900}
	for _, side := range []struct{ x, inward int32 }{{12, 1}, {996, -1}} {
		for _, dy := range []int32{-1, 1} {
			pos := func(x, y int32) point { return point{side.x + side.inward*x, 346 + dy*y} }
			var drag edgeDrag
			drag.begin(pos(100, 100), point{}, area)
			for _, step := range []struct {
				raw, want point
				snapped   bool
			}{
				{pos(0, 33), pos(0, 33), false},
				{pos(33, 0), pos(33, 0), false},
				{pos(32, 32), pos(0, 0), true},
				{pos(0, -48), pos(0, 0), true},
				{pos(0, 48), pos(0, 0), true},
				{pos(0, 49), pos(0, 1), false},
				{pos(0, 60), pos(0, 12), false},
				{pos(0, 57), pos(0, 9), false},
				{pos(0, 56), pos(0, 0), true},
			} {
				got := drag.move(step.raw, point{}, area)
				if got != step.want || (drag.held.area == area) != step.snapped {
					t.Fatalf("target %v, raw %v: got %v, held %v; want %v, snapped %t", pos(0, 0), step.raw, got, drag.held, step.want, step.snapped)
				}
			}
			drag.begin(pos(0, 0), point{}, area)
			if got := drag.move(pos(49, 20), point{}, area); got != pos(1, 0) {
				t.Fatalf("horizontal release from %v: got %v, want %v", pos(0, 0), got, pos(1, 0))
			}
		}
	}
}

func TestCornerDrag(t *testing.T) {
	area := rect{0, 0, 1200, 900}
	var drag edgeDrag
	for _, step := range []struct {
		name      string
		raw, want point
		snapped   bool
	}{
		{"along top edge", point{500, -10}, point{500, -10}, false},
		{"one pixel outside entry", point{45, 44}, point{45, 44}, false},
		{"enter at 32", point{44, 44}, point{12, 12}, true},
		{"hold at 48", point{60, 60}, point{12, 12}, true},
		{"release horizontally at 49", point{61, 39}, point{13, 12}, false},
		{"keep moving inside entry zone", point{72, 42}, point{24, 15}, false},
		{"three pixels of jitter", point{69, 42}, point{21, 15}, false},
		{"four pixels back toward corner", point{68, 42}, point{12, 12}, true},
		{"fast drag past both near edges", point{-85, -110}, point{12, 12}, true},
		{"fast drag into opposite corner", point{1090, 790}, point{996, 668}, true},
	} {
		got := drag.move(step.raw, point{}, area)
		if got != step.want || (drag.held.area == area) != step.snapped {
			t.Fatalf("%s: snap = %v, held area = %v; want %v, snapped %v", step.name, got, drag.held.area, step.want, step.snapped)
		}
	}
}

func TestDragAwayFromEachCorner(t *testing.T) {
	area := rect{-1200, -200, 0, 700}
	for _, mode := range []struct {
		name                     string
		offset                   point
		left, top, right, bottom int32
	}{
		{"single pet", point{}, -1188, -188, -204, 468},
		{"drag rear pet of staggered locked pair", point{-160, 40}, -1028, -188, -204, 428},
	} {
		for _, corner := range []struct{ x, y, sx, sy int32 }{
			{mode.left, mode.top, 1, 1}, {mode.right, mode.top, -1, 1},
			{mode.left, mode.bottom, 1, -1}, {mode.right, mode.bottom, -1, -1},
		} {
			pos := func(x, y int32) point { return point{corner.x + corner.sx*x, corner.y + corner.sy*y} }
			var drag edgeDrag
			drag.begin(pos(0, 0), mode.offset, area)
			for _, step := range []struct {
				name      string
				raw, want point
				snapped   bool
			}{
				{"held", pos(48, 48), pos(0, 0), true},
				{"release", pos(38, 49), pos(0, 1), false},
				{"follow pointer diagonally", pos(42, 57), pos(4, 9), false},
				{"leave entry zone", pos(54, 81), pos(16, 33), false},
				{"re-enter at its boundary", pos(54, 80), pos(0, 0), true},
			} {
				got := drag.move(step.raw, mode.offset, area)
				if got != step.want || (drag.held.area == area) != step.snapped {
					t.Fatalf("%s at %v %s: got %v, held %v; want %v, snapped %t", mode.name, pos(0, 0), step.name, got, drag.held, step.want, step.snapped)
				}
			}
		}
	}
}

func TestCornerReturnAfterTurn(t *testing.T) {
	area := rect{0, 0, 1200, 900}
	var drag edgeDrag
	drag.begin(point{12, 12}, point{}, area)
	for _, step := range []struct {
		name      string
		raw, want point
		snapped   bool
	}{
		{"release horizontally", point{61, 12}, point{13, 12}, false},
		{"turn and keep going vertically", point{61, 32}, point{13, 32}, false},
		{"continue away despite horizontal jitter", point{57, 39}, point{9, 39}, false},
		{"three pixels back vertically", point{57, 36}, point{9, 36}, false},
		{"four pixels back vertically", point{57, 35}, point{12, 12}, true},
	} {
		got := drag.move(step.raw, point{}, area)
		if got != step.want || (drag.held.area == area) != step.snapped {
			t.Fatalf("%s: position %v, held %v; want %v, snapped %t", step.name, got, drag.held, step.want, step.snapped)
		}
	}
}

func TestRegrabInsideCornerEntryZone(t *testing.T) {
	area := rect{0, 0, 1200, 900}
	const homeX, homeY = 12, 668 // Bottom-left target in this work area.
	for _, offset := range []point{{}, {160, 0}} {
		var drag edgeDrag
		drag.begin(point{homeX, homeY}, offset, area)
		released := drag.move(point{homeX + 70, homeY}, offset, area)
		if released != (point{homeX + 22, homeY}) {
			t.Fatalf("release moved to %v", released)
		}
		drag.begin(released, offset, area)
		for _, step := range []struct {
			dx, wantDX int32
			snapped    bool
		}{{4, 26, false}, {1, 23, false}, {0, 0, true}} {
			raw := point{released.x + step.dx, released.y}
			got := drag.move(raw, offset, area)
			if got != (point{homeX + step.wantDX, homeY}) || (drag.held.area == area) != step.snapped {
				t.Fatalf("offset %v regrab at %v: got %v, held %v; want dx %d, snapped %t", offset, raw, got, drag.held, step.wantDX, step.snapped)
			}
		}
	}
}

func TestReleaseAfterPushingCursorIntoCorner(t *testing.T) {
	area := rect{-1200, 0, 0, 900}
	for _, corner := range []struct{ x, y, sx, sy int32 }{
		{-1188, 12, 1, 1}, {-204, 12, -1, 1},
		{-1188, 668, 1, -1}, {-204, 668, -1, -1},
	} {
		pos := func(x, y int32) point { return point{corner.x + corner.sx*x, corner.y + corner.sy*y} }
		for _, extraPush := range []int32{0, 20} {
			var drag edgeDrag
			drag.begin(pos(140, 140), point{}, area)
			// A center grip lets the raw window position overshoot the target
			// before the pointer touches the physical edge of the screen.
			drag.move(pos(-108+extraPush, -80+extraPush), point{}, area)
			if extraPush != 0 {
				drag.move(pos(-108, -80), point{}, area)
			}
			for _, step := range []struct {
				raw, want point
				snapped   bool
			}{
				{pos(-108+48, -80+30), pos(0, 0), true},
				{pos(-108+49, -80+30), pos(1, 0), false},
				{pos(-108+57, -80+35), pos(9, 5), false},
			} {
				got := drag.move(step.raw, point{}, area)
				if got != step.want || (drag.held.area == area) != step.snapped {
					t.Fatalf("corner %v, extra push %d, raw %v: got %v, held %v; want %v, snapped %t", pos(0, 0), extraPush, step.raw, got, drag.held, step.want, step.snapped)
				}
			}
		}
	}
}

func TestFastDiagonalRelease(t *testing.T) {
	area := rect{0, 0, 1200, 900}
	var drag edgeDrag
	drag.begin(point{12, 12}, point{}, area)
	if got := drag.move(point{90, 72}, point{}, area); got != (point{42, 24}) {
		t.Fatalf("fast drag by (78, 60) moved to %v, want (42, 24)", got)
	}
	if got := drag.move(point{94, 80}, point{}, area); got != (point{46, 32}) {
		t.Fatalf("following drag by (4, 8) moved to %v, want (46, 32)", got)
	}
}

func TestCornerDragAcrossMonitors(t *testing.T) {
	left, right := rect{-1200, 0, 0, 900}, rect{0, 0, 1200, 900}
	var drag edgeDrag
	drag.begin(point{-204, 668}, point{}, left)
	drag.move(point{-170, 655}, point{}, left)
	// Forty pixels inside the new monitor's top-left target cannot inherit a hold.
	if got := drag.move(point{86, 39}, point{}, right); got != (point{52, 52}) || drag.held.area != (rect{}) {
		t.Fatalf("crossing while held: position %v, held %v", got, drag.held)
	}
	if got := drag.move(point{78, 31}, point{}, right); got != (point{12, 12}) || drag.held.area != right {
		t.Fatalf("new monitor did not engage at 32px: position %v, held %v", got, drag.held)
	}

	drag.begin(point{12, 12}, point{}, right)
	drag.move(point{61, 12}, point{}, right)
	if got := drag.move(point{-1200, 12}, point{}, left); got != (point{-1188, 12}) || drag.held.area != left {
		t.Fatalf("release suppression crossed monitors: position %v, held %v", got, drag.held)
	}
}

func TestCompactCornerTargets(t *testing.T) {
	// A diagonally staggered pair occupies 352 by 304 pixels.
	companion := point{160, 96}
	for _, tc := range []struct {
		name     string
		area     rect
		topLeft  point
		botRight point
	}{
		{"exact fit", rect{50, 30, 402, 334}, point{50, 30}, point{50, 30}},
		{"five pixels spare both ways", rect{50, 30, 407, 339}, point{52, 31}, point{53, 31}},
		{"full margins", rect{50, 30, 430, 374}, point{62, 42}, point{66, 46}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, drag := range []struct{ raw, want point }{
				{point{tc.area.left, tc.area.top}, tc.topLeft},
				{point{tc.area.right, tc.area.bottom}, tc.botRight},
			} {
				var gesture edgeDrag
				got := gesture.move(drag.raw, companion, tc.area)
				if got != drag.want || gesture.held.area != tc.area {
					t.Fatalf("drag at %v: snap = %v, held area = %v; want %v on %v", drag.raw, got, gesture.held.area, drag.want, tc.area)
				}
			}
		})
	}
}

func TestGroupTooLargeForMonitor(t *testing.T) {
	raw, area := point{5, 6}, rect{0, 0, 800, 600}
	for _, companion := range []point{{1000, 0}, {0, -500}} {
		drag := edgeDrag{held: edgeSnap{area: area}}
		got := drag.move(raw, companion, area)
		if got != raw || drag.held != (edgeSnap{}) {
			t.Fatalf("unplaceable group with offset %v snapped: %v, %v", companion, got, drag.held)
		}
	}
}

func TestLowerLeftPairPlacement(t *testing.T) {
	for _, tc := range []struct {
		name        string
		area        rect
		kong, stell point
	}{
		{"negative coordinates and left taskbar", rect{-1872, -120, 0, 960},
			point{-1860, 728}, point{-1700, 728}},
		{"narrow secondary display", rect{-300, 40, 0, 250},
			point{-300, 40}, point{-192, 40}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kong, stell := tc.area.pairAtCorner(edgeSnap{row: snapBottom})
			if kong != tc.kong || stell != tc.stell {
				t.Errorf("lower-left pair = %v, %v; want %v, %v", kong, stell, tc.kong, tc.stell)
			}
		})
	}
}

func TestStartAtRightMiddle(t *testing.T) {
	for _, tc := range []struct {
		area rect
		want point
	}{
		{rect{0, 0, 1920, 1040}, point{1716, 416}},
		{rect{-1872, -120, 0, 960}, point{-204, 316}},
		{rect{0, 41, 1600, 1000}, point{1396, 416}},
		{rect{-300, 40, 0, 250}, point{-204, 41}},
	} {
		if got := tc.area.startingSingle(); got != tc.want {
			t.Errorf("area %v: startup = %v, want %v", tc.area, got, tc.want)
		}
	}
}

func TestResetPositions(t *testing.T) {
	for _, tc := range []struct {
		area                rect
		kong, stell, single point
	}{
		{rect{0, 0, 1920, 1040}, point{1556, 808}, point{1716, 808}, point{1716, 808}},
		{rect{-1872, -120, 0, 960}, point{-364, 728}, point{-204, 728}, point{-204, 728}},
		{rect{-300, 40, 0, 250}, point{-300, 40}, point{-192, 40}, point{-204, 40}},
	} {
		if got := tc.area.resetSingle(); got != tc.single {
			t.Errorf("area %v: single reset = %v, want %v", tc.area, got, tc.single)
		}
		kong, stell := tc.area.resetPair()
		if kong != tc.kong || stell != tc.stell {
			t.Errorf("area %v: pair reset = %v, %v; want %v, %v", tc.area, kong, stell, tc.kong, tc.stell)
		}
	}
}

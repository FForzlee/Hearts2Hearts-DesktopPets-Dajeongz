package main

import (
	"time"
	"unsafe"
)

const wmSettingChange, spiSetWorkArea = 0x001A, 0x002F

var displayRecoveryPending bool
var getWindowRect = user32.NewProc("GetWindowRect")

type displayPosition struct {
	original, target point
	area             rect
}

// A pet can straddle two displays without needing to move.
func fitsDesktop(pos point, area rect, areaAt func(point) rect) bool {
	if area.fit(pos) == pos {
		return true
	}
	for _, x := range [...]int32{pos.x, pos.x + cellWidth - 1} {
		for _, y := range [...]int32{pos.y, pos.y + cellHeight - 1} {
			a := areaAt(point{x, y})
			if x < a.left || x >= a.right || y < a.top || y >= a.bottom {
				return false
			}
		}
	}
	return true
}

func positionArea(pos point, areaAt func(point) rect) rect {
	return areaAt(point{pos.x + cellWidth/2, pos.y + cellHeight/2})
}

func recoverPosition(original, actual point, areaAt func(point) rect) displayPosition {
	area := positionArea(original, areaAt)
	if fitsDesktop(original, area, areaAt) {
		return displayPosition{original, original, area}
	}
	if actual != original {
		actualArea := positionArea(actual, areaAt)
		if fitsDesktop(actual, actualArea, areaAt) {
			return displayPosition{original, actual, actualArea}
		}
	}
	return displayPosition{original, area.fit(original), area}
}

func fitLockedPair(anchor, other displayPosition, areaAt func(point) rect) (point, point) {
	dx, dy := other.original.x-anchor.original.x, other.original.y-anchor.original.y
	companion := point{anchor.target.x + dx, anchor.target.y + dy}
	if fitsDesktop(companion, positionArea(companion, areaAt), areaAt) {
		return anchor.target, companion
	}
	a := anchor.area
	left, right := a.left-min(0, dx), a.right-cellWidth-max(0, dx)
	top, bottom := a.top-min(0, dy), a.bottom-cellHeight-max(0, dy)
	if left <= right && top <= bottom {
		p := point{max(left, min(right, anchor.target.x)), max(top, min(bottom, anchor.target.y))}
		return p, point{p.x + dx, p.y + dy}
	}
	// The old separation may exceed the entire remaining screen.
	if anchor.target == other.target && anchor.original != other.original {
		return a.pairAtCorner(edgeSnap{row: snapBottom})
	}
	return anchor.target, other.target
}

func (p *petWindow) displayPosition() displayPosition {
	settled := p.position
	if activeDuet != nil && activeDuet.returning == p {
		settled = activeDuet.companionPos
	}
	actual := settled
	var r rect
	if ok, _, _ := getWindowRect.Call(p.hwnd, uintptr(unsafe.Pointer(&r))); ok != 0 {
		native := point{r.left, r.top}
		// Use a position supplied by Windows, not an intermediate animation frame.
		if native != p.position {
			actual = native
		}
	}
	return recoverPosition(settled, actual, cursorWorkArea)
}

func recoverDisplayPositions() bool {
	p := &kong
	if mode == showStell {
		p = &stell
	}
	first := p.displayPosition()
	if mode == showBoth {
		other := p.companion().displayPosition()
		if first.target == first.original && other.target == other.original {
			return true
		}
		a, b := first.target, other.target
		if petsLocked {
			if other.target == other.original {
				b, a = fitLockedPair(other, first, cursorWorkArea)
			} else {
				a, b = fitLockedPair(first, other, cursorWorkArea)
			}
		}
		if !p.movePair(a, b) {
			return false
		}
	} else {
		if first.original == first.target {
			return true
		}
		if ok, _, _ := setWindowPos.Call(p.hwnd, 0, uintptr(first.target.x), uintptr(first.target.y), 0, 0, noSize|noZOrder|noActivate); ok == 0 {
			return false
		}
		p.position = first.target
	}
	if activeDuet != nil {
		if activeDuet.returning != nil {
			activeDuet.companionPos = activeDuet.returning.position
		}
		activeDuet.finish(time.Now())
	}
	return true
}

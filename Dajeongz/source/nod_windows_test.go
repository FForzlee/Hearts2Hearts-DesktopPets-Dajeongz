package main

import (
	"bytes"
	"testing"
	"time"
)

func TestNodUsesPartnerBearingThroughout(t *testing.T) {
	for direction := range 16 {
		for phase := 1; phase <= 6; phase++ {
			state, frame := nodPose(direction, phase)
			switch {
			case phase == 1 || phase == 6:
				if state != look || frame != direction {
					t.Fatalf("direction %d, phase %d: gaze changed to (%d,%d)", direction, phase, state, frame)
				}
			case direction == 4 || direction == 12:
				if frame != phase || direction == 4 && state != nodRight || direction == 12 && state != nodLeft {
					t.Fatalf("direction %d, phase %d: lost hand-drawn pose", direction, phase)
				}
			case state != directionalNod || frame/len(nodTiming) != direction || frame%len(nodTiming) != phase:
				t.Fatalf("direction %d, phase %d: wrong directional pose (%d,%d)", direction, phase, state, frame)
			}
		}
	}
}

func TestNodPixelsKeepFacingAndFeet(t *testing.T) {
	for _, pet := range []struct {
		name       string
		png, daily []byte
		eyeY       int
	}{{kongName, kongPNG, kongDailyPNG, 95}, {stellName, stellPNG, stellDailyPNG, 105}} {
		t.Run(pet.name, func(t *testing.T) {
			art, err := loadArt(pet.png, pet.daily)
			if err != nil {
				t.Fatal(err)
			}
			const stride = cellWidth * 4
			dst := make([]byte, frameBytes)
			for direction, src := range art.lookFrames {
				for _, depth := range []int{2, 5, 9} {
					drawDirectionalNod(dst, src, pet.eyeY, depth)
					// The entire eye scanline should move down, never sideways.
					y := pet.eyeY + depth
					if !bytes.Equal(dst[y*stride:(y+1)*stride], src[pet.eyeY*stride:(pet.eyeY+1)*stride]) ||
						!bytes.Equal(dst[170*stride:], src[170*stride:]) || bytes.Equal(dst, src) {
						t.Fatalf("direction %d, dip %d: face or planted feet moved incorrectly", direction, depth)
					}
				}
			}
		})
	}
}

func TestNodKeepsOpeningGaze(t *testing.T) {
	p := petWindow{art: &petArt{}, shownState: look, shownFrame: 8}
	p.art.animations[nodLeft] = animation{durations: nodTiming, total: 1300 * time.Millisecond}
	p.nodToward(&petWindow{}, 50*time.Millisecond, 0)
	if p.shownState != look || p.shownFrame != 8 {
		t.Fatal("opening pose flashed back to idle")
	}
}

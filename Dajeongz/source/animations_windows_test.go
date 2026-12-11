package main

import (
	"bytes"
	"image/png"
	"slices"
	"testing"
	"time"
)

func TestAnimationAtlasLayout(t *testing.T) {
	for _, pet := range []struct {
		name       string
		png, daily []byte
	}{{kongName, kongPNG, kongDailyPNG}, {stellName, stellPNG, stellDailyPNG}} {
		t.Run(pet.name, func(t *testing.T) {
			art, err := loadArt(pet.png, pet.daily)
			if err != nil {
				t.Fatal(err)
			}
			atlas, err := png.Decode(bytes.NewReader(pet.png))
			if err != nil {
				t.Fatal(err)
			}
			for _, reserved := range []int{5, 7} {
				if got := len(art.animations[reserved].frames); got != 0 {
					t.Errorf("reserved row %d loaded %d frames", reserved, got)
				}
			}
			for _, track := range []struct{ state, row, count int }{
				{idle, 0, 6}, {runRight, 1, 8}, {runLeft, 2, 8},
				{wave, 3, 4}, {jump, 4, 5}, {waiting, 6, 6}, {cheer, 8, 6},
			} {
				frames := art.animations[track.state].frames
				if len(frames) != track.count {
					t.Errorf("row %d has %d frames, want %d", track.row, len(frames), track.count)
					continue
				}
				for col, frame := range frames {
					if !bytes.Equal(frame, layerPixels(atlas, col, track.row)) {
						t.Errorf("state %d frame %d differs from atlas row %d", track.state, col, track.row)
					}
				}
			}
			for direction := range 16 {
				if !bytes.Equal(art.lookFrames[direction], layerPixels(atlas, direction%8, 9+direction/8)) {
					t.Errorf("look direction %d differs from its atlas frame", direction)
				}
			}
			daily, err := png.Decode(bytes.NewReader(pet.daily))
			if err != nil {
				t.Fatal(err)
			}
			durations := []time.Duration{1600, 1400, 1400, 1300, 1300}
			rest := art.animations[idle].frames[0]
			for row, ms := range durations {
				clip := art.animations[stretch+row]
				if len(clip.frames) != 8 || clip.total != ms*time.Millisecond {
					t.Fatalf("daily row %d: %d frames, duration %v", row, len(clip.frames), clip.total)
				}
				if !bytes.Equal(clip.frames[0], rest) || !bytes.Equal(clip.frames[7], rest) {
					t.Errorf("daily row %d does not open and close on the idle pose", row)
				}
				for col, frame := range clip.frames {
					if !bytes.Equal(frame, layerPixels(daily, col, row)) {
						t.Errorf("daily row %d, column %d: incorrect frame", row, col)
					}
				}
				if bytes.Equal(clip.frames[4], rest) {
					t.Errorf("daily row %d has no distinct peak pose", row)
				}
			}
		})
	}
}

func TestAutomaticActionSelection(t *testing.T) {
	want := []int{wave, jump, waiting, cheer, stretch, peekLeft}
	if len(automaticActions) != len(want) {
		t.Errorf("automatic actions = %v, want exactly %v in any order", automaticActions, want)
	}
	for _, state := range want {
		if !slices.Contains(automaticActions[:], state) {
			t.Errorf("automatic actions missing state %d", state)
		}
	}
	if automaticActionInterval != 20*time.Second {
		t.Errorf("automatic action interval = %v, want 20s", automaticActionInterval)
	}
	if nodChance != 0.10 {
		t.Errorf("two-pet nod chance = %v, want 10%%", nodChance)
	}
}

func TestNodChoreography(t *testing.T) {
	clip := animation{durations: nodTiming, total: 1300 * time.Millisecond}
	for _, tc := range []struct{ ms, leader, follower int }{
		{0, 0, 0}, {100, 1, 1}, {379, 1, 1}, {380, 2, 1},
		{579, 3, 1}, {580, 3, 2}, {1299, 7, 6}, {1499, 7, 7},
	} {
		at := time.Duration(tc.ms) * time.Millisecond
		if a, b := nodFrame(clip, at, 0), nodFrame(clip, at, nodDelay); a != tc.leader || b != tc.follower {
			t.Errorf("at %v: frames (%d, %d), want (%d, %d)", at, a, b, tc.leader, tc.follower)
		}
	}
}

package main

import (
	_ "embed"
	"time"
)

//go:embed kong-daily.png
var kongDailyPNG []byte

//go:embed stell-daily.png
var stellDailyPNG []byte

const (
	nodChance = 0.10
	nodDelay  = 200 * time.Millisecond
)

var peekTiming = []int{90, 150, 160, 170, 360, 180, 170, 120}
var nodTiming = []int{100, 280, 140, 155, 225, 135, 145, 120}
var nodDepth = [...]int{0, 0, 2, 5, 9, 5, 0, 0}
var dailyTiming = [...][]int{
	{100, 160, 190, 200, 380, 200, 210, 160},
	peekTiming, peekTiming,
	nodTiming, nodTiming,
}

// Left and right peeks share one menu item and one chance in the random pool.
func (p *petWindow) playAction(state int) {
	if state == peekLeft {
		if p.peekRightNext {
			state = peekRight
		}
		p.peekRightNext = !p.peekRightNext
	}
	p.play(state, p.actionDuration(state))
}

func (p *petWindow) interruptDaily(now time.Time) {
	if activeDuet != nil {
		if activeDuet.nodding {
			activeDuet.finish(now)
		}
		return
	}
	if p.state == stretch || p.state == peekLeft || p.state == peekRight {
		p.returnToIdle(now)
		p.tick()
	}
}

func startNod(leader *petWindow, now time.Time) {
	if !pairVisible() || activeDuet != nil || inputBusy() {
		return
	}
	cancelReply(now)
	activeDuet = &duet{anchor: leader, started: now, nodding: true}
	nextAutomaticAction = now.Add(automaticActionInterval)
	activeDuet.tick(now)
}

// Both turn at the same time. The follower holds the gaze a little longer
// before dipping its head. Clamp the last frame while its partner finishes.
func nodFrame(clip animation, elapsed, delay time.Duration) int {
	turn := time.Duration(clip.durations[0]) * time.Millisecond
	if elapsed >= turn {
		elapsed = max(turn, elapsed-delay)
	}
	return clip.frameAt(min(elapsed, clip.total-time.Millisecond))
}

func (p *petWindow) nodToward(other *petWindow, elapsed, delay time.Duration) {
	phase := nodFrame(p.art.animations[nodLeft], elapsed, delay)
	if phase == 0 && p.shownFrame >= 0 && (p.shownState == look || p.shownState == idle) {
		return // Hold the current gaze until the turn toward the partner.
	}
	if phase == len(nodTiming)-1 {
		// Settle directly into the pose that will remain after the duet.
		if p.state != idle {
			p.returnToIdle(time.Now())
		}
		p.tick()
		return
	}
	direction := lookDirection(float64(other.position.x-p.position.x),
		float64(other.position.y+other.gazeCenterY-p.position.y-p.gazeCenterY))
	state, frame := nodPose(direction, phase)
	if state != p.shownState || frame != p.shownFrame {
		_ = p.present(state, frame)
	}
}

func nodPose(direction, phase int) (state, frame int) {
	switch {
	case phase == 0 || phase == len(nodTiming)-1:
		return idle, 0
	case phase == 1 || phase == 6:
		return look, direction
	case direction == 4:
		return nodRight, phase
	case direction == 12:
		return nodLeft, phase
	default:
		return directionalNod, direction*len(nodTiming) + phase
	}
}

// Lower the face within its own oriented artwork, with the lower body and feet
// fixed. Interpolate premultiplied BGRA rows directly into the existing DIB.
func drawDirectionalNod(dst, src []byte, eyeY, depth int) {
	const stride = cellWidth * 4
	fixedY := eyeY + 56
	bentEyeY := eyeY + depth
	for y := 0; y < fixedY; y++ {
		sourceY := y * eyeY * 256 / bentEyeY
		if y > bentEyeY {
			sourceY = eyeY*256 + (y-bentEyeY)*(fixedY-eyeY)*256/(fixedY-bentEyeY)
		}
		start := (sourceY / 256) * stride
		upper, lower := src[start:start+stride], src[start+stride:start+2*stride]
		weight := sourceY % 256
		row := dst[y*stride : (y+1)*stride]
		for i := range row {
			row[i] = byte((int(upper[i])*(256-weight) + int(lower[i])*weight + 128) / 256)
		}
	}
	copy(dst[fixedY*stride:], src[fixedY*stride:])
}

func (d *duet) tickNod(now time.Time, elapsed time.Duration) {
	leader, follower := d.anchor, d.anchor.companion()
	if elapsed >= leader.art.animations[nodLeft].total+nodDelay {
		d.finish(now)
		return
	}
	leader.nodToward(follower, elapsed, 0)
	follower.nodToward(leader, elapsed, nodDelay)
}

package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

//go:embed kong-desktop.png
var kongPNG []byte

//go:embed stellnyang.png
var stellPNG []byte

const kongName = "JEONG DDANG KONG"
const stellName = "STELLNYANG"
const appVersion = "V1.0"
const lookRadius = 350

const (
	cellWidth  = 192
	cellHeight = 208
	frameBytes = cellWidth * cellHeight * 4
)

const (
	idle = iota
	runRight
	runLeft
	wave
	jump
	_ // Reserved sprite sheet row.
	waiting
	_ // Sprite sheet row reserved for the former working action.
	cheer
	look
	stretch
	peekLeft
	peekRight
	nodLeft
	nodRight
	directionalNod // Drawn from a gaze frame when the partner is above or below.
)

type animation struct {
	durations []int
	frames    [][]byte
	total     time.Duration
}

var animationTiming = [...]animation{
	idle:     {durations: []int{280, 110, 110, 140, 140, 320}},
	runRight: {durations: []int{120, 120, 120, 120, 120, 120, 120, 220}},
	runLeft:  {durations: []int{120, 120, 120, 120, 120, 120, 120, 220}},
	wave:     {durations: []int{140, 140, 140, 280}},
	jump:     {durations: []int{140, 140, 140, 140, 280}},
	waiting:  {durations: []int{150, 150, 150, 150, 150, 260}},
	cheer:    {durations: []int{150, 150, 150, 150, 150, 280}},
}

var automaticActions = [...]int{wave, jump, waiting, cheer, stretch, peekLeft}

const automaticActionInterval = 20 * time.Second

const (
	replyChance   = 0.30
	replyPause    = 300 * time.Millisecond
	replyCooldown = 8 * time.Second
)

var nextAutomaticAction time.Time

type petArt struct {
	animations [nodRight + 1]animation
	lookFrames [16][]byte
}

func decodeAtlas(data []byte, rows int) (image.Image, error) {
	atlas, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if atlas.Bounds() != image.Rect(0, 0, 8*cellWidth, rows*cellHeight) {
		return nil, fmt.Errorf("unexpected sprite sheet dimensions %v for %d rows", atlas.Bounds(), rows)
	}
	return atlas, nil
}

func loadClip(atlas image.Image, row int, durations []int) animation {
	clip := animation{durations: durations}
	for col, ms := range durations {
		clip.frames = append(clip.frames, layerPixels(atlas, col, row))
		clip.total += time.Duration(ms) * time.Millisecond
	}
	return clip
}

func loadArt(spritePNG, dailyPNG []byte) (*petArt, error) {
	atlas, err := decodeAtlas(spritePNG, 11)
	if err != nil {
		return nil, err
	}
	art := &petArt{}
	for row, timing := range animationTiming {
		art.animations[row] = loadClip(atlas, row, timing.durations)
	}
	for index := range art.lookFrames {
		art.lookFrames[index] = layerPixels(atlas, index%8, 9+index/8)
	}
	daily, err := decodeAtlas(dailyPNG, len(dailyTiming))
	if err != nil {
		return nil, fmt.Errorf("daily actions: %w", err)
	}
	for row, durations := range dailyTiming {
		art.animations[stretch+row] = loadClip(daily, row, durations)
	}
	return art, nil
}

func (a animation) frameAt(elapsed time.Duration) int {
	ms := int((elapsed % a.total).Milliseconds())
	for frame, duration := range a.durations {
		if ms < duration {
			return frame
		}
		ms -= duration
	}
	return 0
}

func layerPixels(atlas image.Image, column, row int) []byte {
	pixels := make([]byte, frameBytes)
	for y := 0; y < cellHeight; y++ {
		for x := 0; x < cellWidth; x++ {
			pixel := color.RGBAModel.Convert(atlas.At(column*cellWidth+x, row*cellHeight+y)).(color.RGBA)
			index := 4 * (y*cellWidth + x)
			// UpdateLayeredWindow expects premultiplied BGRA in the DIB.
			pixels[index], pixels[index+1], pixels[index+2], pixels[index+3] = pixel.B, pixel.G, pixel.R, pixel.A
		}
	}
	return pixels
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	moduleHandle       = kernel32.NewProc("GetModuleHandleW")
	registerClass      = user32.NewProc("RegisterClassExW")
	createWindow       = user32.NewProc("CreateWindowExW")
	defWindowProc      = user32.NewProc("DefWindowProcW")
	destroyWindow      = user32.NewProc("DestroyWindow")
	showWindow         = user32.NewProc("ShowWindow")
	isIconic           = user32.NewProc("IsIconic")
	setWindowPos       = user32.NewProc("SetWindowPos")
	beginWindowMoves   = user32.NewProc("BeginDeferWindowPos")
	queueWindowMove    = user32.NewProc("DeferWindowPos")
	commitWindowMoves  = user32.NewProc("EndDeferWindowPos")
	getMessage         = user32.NewProc("GetMessageW")
	translateMessage   = user32.NewProc("TranslateMessage")
	dispatchMessage    = user32.NewProc("DispatchMessageW")
	postQuitMessage    = user32.NewProc("PostQuitMessage")
	postMessage        = user32.NewProc("PostMessageW")
	registerMessage    = user32.NewProc("RegisterWindowMessageW")
	setTimer           = user32.NewProc("SetTimer")
	killTimer          = user32.NewProc("KillTimer")
	getCursorPos       = user32.NewProc("GetCursorPos")
	getDoubleClickTime = user32.NewProc("GetDoubleClickTime")
	loadCursor         = user32.NewProc("LoadCursorW")
	loadIcon           = user32.NewProc("LoadIconW")
	notifyIcon         = shell32.NewProc("Shell_NotifyIconW")
	setCapture         = user32.NewProc("SetCapture")
	releaseCapture     = user32.NewProc("ReleaseCapture")
	setForeground      = user32.NewProc("SetForegroundWindow")
	createPopupMenu    = user32.NewProc("CreatePopupMenu")
	appendMenu         = user32.NewProc("AppendMenuW")
	trackPopupMenu     = user32.NewProc("TrackPopupMenu")
	destroyMenu        = user32.NewProc("DestroyMenu")
	systemParameters   = user32.NewProc("SystemParametersInfoW")
	monitorFromWindow  = user32.NewProc("MonitorFromWindow")
	monitorFromPoint   = user32.NewProc("MonitorFromPoint")
	getMonitorInfo     = user32.NewProc("GetMonitorInfoW")
	setProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	messageBox         = user32.NewProc("MessageBoxW")
	updateLayered      = user32.NewProc("UpdateLayeredWindow")
	createDC           = gdi32.NewProc("CreateCompatibleDC")
	deleteDC           = gdi32.NewProc("DeleteDC")
	createDIB          = gdi32.NewProc("CreateDIBSection")
	selectObject       = gdi32.NewProc("SelectObject")
	deleteObject       = gdi32.NewProc("DeleteObject")
)

type point struct{ x, y int32 }
type size struct{ width, height int32 }
type rect struct{ left, top, right, bottom int32 }
type blendFunction struct{ operation, flags, opacity, alphaFormat byte }
type monitorInfo struct {
	bytes        uint32
	bounds, work rect
	flags        uint32
}

type windowClass struct {
	bytes, style                  uint32
	proc                          uintptr
	classExtra, windowExtra       int32
	instance, icon, cursor, brush uintptr
	menu, name                    *uint16
	smallIcon                     uintptr
}

type message struct {
	window         uintptr
	kind           uint32
	wParam, lParam uintptr
	timestamp      uint32
	position       point
	private        uint32
}

type bitmapInfo struct {
	headerSize, width, height          int32
	planes, bits                       uint16
	compression, imageSize             uint32
	xResolution, yResolution           int32
	colorsUsed, importantColors, color uint32
}

type trayIconData struct {
	bytes               uint32
	window              uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, stateMask    uint32
	info                [256]uint16
	timeoutOrVersion    uint32
	infoTitle           [64]uint16
	infoFlags           uint32
	idGUID              [16]byte
	balloonIcon         uintptr
}

const (
	wmDestroy            = 0x0002
	wmCancelMode         = 0x001F
	wmDisplayChange      = 0x007E
	wmTimer              = 0x0113
	wmMouseMove          = 0x0200
	wmLeftDown           = 0x0201
	wmLeftUp             = 0x0202
	wmRightUp            = 0x0205
	wmCaptureChanged     = 0x0215
	wmCompositionChanged = 0x031E
	wmTrayIcon           = 0x8001

	noSize            = 0x0001
	noMove            = 0x0002
	noZOrder          = 0x0004
	noActivate        = 0x0010
	showWindowFlag    = 0x0040
	menuOffset        = 100
	menuExit          = 200
	menuLock          = 202
	menuResetPosition = 203
	menuHide          = 204
	menuShow          = 205
	menuDisplayMode   = 206
	menuNod           = 210
	menuAutoStart     = 211
	animationTimerID  = 1
	trayRetryTimerID  = 2
)

type displayMode uintptr

const (
	showBoth displayMode = iota
	showKong
	showStell
)

var displayModes = [...]string{"两只一起", "仅显示 " + kongName, "仅显示 " + stellName}

type petWindow struct {
	name                                   string
	art                                    *petArt
	gazeCenterY                            int32
	hwnd, memoryDC, bitmap, previousBitmap uintptr
	pixels                                 []byte
	position, dragStart, dragOrigin        point
	mouseDown, dragged, menuOpen           bool
	state, shownState, shownFrame          int
	started, expires                       time.Time
	idleBlinkInterval                      time.Duration
	peekRightNext                          bool
	dragDirection                          int
	dragReferenceX                         int32
	snapAxis                               alignmentAxis
	edge                                   edgeDrag
	dragRunStarted, dragRunUntil           time.Time
}

type alignmentAxis uint8

const (
	freeAlignment alignmentAxis = iota
	sameRow
	sameColumn
)

func snapAlignment(position, target point, held alignmentAxis) (point, alignmentAxis) {
	const snapDistance, releaseDistance = 14, 22
	dx, dy := position.x-target.x, position.y-target.y
	dx, dy = max(dx, -dx), max(dy, -dy)
	// Use the larger separation to choose the line, leaving the crossing free.
	switch {
	case held == sameRow && dy <= releaseDistance && dx > dy,
		dy <= snapDistance && dx > snapDistance:
		position.y = target.y
		return position, sameRow
	case held == sameColumn && dx <= releaseDistance && dy > dx,
		dx <= snapDistance && dy > snapDistance:
		position.x = target.x
		return position, sameColumn
	default:
		return position, freeAlignment
	}
}

const (
	cornerInset         = 12 // Left, right and top of the work area.
	bottomInset         = 24
	edgeSnapDistance    = 32
	edgeReleaseDistance = 48
	edgeReturnDistance  = 4
	companionSpacing    = 160
)

type snapRow uint8

const (
	snapTop snapRow = iota
	snapMiddle
	snapBottom
)

type edgeSnap struct {
	area  rect
	right bool
	row   snapRow
}

type snapTargets struct {
	rect
	middle int32
}

func (c edgeSnap) target(targets snapTargets) point {
	target := point{targets.left, targets.top}
	if c.right {
		target.x = targets.right
	}
	switch c.row {
	case snapMiddle:
		target.y = targets.middle
	case snapBottom:
		target.y = targets.bottom
	}
	return target
}

// Reflect a delta so that positive values point toward the desktop interior.
func (c edgeSnap) orient(delta point) point {
	if c.right {
		delta.x = -delta.x
	}
	if c.row == snapBottom {
		delta.y = -delta.y
	}
	return delta
}

func (c edgeSnap) inward(position, target point) point {
	delta := c.orient(point{position.x - target.x, position.y - target.y})
	// At mid-height both vertical directions pull away from the target.
	if c.row == snapMiddle {
		delta.y = max(delta.y, -delta.y)
	}
	return delta
}

func (area rect) edgeTargets(companionOffset point) (snapTargets, bool) {
	// Express the limits of the moving group's bounding box in the dragged pet's coordinates.
	left := area.left - min(0, companionOffset.x)
	right := area.right - cellWidth - max(0, companionOffset.x)
	top := area.top - min(0, companionOffset.y)
	bottom := area.bottom - cellHeight - max(0, companionOffset.y)
	fits := left <= right && top <= bottom
	right, bottom = max(left, right), max(top, bottom)
	marginX := min(int32(cornerInset), (right-left)/2)
	// Share scarce vertical space in the same 1:2 ratio as the normal insets.
	marginTop := min(int32(cornerInset), (bottom-top)/3)
	marginBottom := min(int32(bottomInset), bottom-top-marginTop)
	return snapTargets{
		rect:   rect{left + marginX, top + marginTop, right - marginX, bottom - marginBottom},
		middle: top + (bottom-top)/2, // Center the group before applying the unequal corner insets.
	}, fits
}

func nearestEdgeSnap(position point, targets snapTargets, area rect) edgeSnap {
	top, bottom := position.y-targets.top, targets.bottom-position.y
	middle := position.y - targets.middle
	row := snapTop
	if max(middle, -middle) < min(top, bottom) {
		row = snapMiddle
	} else if bottom < top {
		row = snapBottom
	}
	return edgeSnap{area: area, right: targets.right-position.x < position.x-targets.left, row: row}
}

type edgeDrag struct {
	held, blocked  edgeSnap
	shift, lastRaw point
	furthest       point
}

func (d *edgeDrag) begin(origin, companionOffset point, area rect) {
	*d = edgeDrag{lastRaw: origin}
	targets, fits := area.edgeTargets(companionOffset)
	if !fits {
		return
	}
	nearest := nearestEdgeSnap(origin, targets, area)
	target := nearest.target(targets)
	inward := nearest.inward(origin, target)
	if origin == target {
		d.held = nearest
	} else if distance := max(inward.x, inward.y); distance > 0 && distance <= edgeSnapDistance {
		// Picking up a free pet inside the entry zone should let it keep moving away.
		d.blocked, d.furthest = nearest, inward
	}
}

func (d *edgeDrag) absorbOvershoot(snap edgeSnap, inward point) {
	// Once an axis has reached the target, further motion toward that screen edge
	// must not add extra travel to the next pull away from it.
	past := snap.orient(point{min(0, inward.x), min(0, inward.y)})
	d.shift.x -= past.x
	d.shift.y -= past.y
}

func (d *edgeDrag) move(raw, companionOffset point, area rect) point {
	if d.held.area != (rect{}) && d.held.area != area {
		// Continue from the last displayed position as the pointer crosses monitors.
		oldTargets, _ := d.held.area.edgeTargets(companionOffset)
		last := d.held.target(oldTargets)
		d.shift = point{last.x - d.lastRaw.x, last.y - d.lastRaw.y}
		d.held = edgeSnap{}
	}
	d.lastRaw = raw
	position := point{raw.x + d.shift.x, raw.y + d.shift.y}
	targets, fits := area.edgeTargets(companionOffset)
	if !fits {
		d.held, d.blocked = edgeSnap{}, edgeSnap{}
		return position
	}
	if d.held.area == area {
		target := d.held.target(targets)
		inward := d.held.inward(position, target)
		if max(inward.x, inward.y) <= edgeReleaseDistance {
			d.absorbOvershoot(d.held, inward)
			return target
		}
		// Spend the first 48 pixels unhooking the pet; only the excess moves it.
		d.furthest = point{max(0, inward.x-edgeReleaseDistance), max(0, inward.y-edgeReleaseDistance)}
		excess := d.held.orient(d.furthest)
		if d.held.row == snapMiddle && position.y < target.y {
			excess.y = -excess.y
		}
		position = point{target.x + excess.x, target.y + excess.y}
		d.shift = point{position.x - raw.x, position.y - raw.y}
		d.blocked, d.held = d.held, edgeSnap{}
	}
	nearest := nearestEdgeSnap(position, targets, area)
	target := nearest.target(targets)
	inward := nearest.inward(position, target)
	if max(inward.x, inward.y) > edgeSnapDistance {
		d.blocked = edgeSnap{}
		return position
	}
	if d.blocked == nearest {
		// Track the furthest point from the target, ignoring overshoot past the screen edge.
		if max(0, inward.x)+max(0, inward.y) >= max(0, d.furthest.x)+max(0, d.furthest.y) {
			d.furthest = inward
			return position
		}
		backX := d.furthest.x > 0 && d.furthest.x-inward.x >= edgeReturnDistance
		backY := d.furthest.y > 0 && d.furthest.y-inward.y >= edgeReturnDistance
		if !backX && !backY {
			return position
		}
	}
	d.held, d.blocked = nearest, edgeSnap{}
	d.absorbOvershoot(nearest, inward)
	return target
}

var kong = petWindow{name: kongName, gazeCenterY: 95, shownState: -1, shownFrame: -1}
var stell = petWindow{name: stellName, gazeCenterY: 105, shownState: -1, shownFrame: -1}

type clickSequence struct {
	target *petWindow
	last   time.Time
	count  int
}

func (s *clickSequence) record(p *petWindow, now time.Time, interval time.Duration) bool {
	if s.target != p || now.Sub(s.last) > interval {
		s.count = 0
	}
	s.target, s.last = p, now
	s.count++
	if s.count == 3 {
		*s = clickSequence{}
		return true
	}
	return false
}

var clicks clickSequence
var petsHidden, trayInstalled bool
var trayWindow uintptr
var trayMenuOpen bool
var taskbarCreated uint32
var nextWindowRefresh time.Time
var mode = showKong
var animationTimerRunning bool
var petWindows = [...]*petWindow{&kong, &stell}

func (m displayMode) includes(p *petWindow) bool {
	return m == showBoth || m == showKong && p == &kong || m == showStell && p == &stell
}

func (p *petWindow) visible() bool {
	return !petsHidden && (mode.includes(p) || activeDuet != nil && activeDuet.leaving == p)
}

func pairVisible() bool {
	return kong.visible() && stell.visible()
}

func inputBusy() bool {
	return kong.mouseDown || stell.mouseDown || kong.menuOpen || stell.menuOpen || trayMenuOpen
}

func utf16(value string) *uint16 { return syscall.StringToUTF16Ptr(value) }

func moveCursorPosition() point {
	var cursor point
	getCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	return cursor
}

func (p *petWindow) present(state, frame int) error {
	return p.presentOpacity(state, frame, 255)
}

func (p *petWindow) presentOpacity(state, frame int, opacity byte) error {
	switch state {
	case look:
		copy(p.pixels, p.art.lookFrames[frame])
	case directionalNod:
		direction, phase := frame/len(nodTiming), frame%len(nodTiming)
		drawDirectionalNod(p.pixels, p.art.lookFrames[direction], int(p.gazeCenterY), nodDepth[phase])
	default:
		copy(p.pixels, p.art.animations[state].frames[frame])
	}
	dimensions, source := size{cellWidth, cellHeight}, point{}
	blend := blendFunction{opacity: opacity, alphaFormat: 1}
	ok, _, err := updateLayered.Call(
		p.hwnd, 0, uintptr(unsafe.Pointer(&p.position)), uintptr(unsafe.Pointer(&dimensions)),
		p.memoryDC, uintptr(unsafe.Pointer(&source)), 0, uintptr(unsafe.Pointer(&blend)), 2,
	)
	if ok == 0 {
		return fmt.Errorf("UpdateLayeredWindow: %w", err)
	}
	p.shownState, p.shownFrame = state, frame
	return nil
}

func (p *petWindow) play(state int, duration time.Duration) {
	p.state = state
	p.started = time.Now()
	p.expires = p.started.Add(duration)
	p.tick()
}

func (p *petWindow) actionDuration(state int) time.Duration {
	switch state {
	case waiting, cheer:
		return 10 * time.Second
	default:
		return p.art.animations[state].total
	}
}

func (p *petWindow) returnToIdle(now time.Time) {
	p.state, p.started = idle, now
	p.idleBlinkInterval = time.Duration(9+rand.IntN(6)) * time.Second
}

func (p *petWindow) tick() {
	now := time.Now()
	dragger := p
	if petsLocked && pairVisible() && p.companion().mouseDown && p.companion().dragged {
		dragger = p.companion()
	}
	if p.state != idle && !now.Before(p.expires) {
		p.returnToIdle(now)
	}
	state, frame, started := p.state, 0, p.started
	if dragger.mouseDown && dragger.dragged && now.Before(dragger.dragRunUntil) {
		state, started = dragger.dragDirection, dragger.dragRunStarted
	} else if state == idle && !dragger.mouseDown && !p.menuOpen {
		cursor := moveCursorPosition()
		dx := float64(cursor.x - p.position.x - cellWidth/2)
		dy := float64(cursor.y - p.position.y - p.gazeCenterY)
		distance := dx*dx + dy*dy
		if distance > 36*36 && distance < lookRadius*lookRadius {
			state = look
			frame = lookDirection(dx, dy)
		}
	}
	if state == idle {
		const blinkDuration = 140 * time.Millisecond
		if !dragger.mouseDown && !p.menuOpen && now.Sub(started)%p.idleBlinkInterval >= p.idleBlinkInterval-blinkDuration {
			frame = 3 // Closed eyes in both sprite sheets.
		}
	} else if state != look {
		frame = p.art.animations[state].frameAt(now.Sub(started))
	}
	if state != p.shownState || frame != p.shownFrame {
		_ = p.present(state, frame)
	}
}

func (p *petWindow) companion() *petWindow {
	if p == &kong {
		return &stell
	}
	return &kong
}

func (p *petWindow) moveTogether(position point) bool {
	other := p.companion()
	otherPosition := point{other.position.x + position.x - p.position.x, other.position.y + position.y - p.position.y}
	return p.movePair(position, otherPosition)
}

func (p *petWindow) movePair(position, otherPosition point) bool {
	other := p.companion()
	batch, _, _ := beginWindowMoves.Call(2)
	if batch == 0 {
		return false
	}
	const flags = noSize | noZOrder | noActivate
	batch, _, _ = queueWindowMove.Call(batch, p.hwnd, 0, uintptr(position.x), uintptr(position.y), 0, 0, flags)
	if batch == 0 {
		return false
	}
	batch, _, _ = queueWindowMove.Call(batch, other.hwnd, 0, uintptr(otherPosition.x), uintptr(otherPosition.y), 0, 0, flags)
	if batch == 0 {
		return false
	}
	if ok, _, _ := commitWindowMoves.Call(batch); ok == 0 {
		return false
	}
	p.position = position
	other.position = otherPosition
	return true
}

func (p *petWindow) finishDrag() {
	now := time.Now()
	p.returnToIdle(now)
	if petsLocked && pairVisible() {
		other := p.companion()
		other.returnToIdle(now)
		other.tick()
	}
	p.tick()
}

func (p *petWindow) moveDrag(cursor point) {
	dx, dy := cursor.x-p.dragStart.x, cursor.y-p.dragStart.y
	locked := petsLocked && pairVisible()
	starting := !p.dragged
	if starting {
		if int64(dx)*int64(dx)+int64(dy)*int64(dy) < 16 {
			return
		}
		p.dragged = true
		now := time.Now()
		if activeDuet != nil && activeDuet.leaving == nil {
			activeDuet.finish(now)
		} else {
			p.returnToIdle(now)
			if locked {
				p.companion().returnToIdle(now)
			}
		}
	}
	position := point{p.dragOrigin.x + dx, p.dragOrigin.y + dy}
	var offset point
	if locked {
		other := p.companion().position
		offset = point{other.x - p.position.x, other.y - p.position.y}
	}
	area := cursorWorkArea(cursor)
	if starting {
		p.edge.begin(p.dragOrigin, offset, cursorWorkArea(p.dragStart))
	}
	position = p.edge.move(position, offset, area)
	if p.edge.held.area != (rect{}) || p.edge.blocked.area != (rect{}) {
		p.snapAxis = freeAlignment
	} else if pairVisible() && !locked {
		position, p.snapAxis = snapAlignment(position, p.companion().position, p.snapAxis)
	}
	if position == p.position {
		return
	}
	if locked {
		if !p.moveTogether(position) {
			return
		}
	} else if ok, _, _ := setWindowPos.Call(p.hwnd, 0, uintptr(position.x), uintptr(position.y), 0, 0,
		noSize|noZOrder|noActivate); ok == 0 {
		return
	}
	p.position = position
	horizontal := cursor.x - p.dragReferenceX
	if horizontal <= -3 || horizontal >= 3 {
		direction := runRight
		if horizontal < 0 {
			direction = runLeft
		}
		now := time.Now()
		if direction != p.dragDirection || !now.Before(p.dragRunUntil) {
			p.dragRunStarted = now
		}
		p.dragDirection = direction
		p.dragReferenceX = cursor.x
		p.dragRunUntil = now.Add(220 * time.Millisecond)
	}
	p.tick()
	if locked {
		p.companion().tick()
	}
}

func (p *petWindow) showMenu() {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	cancelReply(time.Now())

	items := []struct {
		id    int
		title string
	}{
		{idle + menuOffset, "恢复待机"},
		{wave + menuOffset, "挥手"},
		{jump + menuOffset, "跳一下"},
		{waiting + menuOffset, "等待"},
		{cheer + menuOffset, "加油"},
		{stretch + menuOffset, "伸懒腰"},
		{peekLeft + menuOffset, "探头张望"},
	}
	for _, item := range items {
		appendMenuLabel(menu, 0, uintptr(item.id), item.title)
	}
	var nodFlags uintptr
	if !pairVisible() {
		nodFlags = 0x0001 // MF_GRAYED
	}
	appendMenuLabel(menu, nodFlags, menuNod, "相视点头")
	appendMenu.Call(menu, 0x0800, 0, 0)
	if submenu, _, _ := createPopupMenu.Call(); submenu != 0 {
		for index, title := range displayModes {
			flags := uintptr(0)
			if displayMode(index) == mode {
				flags = 0x0008 // MF_CHECKED
			}
			appendMenuLabel(submenu, flags, menuDisplayMode+uintptr(index), title)
		}
		if !appendMenuLabel(menu, 0x0010, submenu, "显示角色") { // MF_POPUP
			destroyMenu.Call(submenu)
		}
	}
	lockFlags := uintptr(0)
	if petsLocked {
		lockFlags |= 0x0008 // MF_CHECKED
	}
	if mode != showBoth {
		lockFlags |= 0x0001 // MF_GRAYED
	}
	appendMenuLabel(menu, lockFlags, menuLock, "锁定两只桌宠")
	appendMenuLabel(menu, 0, menuResetPosition, "重置位置")
	appendSettingsMenu(menu)
	appendMenuLabel(menu, 0, menuHide, "暂时隐藏")
	appendMenuLabel(menu, 0, menuExit, "退出桌宠")

	cursor := moveCursorPosition()
	p.menuOpen = true
	setForeground.Call(p.hwnd)
	choice, _, _ := trackPopupMenu.Call(menu, 0x0182, uintptr(cursor.x), uintptr(cursor.y), 0, p.hwnd, 0)
	p.menuOpen = false

	switch choice {
	case 0:
		return
	case idle + menuOffset:
		p.returnToIdle(time.Now())
		p.tick()
	case menuExit:
		postQuitMessage.Call(0)
	case menuAutoStart:
		toggleAutoStart(p.hwnd)
	case menuDisplayMode, menuDisplayMode + 1, menuDisplayMode + 2:
		changeDisplayMode(displayMode(choice-menuDisplayMode), p)
	case menuLock:
		if mode == showBoth {
			petsLocked = !petsLocked
		}
	case menuResetPosition:
		if mode == showBoth {
			kongPosition, stellPosition := desktopWorkArea().resetPair()
			if kong.movePair(kongPosition, stellPosition) {
				petsLocked = true
			}
		} else {
			position := p.workArea().resetSingle()
			if ok, _, _ := setWindowPos.Call(p.hwnd, 0, uintptr(position.x), uintptr(position.y), 0, 0,
				noSize|noZOrder|noActivate); ok != 0 {
				p.position = position
			}
		}
	case menuHide:
		hidePets()
	case menuNod:
		startNod(p, time.Now())
	case wave + menuOffset, jump + menuOffset, waiting + menuOffset, cheer + menuOffset, stretch + menuOffset, peekLeft + menuOffset:
		p.playAction(int(choice) - menuOffset)
	}
}

func appendMenuLabel(menu, flags, id uintptr, text string) bool {
	label := utf16(text)
	ok, _, _ := appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(label)))
	runtime.KeepAlive(label)
	return ok != 0
}

func applicationIcon(instance uintptr) uintptr {
	const kongIconResource = 1 // RT_GROUP_ICON in kong_windows_amd64.syso.
	icon, _, _ := loadIcon.Call(instance, kongIconResource)
	if icon == 0 {
		icon, _, _ = loadIcon.Call(0, 32512) // IDI_APPLICATION
	}
	return icon
}

func installTrayIcon() bool {
	if trayInstalled {
		return true
	}
	instance, _, _ := moduleHandle.Call(0)
	icon := applicationIcon(instance)
	data := trayIconData{window: trayWindow, id: 1, flags: 0x07, callback: wmTrayIcon, icon: icon}
	data.bytes = uint32(unsafe.Sizeof(data))
	copy(data.tip[:], syscall.StringToUTF16("Dajeongz "+appVersion+" · "+kongName+" & "+stellName))
	ok, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&data))) // NIM_ADD
	trayInstalled = ok != 0
	return trayInstalled
}

func removeTrayIcon() {
	if trayInstalled {
		data := trayIconData{window: trayWindow, id: 1}
		data.bytes = uint32(unsafe.Sizeof(data))
		notifyIcon.Call(2, uintptr(unsafe.Pointer(&data))) // NIM_DELETE
		trayInstalled = false
	}
}

// Explorer may not have created the notification area yet at sign-in.
func ensureTrayIcon() error {
	if installTrayIcon() {
		killTimer.Call(trayWindow, trayRetryTimerID)
		return nil
	}
	if timer, _, err := setTimer.Call(trayWindow, trayRetryTimerID, 2000, 0); timer == 0 {
		return fmt.Errorf("SetTimer (tray): %w", err)
	}
	return nil
}

func startAnimationTimer() error {
	if animationTimerRunning {
		return nil
	}
	if timer, _, err := setTimer.Call(kong.hwnd, animationTimerID, 30, 0); timer == 0 {
		return fmt.Errorf("SetTimer: %w", err)
	}
	animationTimerRunning = true
	return nil
}

func stopAnimationTimer() error {
	if !animationTimerRunning {
		return nil
	}
	if ok, _, err := killTimer.Call(kong.hwnd, animationTimerID); ok == 0 {
		return fmt.Errorf("KillTimer: %w", err)
	}
	animationTimerRunning = false
	return nil
}

func showWarning(owner uintptr, detail string) {
	msg, title := utf16(detail), utf16(kongName)
	messageBox.Call(owner, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x0030)
	runtime.KeepAlive(msg)
	runtime.KeepAlive(title)
}

func hidePets() {
	clicks = clickSequence{}
	if petsHidden || kong.mouseDown || stell.mouseDown {
		return
	}
	if !installTrayIcon() {
		showWarning(trayWindow, "暂时无法添加系统托盘图标。")
		return
	}
	if err := stopAnimationTimer(); err != nil {
		showWarning(trayWindow, "无法暂停动画，桌宠仍会显示。\n\n"+err.Error())
		return
	}
	now := time.Now()
	cancelReply(now)
	petsHidden = true
	if activeDuet != nil {
		activeDuet.finish(now)
	}
	for _, pet := range petWindows {
		showWindow.Call(pet.hwnd, 0)
	}
}

func restorePets() {
	err := startAnimationTimer()
	if err != nil && petsHidden && trayInstalled {
		showWarning(trayWindow, "无法恢复动画。请稍后通过托盘重试。\n\n"+err.Error())
		return
	}
	if petsHidden {
		now := time.Now()
		displayRecoveryPending = !recoverDisplayPositions()
		petsHidden = false
		nextAutomaticAction = now.Add(automaticActionInterval)
		for _, pet := range petWindows {
			if pet.visible() {
				pet.returnToIdle(now)
				_ = pet.present(idle, 0)
			}
		}
	}
	nextWindowRefresh = time.Time{}
	tickPets()
	if err != nil {
		showWarning(trayWindow, "无法恢复动画。可以通过桌宠菜单暂时隐藏后再重试。\n\n"+err.Error())
	}
}

func showTrayMenu() {
	clicks = clickSequence{}
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	if petsHidden {
		appendMenuLabel(menu, 0, menuShow, "显示桌宠")
	} else {
		appendMenuLabel(menu, 0, menuHide, "暂时隐藏")
	}
	appendSettingsMenu(menu)
	appendMenuLabel(menu, 0, menuExit, "退出桌宠")
	cursor := moveCursorPosition()
	now := time.Now()
	cancelReply(now)
	for _, p := range petWindows {
		if p.visible() {
			p.interruptDaily(now)
		}
	}
	trayMenuOpen = true
	setForeground.Call(trayWindow)
	choice, _, _ := trackPopupMenu.Call(menu, 0x0182, uintptr(cursor.x), uintptr(cursor.y), 0, trayWindow, 0)
	trayMenuOpen = false
	postMessage.Call(trayWindow, 0, 0, 0) // Let the next tray menu dismiss normally.
	nextWindowRefresh = time.Time{}
	switch choice {
	case menuShow:
		restorePets()
	case menuAutoStart:
		toggleAutoStart(trayWindow)
	case menuHide:
		hidePets()
	case menuExit:
		postQuitMessage.Call(0)
	}
}

func windowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if hwnd == trayWindow {
		if msg == wmTimer && wParam == trayRetryTimerID {
			if installTrayIcon() {
				killTimer.Call(trayWindow, trayRetryTimerID)
			}
			return 0
		}
		if taskbarCreated != 0 && msg == taskbarCreated {
			trayInstalled = false
			if err := ensureTrayIcon(); err != nil && petsHidden {
				restorePets()
			}
			return 0
		}
		if msg == wmTrayIcon && wParam == 1 {
			switch lParam {
			case wmLeftUp:
				restorePets()
			case wmRightUp:
				showTrayMenu()
			}
			return 0
		}
	}
	var pet *petWindow
	switch hwnd {
	case kong.hwnd:
		pet = &kong
	case stell.hwnd:
		pet = &stell
	default:
		result, _, _ := defWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
		return result
	}
	switch msg {
	case wmDisplayChange:
		displayRecoveryPending = true
		nextWindowRefresh = time.Time{}
	case wmSettingChange:
		if wParam == spiSetWorkArea {
			displayRecoveryPending = true
			nextWindowRefresh = time.Time{}
		}
	case wmCompositionChanged:
		nextWindowRefresh = time.Time{}
	case wmTimer:
		if pet == &kong && wParam == animationTimerID && animationTimerRunning {
			tickPets()
		}
	case wmLeftDown:
		if !pet.visible() || activeDuet != nil && activeDuet.leaving != nil {
			return 0
		}
		now := time.Now()
		cursor := moveCursorPosition()
		cancelReply(now)
		pet.interruptDaily(now)
		if d := activeDuet; d != nil && d.returning != nil {
			// Stop the entrance at the displayed position before capturing either pet.
			// finish also restores full opacity for a pet caught while fading in.
			d.companionPos = d.returning.position
			d.finish(now)
		}
		pet.mouseDown, pet.dragged = true, false
		pet.dragStart, pet.dragOrigin = cursor, pet.position
		pet.dragReferenceX = pet.dragStart.x
		pet.snapAxis = freeAlignment
		pet.dragRunUntil = time.Time{}
		setCapture.Call(hwnd)
	case wmMouseMove:
		if pet.mouseDown {
			pet.moveDrag(moveCursorPosition())
		}
	case wmLeftUp:
		if pet.mouseDown {
			pet.moveDrag(moveCursorPosition())
			pet.mouseDown = false
			releaseCapture.Call()
			if pet.dragged {
				clicks = clickSequence{}
				pet.finishDrag()
			} else if pet.visible() {
				// A click during a greeting still counts.
				if activeDuet != nil {
					activeDuet.finish(time.Now())
				}
				ms, _, _ := getDoubleClickTime.Call()
				if clicks.record(pet, time.Now(), time.Duration(ms)*time.Millisecond) {
					hidePets()
					return 0
				}
				pet.play(wave, pet.art.animations[wave].total)
				scheduleReply(pet, time.Now(), rand.Float64())
			}
		}
	case wmCancelMode, wmCaptureChanged:
		// ReleaseCapture also sends WM_CAPTURECHANGED after a normal click.
		if pet.mouseDown || msg == wmCancelMode {
			clicks = clickSequence{}
		}
		if pet.mouseDown {
			pet.mouseDown = false
			if pet.dragged {
				pet.finishDrag()
			}
		}
		if msg == wmCancelMode {
			result, _, _ := defWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
			return result
		}
	case wmRightUp:
		clicks = clickSequence{}
		if pet.visible() && !inputBusy() {
			pet.interruptDaily(time.Now())
			if activeDuet == nil {
				pet.showMenu()
			}
		}
	case wmDestroy:
		if pet == &kong {
			_ = stopAnimationTimer()
		}
		postQuitMessage.Call(0)
	default:
		result, _, _ := defWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
		return result
	}
	return 0
}

func (p *petWindow) open(class windowClass) error {
	const layeredTopmostToolWindow = 0x00080088
	title := utf16(p.name)
	hwnd, _, err := createWindow.Call(layeredTopmostToolWindow, uintptr(unsafe.Pointer(class.name)),
		uintptr(unsafe.Pointer(title)), 0x80000000, uintptr(p.position.x), uintptr(p.position.y),
		cellWidth, cellHeight, 0, 0, class.instance, 0)
	runtime.KeepAlive(class.name)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %w", err)
	}
	p.hwnd = hwnd
	ok := false
	defer func() {
		if !ok {
			p.close()
		}
	}()

	p.memoryDC, _, err = createDC.Call(0)
	if p.memoryDC == 0 {
		return fmt.Errorf("CreateCompatibleDC: %w", err)
	}

	info := bitmapInfo{headerSize: 40, width: cellWidth, height: -cellHeight, planes: 1, bits: 32}
	var data *byte
	p.bitmap, _, err = createDIB.Call(p.memoryDC, uintptr(unsafe.Pointer(&info)), 0,
		uintptr(unsafe.Pointer(&data)), 0, 0)
	if p.bitmap == 0 || data == nil {
		return fmt.Errorf("CreateDIBSection: %w", err)
	}
	p.previousBitmap, _, err = selectObject.Call(p.memoryDC, p.bitmap)
	if p.previousBitmap == 0 || p.previousBitmap == ^uintptr(0) {
		return fmt.Errorf("SelectObject: %w", err)
	}
	p.pixels = unsafe.Slice(data, frameBytes)

	p.returnToIdle(time.Now())
	if err := p.present(idle, 0); err != nil {
		return err
	}
	ok = true
	return nil
}

func (p *petWindow) close() {
	destroyWindow.Call(p.hwnd)
	if p.previousBitmap != 0 && p.previousBitmap != ^uintptr(0) {
		selectObject.Call(p.memoryDC, p.previousBitmap)
	}
	if p.bitmap != 0 {
		deleteObject.Call(p.bitmap)
	}
	if p.memoryDC != 0 {
		deleteDC.Call(p.memoryDC)
	}
}

func desktopWorkArea() rect {
	var area rect
	if ok, _, _ := systemParameters.Call(0x0030, 0, uintptr(unsafe.Pointer(&area)), 0); ok == 0 {
		area = rect{0, 0, 800, 600}
	}
	return area
}

func (p *petWindow) workArea() rect {
	monitor, _, _ := monitorFromWindow.Call(p.hwnd, 2)
	return monitorWorkArea(monitor)
}

func cursorWorkArea(cursor point) rect {
	// MonitorFromPoint takes POINT by value in one register on Windows x64.
	packed := uint64(uint32(cursor.x)) | uint64(uint32(cursor.y))<<32
	monitor, _, _ := monitorFromPoint.Call(uintptr(packed), 2)
	return monitorWorkArea(monitor)
}

func monitorWorkArea(monitor uintptr) rect {
	if monitor != 0 {
		var info monitorInfo
		info.bytes = uint32(unsafe.Sizeof(info))
		if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
			return info.work
		}
	}
	return desktopWorkArea()
}

type duet struct {
	started      time.Time
	nodding      bool
	anchor       *petWindow
	leaving      *petWindow
	returning    *petWindow
	companionPos point
	travelDX     int32
}

const duetTravelTime = 780 * time.Millisecond

var activeDuet *duet
var petsLocked = true

var replyingPet *petWindow
var replyAt, nextReply time.Time

func scheduleReply(clicked *petWindow, now time.Time, roll float64) {
	other := clicked.companion()
	if !pairVisible() || inputBusy() || activeDuet != nil || other.state != idle ||
		replyingPet != nil || now.Before(nextReply) || roll >= replyChance {
		return
	}
	replyingPet, replyAt = other, now.Add(replyPause)
	nextReply = now.Add(replyCooldown)
	other.lookAt(clicked)
}

func cancelReply(now time.Time) {
	if replyingPet != nil {
		replyingPet.returnToIdle(now)
		replyingPet = nil
		replyAt = time.Time{}
	}
}

func tickReply(now time.Time) {
	if replyingPet == nil {
		return
	}
	if !replyAt.IsZero() {
		if !now.Before(replyAt) {
			replyingPet.play(wave, replyingPet.actionDuration(wave))
			replyAt = time.Time{}
		}
	} else if !now.Before(replyingPet.expires) {
		cancelReply(now)
	}
}

func lookDirection(dx, dy float64) int {
	return int(math.Round(math.Atan2(dx, -dy)*8/math.Pi)+16) % 16
}

func (p *petWindow) lookAt(other *petWindow) {
	dx := float64(other.position.x - p.position.x)
	dy := float64(other.position.y + other.gazeCenterY - p.position.y - p.gazeCenterY)
	_ = p.present(look, lookDirection(dx, dy))
}

func (p *petWindow) playDuetPose(state int, elapsed time.Duration) {
	clip := p.art.animations[state]
	if elapsed < 0 {
		return
	}
	if elapsed >= clip.total {
		_ = p.present(idle, 0)
		return
	}
	_ = p.present(state, clip.frameAt(elapsed))
}

func (area rect) fit(position point) point {
	return point{
		max(area.left, min(position.x, area.right-cellWidth)),
		max(area.top, min(position.y, area.bottom-cellHeight)),
	}
}

func (area rect) startingSingle() point {
	targets, _ := area.edgeTargets(point{})
	return point{targets.right, targets.middle}
}

func (area rect) resetSingle() point {
	targets, _ := area.edgeTargets(point{})
	return point{targets.right, targets.bottom}
}

func (area rect) resetPair() (point, point) {
	return area.pairAtCorner(edgeSnap{right: true, row: snapBottom})
}

func (area rect) pairAtCorner(corner edgeSnap) (point, point) {
	spacing := min(int32(companionSpacing), max(0, area.right-area.left-cellWidth))
	targets, _ := area.edgeTargets(point{spacing, 0})
	leftPet := corner.target(targets)
	return leftPet, point{leftPet.x + spacing, leftPet.y}
}

func companionPosition(anchor *petWindow, area rect) point {
	origin := area.fit(anchor.position)
	x := origin.x + companionSpacing
	if x+cellWidth > area.right {
		x = origin.x - companionSpacing
	}
	return area.fit(point{x, origin.y})
}

func travelOffset(anchor *petWindow, companionPos point) int32 {
	if companionPos.x < anchor.position.x {
		return -115
	}
	return 115
}

func changeDisplayMode(choice displayMode, visiblePet *petWindow) {
	if choice == mode || petsHidden || activeDuet != nil {
		return
	}
	now := time.Now()
	cancelReply(now)
	previous := mode
	mode = choice
	switch {
	case previous == showBoth:
		anchor := &kong
		if choice == showStell {
			anchor = &stell
		}
		leaving := anchor.companion()
		activeDuet = &duet{started: now, anchor: anchor, leaving: leaving, companionPos: leaving.position,
			travelDX: travelOffset(anchor, leaving.position)}
		activeDuet.tick(now)
	case choice == showBoth:
		returning := visiblePet.companion()
		area := visiblePet.workArea()
		destination := companionPosition(visiblePet, area)
		start := area.fit(point{destination.x + travelOffset(visiblePet, destination), destination.y})
		activeDuet = &duet{started: now, anchor: visiblePet, returning: returning,
			companionPos: destination, travelDX: start.x - destination.x}
		activeDuet.tick(now)
		returning.refreshWindow()
	default:
		replacement := visiblePet.companion()
		replacement.position = visiblePet.workArea().fit(visiblePet.position)
		replacement.returnToIdle(now)
		_ = replacement.present(idle, 0)
		replacement.refreshWindow()
		showWindow.Call(visiblePet.hwnd, 0)
		nextAutomaticAction = now.Add(automaticActionInterval)
	}
}

func (d *duet) finish(now time.Time) {
	if d.leaving != nil {
		showWindow.Call(d.leaving.hwnd, 0)
	} else if d.returning != nil {
		d.returning.position = d.companionPos
		if !petsHidden {
			_ = d.returning.present(idle, 0)
		}
	}
	activeDuet = nil
	if !d.nodding {
		nextAutomaticAction = now.Add(automaticActionInterval)
	}
	for _, pet := range petWindows {
		pet.returnToIdle(now)
		if pet.visible() {
			pet.tick()
		}
	}
}

func (d *duet) tick(now time.Time) {
	elapsed := now.Sub(d.started)
	if d.nodding {
		d.tickNod(now, elapsed)
		return
	}
	anchor, other := d.anchor, d.anchor.companion()
	if d.returning != nil {
		if elapsed < duetTravelTime {
			progress := float64(elapsed) / float64(duetTravelTime)
			other.position = point{d.companionPos.x + int32(float64(d.travelDX)*(1-progress)), d.companionPos.y}
			opacity := byte(255 * math.Min(1, progress/0.72))
			d.presentTravel(other, -d.travelDX, elapsed, opacity)
			return
		}
		other.position = d.companionPos
		d.returning = nil
		d.started = d.started.Add(duetTravelTime)
		elapsed -= duetTravelTime
	}
	const firstWave = 400 * time.Millisecond
	const returnWave = 585 * time.Millisecond
	const afterWaves = 1280 * time.Millisecond
	switch {
	case elapsed < firstWave:
		anchor.lookAt(other)
		other.lookAt(anchor)
	case elapsed < afterWaves:
		anchor.playDuetPose(wave, elapsed-firstWave)
		other.playDuetPose(wave, elapsed-returnWave)
	case d.leaving != nil:
		departureElapsed := elapsed - afterWaves
		if departureElapsed >= duetTravelTime {
			d.finish(now)
			return
		}
		progress := float64(departureElapsed) / float64(duetTravelTime)
		other.position.x = d.companionPos.x + int32(float64(d.travelDX)*progress)
		opacity := byte(255 * math.Min(1, (1-progress)/0.72))
		d.presentTravel(other, d.travelDX, departureElapsed, opacity)
	case elapsed < 2200*time.Millisecond:
		anchor.playDuetPose(jump, elapsed-afterWaves)
		other.playDuetPose(jump, elapsed-afterWaves-120*time.Millisecond)
	default:
		d.finish(now)
	}
}

func (d *duet) presentTravel(p *petWindow, dx int32, elapsed time.Duration, opacity byte) {
	direction := runRight
	if dx < 0 {
		direction = runLeft
	}
	d.anchor.lookAt(p)
	frame := p.art.animations[direction].frameAt(elapsed)
	_ = p.presentOpacity(direction, frame, opacity)
}

func tickPets() {
	if petsHidden {
		return
	}
	if displayRecoveryPending && !inputBusy() {
		displayRecoveryPending = !recoverDisplayPositions()
	}
	if activeDuet != nil {
		activeDuet.tick(time.Now())
		return
	}
	now := time.Now()
	busy := inputBusy()
	if !now.Before(nextWindowRefresh) && !busy {
		nextWindowRefresh = now.Add(2 * time.Second)
		for _, pet := range petWindows {
			if pet.visible() {
				pet.refreshWindow()
			}
		}
	}
	tickReply(now)
	var candidates [len(petWindows)]*petWindow
	count, allIdle := 0, true
	for _, pet := range petWindows {
		if !pet.visible() {
			continue
		}
		if pet == replyingPet && !replyAt.IsZero() {
			if pet.shownState != look || pet.shownFrame < 0 {
				pet.lookAt(pet.companion())
			}
		} else {
			pet.tick()
		}
		candidates[count] = pet
		count++
		allIdle = allIdle && pet.state == idle
	}
	if now.Before(nextAutomaticAction) || busy || !allIdle || replyingPet != nil || count == 0 {
		return
	}
	pet := candidates[rand.IntN(count)]
	nextAutomaticAction = now.Add(automaticActionInterval)
	if count == 2 && rand.Float64() < nodChance {
		startNod(pet, now)
		return
	}
	pet.playAction(automaticActions[rand.IntN(len(automaticActions))])
}

func (p *petWindow) refreshWindow() {
	if minimized, _, _ := isIconic.Call(p.hwnd); minimized != 0 {
		showWindow.Call(p.hwnd, 4) // SW_SHOWNOACTIVATE also restores a minimized window.
	}
	setWindowPos.Call(p.hwnd, ^uintptr(0), 0, 0, 0, 0, noSize|noMove|noActivate|showWindowFlag) // HWND_TOPMOST
	p.shownFrame = -1
}

func run(startHidden bool) error {
	petsHidden = startHidden
	for _, pet := range []struct {
		window        *petWindow
		sprite, daily []byte
	}{{&kong, kongPNG, kongDailyPNG}, {&stell, stellPNG, stellDailyPNG}} {
		art, err := loadArt(pet.sprite, pet.daily)
		if err != nil {
			return fmt.Errorf("%s: %w", pet.window.name, err)
		}
		pet.window.art = art
	}

	setProcessDPIAware.Call()
	instance, _, _ := moduleHandle.Call(0)
	cursor, _, _ := loadCursor.Call(0, 32512)
	icon := applicationIcon(instance)
	class := windowClass{
		proc: syscall.NewCallback(windowProc), instance: instance, cursor: cursor, name: utf16("JeongDdangKongDesktopPet"),
		icon: icon, smallIcon: icon,
	}
	class.bytes = uint32(unsafe.Sizeof(class))
	if ok, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return fmt.Errorf("RegisterClassExW: %w", err)
	}

	kong.position = desktopWorkArea().startingSingle()
	if err := kong.open(class); err != nil {
		return err
	}
	defer kong.close()

	if err := stell.open(class); err != nil {
		return err
	}
	defer stell.close()
	const toolWindow, popupWindow = 0x00000080, 0x80000000
	owner, _, err := createWindow.Call(toolWindow, uintptr(unsafe.Pointer(class.name)), 0, popupWindow,
		0, 0, 0, 0, 0, 0, instance, 0)
	runtime.KeepAlive(class.name)
	if owner == 0 {
		return fmt.Errorf("CreateWindowExW (tray): %w", err)
	}
	trayWindow = owner
	defer destroyWindow.Call(trayWindow)
	taskbarMessage := utf16("TaskbarCreated")
	messageID, _, _ := registerMessage.Call(uintptr(unsafe.Pointer(taskbarMessage)))
	runtime.KeepAlive(taskbarMessage)
	taskbarCreated = uint32(messageID)
	if err := ensureTrayIcon(); err != nil && startHidden {
		return err
	}
	defer removeTrayIcon()

	if !startHidden {
		if err := startAnimationTimer(); err != nil {
			return err
		}
		kong.playAction(wave)
		showWindow.Call(kong.hwnd, 4)
		nextAutomaticAction = kong.expires.Add(automaticActionInterval)
	}

	for {
		var msg message
		value, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		switch int32(value) {
		case -1:
			return fmt.Errorf("GetMessageW: %w", err)
		case 0:
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func main() {
	runtime.LockOSThread()
	startHidden := len(os.Args) == 2 && os.Args[1] == trayArgument
	if err := run(startHidden); err != nil && !startHidden {
		title := utf16("Dajeongz")
		detail := utf16("Dajeongz 无法启动。\n\n" + err.Error())
		messageBox.Call(0, uintptr(unsafe.Pointer(detail)), uintptr(unsafe.Pointer(title)), 0x0010)
		runtime.KeepAlive(title)
		runtime.KeepAlive(detail)
	}
}

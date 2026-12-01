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
	failed
	waiting
	_ // Sprite sheet row reserved for the former working action.
	cheer
	look
)

type animation struct {
	durations []int
	frames    [][]byte
	total     time.Duration
}

var animationTiming = [...]animation{
	{durations: []int{280, 110, 110, 140, 140, 320}},
	{durations: []int{120, 120, 120, 120, 120, 120, 120, 220}},
	{durations: []int{120, 120, 120, 120, 120, 120, 120, 220}},
	{durations: []int{140, 140, 140, 280}},
	{durations: []int{140, 140, 140, 140, 280}},
	{durations: []int{140, 140, 140, 140, 140, 140, 140, 240}},
	{durations: []int{150, 150, 150, 150, 150, 260}},
	{},
	{durations: []int{150, 150, 150, 150, 150, 280}},
}

var automaticActions = [...]int{wave, jump, waiting, cheer, failed}

const automaticActionInterval = 20 * time.Second

var nextAutomaticAction time.Time

type petArt struct {
	animations [len(animationTiming)]animation
	lookFrames [16][]byte
}

func loadArt(spritePNG []byte) (*petArt, error) {
	atlas, err := png.Decode(bytes.NewReader(spritePNG))
	if err != nil {
		return nil, err
	}
	if atlas.Bounds() != image.Rect(0, 0, 8*cellWidth, 11*cellHeight) {
		return nil, fmt.Errorf("unexpected sprite sheet dimensions")
	}

	art := &petArt{animations: animationTiming}
	for row := range art.animations {
		clip := &art.animations[row]
		for col, ms := range clip.durations {
			clip.frames = append(clip.frames, layerPixels(atlas, col, row))
			clip.total += time.Duration(ms) * time.Millisecond
		}
	}
	for index := range art.lookFrames {
		art.lookFrames[index] = layerPixels(atlas, index%8, 9+index/8)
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
	menuSolo          = 201
	menuLock          = 202
	menuResetPosition = 203
	menuHide          = 204
	menuShow          = 205
)

type petWindow struct {
	name                                   string
	art                                    *petArt
	gazeCenterY                            int32
	hwnd, memoryDC, bitmap, previousBitmap uintptr
	pixels                                 []byte
	position, dragStart, dragOrigin        point
	startupPosition                        point
	mouseDown, dragged, menuOpen           bool
	state, shownState, shownFrame          int
	started, expires                       time.Time
	idleBlinkInterval                      time.Duration
	dragDirection                          int
	dragReferenceX                         int32
	snapAxis                               alignmentAxis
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

var kong = petWindow{name: kongName, gazeCenterY: 95, shownState: -1, shownFrame: -1}
var stell = petWindow{name: stellName, gazeCenterY: 105, shownState: -1, shownFrame: -1}
var petsHidden, trayInstalled bool
var trayWindow uintptr
var trayMenuOpen bool
var taskbarCreated uint32
var nextWindowRefresh time.Time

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
	var pixels []byte
	if state == look {
		pixels = p.art.lookFrames[frame]
	} else {
		pixels = p.art.animations[state].frames[frame]
	}
	copy(p.pixels, pixels)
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
	case waiting, cheer, failed:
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
	if petsLocked && !solo && p.companion().mouseDown && p.companion().dragged {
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
	if petsLocked && !solo {
		other := p.companion()
		other.returnToIdle(now)
		other.tick()
	}
	p.tick()
}

func (p *petWindow) moveDrag(cursor point) {
	dx, dy := cursor.x-p.dragStart.x, cursor.y-p.dragStart.y
	locked := petsLocked && !solo
	if !p.dragged {
		if int64(dx)*int64(dx)+int64(dy)*int64(dy) < 16 {
			return
		}
		p.dragged = true
		now := time.Now()
		if activeDuet != nil && !activeDuet.farewell {
			activeDuet.finish(now)
		} else {
			p.returnToIdle(now)
			if locked {
				p.companion().returnToIdle(now)
			}
		}
	}
	position := point{p.dragOrigin.x + dx, p.dragOrigin.y + dy}
	if !solo && !locked {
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

	items := []struct {
		id    int
		title string
	}{
		{idle + menuOffset, "恢复待机"},
		{wave + menuOffset, "挥手"},
		{jump + menuOffset, "跳一下"},
		{waiting + menuOffset, "等待"},
		{cheer + menuOffset, "加油"},
		{failed + menuOffset, "沮丧"},
	}
	for _, item := range items {
		label := utf16(item.title)
		appendMenu.Call(menu, 0, uintptr(item.id), uintptr(unsafe.Pointer(label)))
		runtime.KeepAlive(label)
	}
	appendMenu.Call(menu, 0x0800, 0, 0)
	soloLabel := utf16("仅显示 JEONG DDANG KONG")
	soloFlags := uintptr(0)
	if solo {
		soloFlags = 0x0008 // MF_CHECKED
	}
	appendMenu.Call(menu, soloFlags, menuSolo, uintptr(unsafe.Pointer(soloLabel)))
	runtime.KeepAlive(soloLabel)
	lockLabel := utf16("锁定两只桌宠")
	lockFlags := uintptr(0)
	if petsLocked {
		lockFlags |= 0x0008 // MF_CHECKED
	}
	if solo {
		lockFlags |= 0x0001 // MF_GRAYED
	}
	appendMenu.Call(menu, lockFlags, menuLock, uintptr(unsafe.Pointer(lockLabel)))
	runtime.KeepAlive(lockLabel)
	resetLabel := utf16("重置位置")
	appendMenu.Call(menu, 0, menuResetPosition, uintptr(unsafe.Pointer(resetLabel)))
	runtime.KeepAlive(resetLabel)
	addMenuLabel(menu, menuHide, "暂时隐藏")
	exitLabel := utf16("退出桌宠")
	appendMenu.Call(menu, 0, menuExit, uintptr(unsafe.Pointer(exitLabel)))
	runtime.KeepAlive(exitLabel)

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
	case menuSolo:
		toggleSolo()
	case menuLock:
		petsLocked = !petsLocked
	case menuResetPosition:
		if kong.movePair(kong.startupPosition, stell.startupPosition) {
			petsLocked = true
		}
	case menuHide:
		hidePets()
	default:
		state := int(choice) - menuOffset
		p.play(state, p.actionDuration(state))
	}
}

func addMenuLabel(menu, id uintptr, text string) {
	label := utf16(text)
	appendMenu.Call(menu, 0, id, uintptr(unsafe.Pointer(label)))
	runtime.KeepAlive(label)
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
	copy(data.tip[:], syscall.StringToUTF16(kongName+" & "+stellName))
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

func hidePets() {
	if petsHidden || kong.mouseDown || stell.mouseDown {
		return
	}
	if !installTrayIcon() {
		msg, title := utf16("暂时无法添加系统托盘图标。"), utf16(kongName)
		messageBox.Call(kong.hwnd, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x0030)
		runtime.KeepAlive(msg)
		runtime.KeepAlive(title)
		return
	}
	if activeDuet != nil {
		activeDuet.finish(time.Now())
	}
	petsHidden = true
	showWindow.Call(stell.hwnd, 0)
	showWindow.Call(kong.hwnd, 0)
}

func restorePets() {
	if petsHidden {
		petsHidden = false
		nextAutomaticAction = time.Now().Add(automaticActionInterval)
	}
	nextWindowRefresh = time.Time{}
	tickPets()
}

func showTrayMenu() {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	if petsHidden {
		addMenuLabel(menu, menuShow, "显示桌宠")
	} else {
		addMenuLabel(menu, menuHide, "暂时隐藏")
	}
	addMenuLabel(menu, menuExit, "退出桌宠")
	cursor := moveCursorPosition()
	trayMenuOpen = true
	setForeground.Call(trayWindow)
	choice, _, _ := trackPopupMenu.Call(menu, 0x0182, uintptr(cursor.x), uintptr(cursor.y), 0, trayWindow, 0)
	trayMenuOpen = false
	postMessage.Call(trayWindow, 0, 0, 0) // Let the next tray menu dismiss normally.
	nextWindowRefresh = time.Time{}
	switch choice {
	case menuShow:
		restorePets()
	case menuHide:
		hidePets()
	case menuExit:
		postQuitMessage.Call(0)
	}
}

func windowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if hwnd == trayWindow {
		if taskbarCreated != 0 && msg == taskbarCreated {
			trayInstalled = false
			if !installTrayIcon() {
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
	case wmDisplayChange, wmCompositionChanged:
		nextWindowRefresh = time.Time{}
	case wmTimer:
		tickPets()
	case wmLeftDown:
		if activeDuet != nil && activeDuet.farewell {
			return 0
		}
		pet.mouseDown, pet.dragged = true, false
		pet.dragStart, pet.dragOrigin = moveCursorPosition(), pet.position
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
			pet.mouseDown = false
			releaseCapture.Call()
			if pet.dragged {
				pet.finishDrag()
			} else if activeDuet == nil {
				pet.play(wave, pet.art.animations[wave].total)
			}
		}
	case wmCancelMode, wmCaptureChanged:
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
		if activeDuet == nil && !kong.mouseDown && !stell.mouseDown {
			pet.showMenu()
		}
	case wmDestroy:
		if pet == &kong {
			killTimer.Call(hwnd, 1)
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
	if monitor, _, _ := monitorFromWindow.Call(p.hwnd, 2); monitor != 0 {
		var info monitorInfo
		info.bytes = uint32(unsafe.Sizeof(info))
		if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
			return info.work
		}
	}
	return desktopWorkArea()
}

type duet struct {
	started       time.Time
	farewell      bool
	arriving      bool
	companionSpot point
	exitDX        int32
	departureRun  int
}

const duetTravelTime = 780 * time.Millisecond

var activeDuet *duet
var solo bool
var petsLocked = true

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

func companionPosition() point {
	area := kong.workArea()
	x := kong.position.x + 160
	if x+cellWidth > area.right {
		x = kong.position.x - 160
	}
	return point{
		max(area.left, min(x, area.right-cellWidth)),
		max(area.top, min(kong.position.y, area.bottom-cellHeight)),
	}
}

func startDuet(farewell bool) {
	scene := &duet{started: time.Now(), farewell: farewell, companionSpot: stell.position, exitDX: 115, departureRun: runRight}
	if stell.position.x < kong.position.x {
		scene.exitDX, scene.departureRun = -115, runLeft
	}
	activeDuet = scene
}

func toggleSolo() {
	if !solo {
		startDuet(true)
		return
	}
	solo = false
	stell.position = companionPosition()
	startDuet(false)
	activeDuet.arriving = true
	activeDuet.tick(activeDuet.started)
	showWindow.Call(stell.hwnd, 4)
}

func (d *duet) finish(now time.Time) {
	if d.farewell {
		showWindow.Call(stell.hwnd, 0)
		solo = true
	} else if d.arriving {
		_ = stell.present(idle, 0)
	}
	activeDuet = nil
	nextAutomaticAction = now.Add(automaticActionInterval)
	kong.returnToIdle(now)
	stell.returnToIdle(now)
	kong.tick()
	if !solo {
		stell.tick()
	}
}

func (d *duet) tick(now time.Time) {
	elapsed := now.Sub(d.started)
	if d.arriving {
		if elapsed < duetTravelTime {
			progress := float64(elapsed) / float64(duetTravelTime)
			stell.position.x = d.companionSpot.x + int32(float64(d.exitDX)*(1-progress))
			direction := runLeft
			if d.departureRun == runLeft {
				direction = runRight
			}
			kong.lookAt(&stell)
			frame := stell.art.animations[direction].frameAt(elapsed)
			opacity := byte(255 * math.Min(1, progress/0.72))
			_ = stell.presentOpacity(direction, frame, opacity)
			return
		}
		stell.position = d.companionSpot
		d.arriving = false
		d.started = d.started.Add(duetTravelTime)
		elapsed -= duetTravelTime
	}
	const firstWave = 400 * time.Millisecond
	const returnWave = 585 * time.Millisecond
	const afterWaves = 1280 * time.Millisecond
	switch {
	case elapsed < firstWave:
		kong.lookAt(&stell)
		stell.lookAt(&kong)
	case elapsed < afterWaves:
		kong.playDuetPose(wave, elapsed-firstWave)
		stell.playDuetPose(wave, elapsed-returnWave)
	case d.farewell:
		departureElapsed := elapsed - afterWaves
		if departureElapsed >= duetTravelTime {
			d.finish(now)
			return
		}
		progress := float64(departureElapsed) / float64(duetTravelTime)
		stell.position.x = d.companionSpot.x + int32(float64(d.exitDX)*progress)
		kong.lookAt(&stell)
		frame := stell.art.animations[d.departureRun].frameAt(departureElapsed)
		opacity := byte(255 * math.Min(1, (1-progress)/0.72))
		_ = stell.presentOpacity(d.departureRun, frame, opacity)
	case elapsed < 2200*time.Millisecond:
		kong.playDuetPose(jump, elapsed-afterWaves)
		stell.playDuetPose(jump, elapsed-afterWaves-120*time.Millisecond)
	default:
		d.finish(now)
	}
}

func tickPets() {
	if petsHidden {
		return
	}
	if activeDuet != nil {
		activeDuet.tick(time.Now())
		return
	}
	now := time.Now()
	if !now.Before(nextWindowRefresh) && !trayMenuOpen && !kong.menuOpen && !stell.menuOpen && !kong.mouseDown && !stell.mouseDown {
		nextWindowRefresh = now.Add(2 * time.Second)
		kong.refreshWindow()
		if !solo {
			stell.refreshWindow()
		}
	}
	kong.tick()
	if !solo {
		stell.tick()
	}
	if now.Before(nextAutomaticAction) || trayMenuOpen || kong.state != idle || kong.mouseDown || kong.menuOpen {
		return
	}
	if !solo && (stell.state != idle || stell.mouseDown || stell.menuOpen) {
		return
	}
	pet := &kong
	if !solo && rand.IntN(2) == 1 {
		pet = &stell
	}
	state := automaticActions[rand.IntN(len(automaticActions))]
	nextAutomaticAction = now.Add(automaticActionInterval)
	pet.play(state, pet.actionDuration(state))
}

func (p *petWindow) refreshWindow() {
	if minimized, _, _ := isIconic.Call(p.hwnd); minimized != 0 {
		showWindow.Call(p.hwnd, 4) // SW_SHOWNOACTIVATE also restores a minimized window.
	}
	setWindowPos.Call(p.hwnd, ^uintptr(0), 0, 0, 0, 0, noSize|noMove|noActivate|showWindowFlag) // HWND_TOPMOST
	p.shownFrame = -1
}

func run() error {
	for _, pet := range []struct {
		window *petWindow
		sprite []byte
	}{{&kong, kongPNG}, {&stell, stellPNG}} {
		art, err := loadArt(pet.sprite)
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

	area := desktopWorkArea()
	kong.position = point{max(area.left, area.right-2*cellWidth-24), max(area.top, area.bottom-cellHeight-24)}
	if err := kong.open(class); err != nil {
		return err
	}
	defer kong.close()

	stell.position = companionPosition()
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
	installTrayIcon()
	defer removeTrayIcon()
	kong.startupPosition, stell.startupPosition = kong.position, stell.position

	if timer, _, err := setTimer.Call(kong.hwnd, 1, 30, 0); timer == 0 {
		return fmt.Errorf("SetTimer: %w", err)
	}
	showWindow.Call(kong.hwnd, 4)
	showWindow.Call(stell.hwnd, 4)
	startDuet(false)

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
	if err := run(); err != nil {
		title := utf16(kongName)
		detail := utf16("JEONG DDANG KONG 无法启动。\n\n" + err.Error())
		messageBox.Call(0, uintptr(unsafe.Pointer(detail)), uintptr(unsafe.Pointer(title)), 0x0010)
		runtime.KeepAlive(title)
		runtime.KeepAlive(detail)
	}
}

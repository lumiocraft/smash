//go:build windows

// Package overlay draws the toddler toy full screen and locks the keyboard to it until a parent
// holds the exit keys.
package overlay

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/lumiocraft/lumio-smash/internal/smash"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessage         = user32.NewProc("PostMessageW")
	pSetTimer            = user32.NewProc("SetTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pGetClassName        = user32.NewProc("GetClassNameW")
	pIsIconic            = user32.NewProc("IsIconic")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pBeep            = kernel32.NewProc("Beep")
	pSetHook         = user32.NewProc("SetWindowsHookExW")
	pUnhook          = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHook    = user32.NewProc("CallNextHookEx")
	pGetMetrics      = user32.NewProc("GetSystemMetrics")
	pGetAsyncKey     = user32.NewProc("GetAsyncKeyState")
	pStretchDIBits   = gdi32.NewProc("StretchDIBits")
	pSetStretchMode  = gdi32.NewProc("SetStretchBltMode")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmNcHitTest   = 0x0084
	wmNcLDblClk   = 0x00A3
	wmNcRButtonUp = 0x00A5
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmRButtonUp   = 0x0205
	wmApp         = 0x8000
	htCaption     = 2

	wsPopup        = 0x80000000
	wsExLayered    = 0x00080000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	ulwAlpha       = 2
	acSrcOver      = 0
	acSrcAlpha     = 1
	swShow         = 5
	swpNoSize      = 0x1
	swpNoMove      = 0x2
	swpNoZOrder    = 0x4
	swpNoActivate  = 0x10
	spiGetWorkArea = 0x30
	mfString       = 0
	mfChecked      = 8
	mfGrayed       = 1
	mfSeparator    = 0x800
	mfPopup        = 0x10
	tpmRightButton = 0x2
	tpmReturnCmd   = 0x100
	nimAdd         = 0
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idRecord   = 5
	idCounter  = 6
	idReact    = 7
	idLookBase = 20
	idPalBase  = 40
	idBgBase   = 60
	idSizeBase = 80

	trayMsg    = wmApp + 1
	timerID    = 1
	runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue   = "LumioGroove"
	repoURL    = "https://github.com/lumiocraft/lumio-groove"
)

var hwndTopmost = ^uintptr(0)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

// Options are the command-line overrides.
type Options struct {
	Minutes int
	Quiet   bool
}

const (
	whKeyboardLL = 13
	wmLButtonDn  = 0x0201
	wmEraseBkgnd = 0x0014
	vkEscape     = 0x1B
	vkF12        = 0x7B
	smCxScreen   = 0
	smCyScreen   = 1
	stageW       = 480
	stageH       = 270
	exitHold     = 2 * time.Second
)

type app struct {
	hwnd     uintptr
	hook     uintptr
	model    *smash.Model
	canvas   *smash.Canvas
	sw, sh   int
	last     time.Time
	started  time.Time
	opts     Options
	held     map[uint32]bool
	exitAt   time.Time
	bits     []byte
	frames   int
	scripted bool
	notes    chan int
}

var theApp *app

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

// Run covers the screen, takes over the keyboard and blocks until a parent
// holds the exit keys, the timer ends, or something goes wrong.
func Run(version string, opts Options) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()
	name := u16(`Local\LumioSmashSingleton`)
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return fmt.Errorf("mutex: %w", err)
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		return nil
	}
	a := &app{opts: opts, last: time.Now(), started: time.Now(), held: map[uint32]bool{}}
	theApp = a
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()
	if !opts.Quiet {
		go a.player()
	}
	cb := syscall.NewCallback(hookProc)
	inst, _, _ := pGetModuleHandle.Call(0)
	a.hook, _, _ = pSetHook.Call(whKeyboardLL, cb, inst, 0)
	if a.hook == 0 {
		// Without the hook the toy still works for clicks; keys reach other
		// programs, so say so rather than pretend to be locked.
		fmt.Fprintln(os.Stderr, "lumio-smash: could not take over the keyboard; keys will not be locked")
	}
	pSetTimer.Call(a.hwnd, timerID, 33, 0)
	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// SelfTest opens the window (without the keyboard hook) and runs frames.
func SelfTest() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()
	a := &app{last: time.Now(), started: time.Now(), held: map[uint32]bool{}, scripted: true}
	theApp = a
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()
	for i := 0; i < 120; i++ {
		if i%6 == 0 {
			a.model.Spawn(rune('A'+i%26), -1, -1)
		}
		a.step(1.0 / 30)
	}
	if a.frames < 100 || a.model.Count < 15 {
		return fmt.Errorf("frames %d, pops %d", a.frames, a.model.Count)
	}
	if err := writeSnapshot(a); err != nil {
		return err
	}
	return nil
}

func (a *app) init() error {
	a.model = smash.NewModel(time.Now().UnixNano())
	a.canvas = smash.NewCanvas(stageW, stageH, 2)
	a.bits = make([]byte, stageW*stageH*4)
	w, _, _ := pGetMetrics.Call(smCxScreen)
	h, _, _ := pGetMetrics.Call(smCyScreen)
	a.sw, a.sh = int(w), int(h)
	if a.sw < 320 || a.sh < 240 {
		a.sw, a.sh = 1280, 720
	}
	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("LumioSmashWindow")
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		Cursor:    cur,
		ClassName: cls,
	}
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	hwnd, _, e := pCreateWindowEx.Call(
		wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Lumio Smash"))), wsPopup,
		0, 0, uintptr(a.sw), uintptr(a.sh), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", e)
	}
	a.hwnd = hwnd
	a.notes = make(chan int, 8)
	pShowWindow.Call(hwnd, swShow)
	pSetForegroundWindow.Call(hwnd)
	return nil
}

func (a *app) shutdown() {
	if a.hook != 0 {
		pUnhook.Call(a.hook)
		a.hook = 0
	}
	if a.hwnd != 0 {
		pDestroyWindow.Call(a.hwnd)
		a.hwnd = 0
	}
}

// player plays queued notes one at a time so Beep never blocks the toy.
func (a *app) player() {
	for hz := range a.notes {
		pBeep.Call(uintptr(hz), 110)
	}
}

func (a *app) note(vk uint32) {
	if a.opts.Quiet || a.notes == nil {
		return
	}
	select {
	case a.notes <- smash.NoteFor(vk):
	default: // drop notes rather than lag behind a mash
	}
}

func label(vk uint32) rune {
	switch {
	case vk >= 0x30 && vk <= 0x39, vk >= 0x41 && vk <= 0x5A:
		return rune(vk)
	}
	return 0
}

// hookProc swallows every key. It runs on our own thread inside GetMessage.
func hookProc(nCode int32, wParam, lParam uintptr) uintptr {
	a := theApp
	if nCode < 0 || a == nil {
		r, _, _ := pCallNextHook.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}
	vk := *(*uint32)(ptr(lParam))
	down := wParam == 0x100 || wParam == 0x104
	up := wParam == 0x101 || wParam == 0x105
	if down {
		first := !a.held[vk]
		a.held[vk] = true
		if first {
			a.model.Spawn(label(vk), -1, -1)
			a.note(vk)
		}
	} else if up {
		a.held[vk] = false
	}
	if a.held[vkEscape] && a.held[vkF12] {
		if a.exitAt.IsZero() {
			a.exitAt = time.Now().Add(exitHold)
		}
	} else {
		a.exitAt = time.Time{}
	}
	return 1
}

// ptr turns an address handed out by Windows into a pointer.
func ptr(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

func (a *app) step(dt float64) {
	a.model.Update(dt)
	a.draw()
	a.frames++
}

func (a *app) tick() {
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	if !a.exitAt.IsZero() && now.After(a.exitAt) {
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
		return
	}
	if a.opts.Minutes > 0 && now.Sub(a.started) > time.Duration(a.opts.Minutes)*time.Minute {
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
		return
	}
	a.step(dt)
}

func (a *app) draw() {
	a.canvas.Clear()
	smash.Draw(a.canvas, a.model)
	img := a.canvas.Downsample()
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = px[i+2], px[i+1], px[i], 255
	}
	hdc, _, _ := pGetDC.Call(a.hwnd)
	if hdc == 0 {
		return
	}
	bi := bitmapInfoHeader{Size: 40, Width: stageW, Height: -stageH, Planes: 1, BitCount: 32}
	pSetStretchMode.Call(hdc, 4)
	pStretchDIBits.Call(hdc, 0, 0, uintptr(a.sw), uintptr(a.sh), 0, 0, stageW, stageH,
		uintptr(unsafe.Pointer(&a.bits[0])), uintptr(unsafe.Pointer(&bi)), 0, 0x00CC0020)
	pReleaseDC.Call(a.hwnd, hdc)
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmEraseBkgnd:
			return 1
		case wmLButtonDn:
			x := float64(int16(lParam&0xffff)) / float64(a.sw)
			y := float64(int16((lParam>>16)&0xffff)) / float64(a.sh)
			a.model.Spawn(0, x, y)
			a.note(uint32(a.model.Count))
			return 0
		case wmClose, wmEndSession:
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

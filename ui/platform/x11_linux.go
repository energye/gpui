//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build linux

package platform

import (
	"fmt"
	"math"
	"os"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

// x11Backend implements Backend for Xlib (Display* + Window). It is split
// into three concerns: Create/Adopt (window lifecycle), x11Host (event pump),
// and capability probing (IME nil for now; XIM lands with the IME milestone).
type x11Backend struct{}

func init() { Register(PlatformX11, &x11Backend{}) }

func (b *x11Backend) Kind() PlatformKind { return PlatformX11 }

// Create opens an X11 window and returns it wired to an event pump.
func (b *x11Backend) Create(opts Options) (*Window, error) {
	return x11Create(opts)
}

// Adopt binds an existing X11 Display*/Window pair (embedding).
// Size is probed via XGetGeometry when available; falls back to defaults.
func (b *x11Backend) Adopt(ns NativeSurface) (*Window, error) {
	if ns.Display == 0 || ns.Window == 0 {
		return nil, fmt.Errorf("x11: adopt needs Display and Window handles")
	}
	lib, err := x11OpenLib()
	if err != nil {
		return nil, err
	}
	st := &x11State{
		display:              ns.Display,
		window:               ns.Window,
		w:                    640,
		h:                    480,
		scale:                1,
		keycodeToKeysym:      x11KeycodeToKeysym(lib),
		translateCoordinates: lib.translateCoordinates,
		lib:                  lib,
	}
	if w, h, ok := x11GetGeometry(st); ok {
		st.w, st.h = w, h
	}
	// Adopted windows follow the live desktop scale like created ones.
	if s := x11ScaleSource(st); s != 1 {
		st.scale = s
	}
	h := &x11Host{st: st, lib: lib}
	h.bindWakes()
	// Atoms are resolved lazily by the controller (resolveAtoms on demand);
	// root stays 0 here → EWMH ops (RequestMove/state toggles) return
	// ErrUnsupported for adopted windows until atoms are probed.
	clip := clipForX11(h)
	h.clip = clip
	return newWindow(h, PlatformX11, nil, clip, &x11Controller{h: h}, h.destroy), nil
}

// --- Xlib binding (purego, no CGO) ---

const (
	xKeyPress         = 2
	xKeyRelease       = 3
	xButtonPress      = 4
	xButtonRelease    = 5
	xMotionNotify     = 6
	xExpose           = 12
	xDestroyNotify    = 17
	xConfigureNotify  = 22
	xClientMessage    = 33
	xNone             = 0
	xNorthWestGravity = 1
	xWhenMapped       = 1
	xCWBackPixmap     = 1 << 0
	xCWBitGravity     = 1 << 4
	xCWWinGravity     = 1 << 5
	xCWBackingStore   = 1 << 6

	xKeyPressMask        = 1 << 0
	xKeyReleaseMask      = 1 << 1
	xButtonPressMask     = 1 << 2
	xButtonReleaseMask   = 1 << 3
	xPointerMotionMask   = 1 << 6
	xExposureMask        = 1 << 15
	xStructureNotifyMask = 1 << 17

	xEventMask = xStructureNotifyMask | xExposureMask |
		xButtonPressMask | xButtonReleaseMask | xPointerMotionMask |
		xKeyPressMask | xKeyReleaseMask | xFocusChangeMask |
		xVisibilityChangeMask | xPropertyChangeMask | xEnterWindowMask | xLeaveWindowMask
)

// XSizeHints flags.
const (
	pSize     = 1 << 3
	pMinSize  = 1 << 4
	pMaxSize  = 1 << 5
	pBaseSize = 1 << 8
)

// X event field offsets (linux amd64 Xlib layout — matches exhost verified).
const (
	xevTypeOff          = 0
	xevSerialOff        = 8  // last server-processed request serial at event time
	xevXOff             = 48 // XConfigureEvent x
	xevYOff             = 52 // XConfigureEvent y
	xevWidthOff         = 56 // XConfigureEvent
	xevHeightOff        = 60
	xevClientData0Off   = 56 // XClientMessageEvent.data.l[0]
	xevAtomOff          = 40 // XPropertyEvent.atom
	xevWindowOff        = 32 // XPropertyEvent.window (also ClientMessage/Crossing window)
	xevPointerXOff      = 64
	xevPointerYOff      = 68
	xevButtonOff        = 84 // button (press/release) or keycode (key)
	xevKeycodeOff       = 84
	xevStateOff         = 88 // XVisibilityEvent.state
	xevKeyStateOff      = 80 // XKeyEvent.state
	xevKeyTimeOff       = 56 // XKeyEvent.time (Time is 8 bytes)
	xevFocusModeOff     = 40 // XFocusChangeEvent.mode (NotifyGrab = grab break)
	xevCrossModeOff     = 80 // XCrossingEvent.mode (NotifyGrab = pointer grabbed away)
	xevPresentWindowOff = 32
	xGenericEvent       = 35 // X generic-extension event (XI2 touch arrives here)
)

// XI2 touch event types + selection constants.
const (
	xiTouchBegin  = 18
	xiTouchUpdate = 19
	xiTouchEnd    = 20
	xiAllMaster   = 1 // XIAllMasterDevices
)

// XIDeviceEvent field offsets: doubles are native
// doubles after XGetEventData conversion (wire FP1616 handled by libXi).
const (
	xiEvExtensionOff = 32
	xiEvTypeOff      = 36
	xiEvDetailOff    = 56  // touch ID for touch events
	xiEvXOff         = 104 // event_x (window-relative)
	xiEvYOff         = 112 // event_y (window-relative)
)

// X event codes + mask bits.
const (
	xFocusChangeMask      = 1 << 21
	xVisibilityChangeMask = 1 << 16
	xPropertyChangeMask   = 1 << 22
	xEnterWindowMask      = 1 << 4
	xLeaveWindowMask      = 1 << 5
	xFocusIn              = 9
	xFocusOut             = 10
	xVisibilityNotify     = 15
	xMappingNotify        = 34
	xEnterNotify          = 7
	xLeaveNotify          = 8
	xMapNotify            = 19
	xUnmapNotify          = 18
	xReparentNotify       = 21
)

// Common X11 keysyms.
const (
	xkTab    = 0xff09
	xkReturn = 0xff0d
	xkSpace  = 0x0020
	xkShiftL = 0xffe1
	xkShiftR = 0xffe2
)

const xShiftMask = 1 << 0   // X11 ShiftMask
const xLockMask = 1 << 1    // X11 LockMask (CapsLock)
const xControlMask = 1 << 2 // X11 ControlMask
const xMod1Mask = 1 << 3    // X11 Mod1Mask (Alt on most layouts)
const xMod4Mask = 1 << 6    // X11 Mod4Mask (Super/Meta on most layouts)

// X11 notify modes.
// FocusOut or LeaveNotify with a grab mode means another client grabbed the
// input mid-gesture: the ongoing pointer sequence is aborted, not released.
const (
	xNotifyNormal       = 0
	xNotifyGrab         = 1
	xNotifyUngrab       = 2
	xNotifyWhileGrabbed = 3
)

// xSizeHints subset — layout matches linux/amd64 libX11.
type xSizeHints struct {
	Flags      int64
	X, Y       int32
	Width      int32
	Height     int32
	MinWidth   int32
	MinHeight  int32
	MaxWidth   int32
	MaxHeight  int32
	WidthInc   int32
	HeightInc  int32
	MinAspectN int32
	MinAspectD int32
	MaxAspectN int32
	MaxAspectD int32
	BaseWidth  int32
	BaseHeight int32
	WinGravity int32
}

// xClassHint.
type xClassHint struct {
	ResName  *byte
	ResClass *byte
}

type x11Lib struct {
	lib uintptr
	// dynamic funcs (set per open to keep the struct small)
	keycodeToKeysym         func(dpy uintptr, keycode uint, index int) uintptr
	closeDisplay            func(dpy uintptr) int
	translateCoordinates    func(dpy uintptr, src uintptr, dest uintptr, srcX int32, srcY int32, destX *int32, destY *int32, child *uintptr) int
	xkbGetState             func(dpy uintptr, deviceSpec uint, state unsafe.Pointer) int
	xkbKeycodeToKeysym      func(dpy uintptr, keycode uint, group int, level int) uintptr
	xLookupString           func(ev unsafe.Pointer, str *byte, nbytes int, keysym *uintptr, status unsafe.Pointer) int
	xRefreshKeyboardMapping func(ev unsafe.Pointer) int
	resourceManagerString   func(dpy uintptr) *byte
}

func x11OpenLib() (*x11Lib, error) {
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		lib, err = purego.Dlopen("libX11.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	}
	if err != nil {
		return nil, err
	}
	x := &x11Lib{lib: lib}
	purego.RegisterLibFunc(&x.keycodeToKeysym, lib, "XKeycodeToKeysym")
	purego.RegisterLibFunc(&x.closeDisplay, lib, "XCloseDisplay")
	purego.RegisterLibFunc(&x.translateCoordinates, lib, "XTranslateCoordinates")
	purego.RegisterLibFunc(&x.resourceManagerString, lib, "XResourceManagerString")
	// XKB / XIM helpers are optional: missing symbols are tolerated (fallback to legacy path)
	if _, err := purego.Dlsym(lib, "XkbGetState"); err == nil {
		purego.RegisterLibFunc(&x.xkbGetState, lib, "XkbGetState")
	}
	if _, err := purego.Dlsym(lib, "XkbKeycodeToKeysym"); err == nil {
		purego.RegisterLibFunc(&x.xkbKeycodeToKeysym, lib, "XkbKeycodeToKeysym")
	}
	if _, err := purego.Dlsym(lib, "XLookupString"); err == nil {
		purego.RegisterLibFunc(&x.xLookupString, lib, "XLookupString")
	}
	if _, err := purego.Dlsym(lib, "XRefreshKeyboardMapping"); err == nil {
		purego.RegisterLibFunc(&x.xRefreshKeyboardMapping, lib, "XRefreshKeyboardMapping")
	}
	return x, nil
}

// x11TranslateToRoot 将窗口内坐标经 XTranslateCoordinates 转根窗口物理坐标
// B6 已修复：经 XTranslateCoordinates 后由 x11RandRAdjust 做多显多屏修正，见 x11_randr_linux.go。
func x11TranslateToRoot(st *x11State, x, y int) (int, int, bool) {
	if st == nil || st.display == 0 || st.window == 0 || st.root == 0 {
		return x, y, false
	}
	var dx, dy int32
	var child uintptr
	if st.translateCoordinates == nil {
		return x, y, false
	}
	ok := st.translateCoordinates(st.display, st.window, st.root, int32(x), int32(y), &dx, &dy, &child)
	if ok == 0 {
		return x, y, false
	}
	return int(dx), int(dy), true
}

// x11Create opens a new X11 window.
func x11Create(opts Options) (*Window, error) {
	w, h, title := opts.Width, opts.Height, opts.Title
	if w < 1 {
		w = 640
	}
	if h < 1 {
		h = 480
	}
	if !HasX11Display() {
		return nil, fmt.Errorf("x11: DISPLAY not set")
	}
	lib, err := x11OpenLib()
	if err != nil {
		return nil, err
	}
	var (
		xInitThreads      func() int
		xOpenDisplay      func(name *byte) uintptr
		xDefaultScreen    func(dpy uintptr) int
		xRootWindow       func(dpy uintptr, screen int) uintptr
		xCreateSimple     func(dpy uintptr, parent uintptr, x, y int, width, height, borderWidth uint, border, background uint64) uintptr
		xSetBgPixmap      func(dpy uintptr, win uintptr, pixmap uintptr) int
		xChangeAttr       func(dpy uintptr, win uintptr, valueMask uint64, attrs unsafe.Pointer) int
		xMapWindow        func(dpy uintptr, win uintptr) int
		xFlush            func(dpy uintptr) int
		xDestroyWindow    func(dpy uintptr, win uintptr) int
		xStoreName        func(dpy uintptr, win uintptr, name *byte) int
		xSelectInput      func(dpy uintptr, win uintptr, mask int64) int
		xPending          func(dpy uintptr) int
		xNextEvent        func(dpy uintptr, ev *byte) int
		xPeekEvent        func(dpy uintptr, ev *byte) int
		xNextRequest      func(dpy uintptr) uint64
		xInternAtom       func(dpy uintptr, name *byte, onlyIfExists int) uintptr
		xSetWMProtocols   func(dpy uintptr, win uintptr, protocols *uintptr, count int) int
		xSetWMNormalHints func(dpy uintptr, win uintptr, hints *xSizeHints) int
		xSetClassHint     func(dpy uintptr, win uintptr, hint *xClassHint) int
		xChangeProperty   func(dpy uintptr, win uintptr, property, typ uintptr, format int, mode int, data *byte, nelements int) int
		xConnectionNumber func(dpy uintptr) int
		// XPresent extension (frame-presented notice; Present protocol).
		xPresentQueryExt  func(dpy uintptr, eventBase, errorBase *int32) int
		xPresentSelectInp func(dpy uintptr, win uintptr, mask int64) int
		xPresentNotifyMSC func(dpy uintptr, win uintptr, target, divisor, remainder uint64) int
	)
	purego.RegisterLibFunc(&xInitThreads, lib.lib, "XInitThreads")
	purego.RegisterLibFunc(&xOpenDisplay, lib.lib, "XOpenDisplay")
	purego.RegisterLibFunc(&xDefaultScreen, lib.lib, "XDefaultScreen")
	purego.RegisterLibFunc(&xRootWindow, lib.lib, "XRootWindow")
	purego.RegisterLibFunc(&xCreateSimple, lib.lib, "XCreateSimpleWindow")
	purego.RegisterLibFunc(&xSetBgPixmap, lib.lib, "XSetWindowBackgroundPixmap")
	purego.RegisterLibFunc(&xChangeAttr, lib.lib, "XChangeWindowAttributes")
	purego.RegisterLibFunc(&xMapWindow, lib.lib, "XMapWindow")
	purego.RegisterLibFunc(&xFlush, lib.lib, "XFlush")
	purego.RegisterLibFunc(&xDestroyWindow, lib.lib, "XDestroyWindow")
	purego.RegisterLibFunc(&xStoreName, lib.lib, "XStoreName")
	purego.RegisterLibFunc(&xSelectInput, lib.lib, "XSelectInput")
	purego.RegisterLibFunc(&xPending, lib.lib, "XPending")
	purego.RegisterLibFunc(&xNextEvent, lib.lib, "XNextEvent")
	purego.RegisterLibFunc(&xPeekEvent, lib.lib, "XPeekEvent")
	purego.RegisterLibFunc(&xNextRequest, lib.lib, "XNextRequest")
	purego.RegisterLibFunc(&xInternAtom, lib.lib, "XInternAtom")
	purego.RegisterLibFunc(&xSetWMProtocols, lib.lib, "XSetWMProtocols")
	purego.RegisterLibFunc(&xSetWMNormalHints, lib.lib, "XSetWMNormalHints")
	purego.RegisterLibFunc(&xSetClassHint, lib.lib, "XSetClassHint")
	purego.RegisterLibFunc(&xChangeProperty, lib.lib, "XChangeProperty")
	purego.RegisterLibFunc(&xConnectionNumber, lib.lib, "XConnectionNumber")
	// XPresent lives in libXpresent.so.1 (X11R7 extension client library),
	// which is not installed on every system. Binding is best-effort: when
	// the library or a symbol is missing, xPresentFuncsOK stays false and
	// the scheduler falls back to the DRM vblank waiter (块2 fallback).
	// RegisterLibFunc panics on a missing symbol, so probe with Dlsym first.
	extLib, err := purego.Dlopen("libXpresent.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		extLib, err = purego.Dlopen("libXpresent.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	}
	if err == nil {
		reg := func(fptr any, name string) bool {
			if _, err := purego.Dlsym(extLib, name); err != nil {
				return false
			}
			purego.RegisterLibFunc(fptr, extLib, name)
			return true
		}
		xPresentFuncsOK = reg(&xPresentQueryExt, "XPresentQueryExtension") &&
			reg(&xPresentSelectInp, "XPresentSelectInput") &&
			reg(&xPresentNotifyMSC, "XPresentNotifyMSC")
	}
	xConnectionNumberFn = xConnectionNumber

	if xInitThreads() == 0 {
		return nil, fmt.Errorf("x11: XInitThreads failed")
	}
	dpy := xOpenDisplay(nil)
	if dpy == 0 {
		return nil, fmt.Errorf("x11: XOpenDisplay failed")
	}
	screen := xDefaultScreen(dpy)
	root := xRootWindow(dpy, screen)
	win := xCreateSimple(dpy, root, 80, 60, uint(w), uint(h), 0, 0, 0x001a2a3a)
	if win == 0 {
		lib.closeDisplay(dpy)
		return nil, fmt.Errorf("x11: XCreateSimpleWindow failed")
	}
	// Zero-flash live resize: keep existing pixels anchored at top-left until
	// the next full present catches up.
	xSetBgPixmap(dpy, win, uintptr(xNone))
	attrs := make([]byte, 128)
	*(*int32)(unsafe.Pointer(&attrs[32])) = int32(xNorthWestGravity)
	*(*int32)(unsafe.Pointer(&attrs[36])) = int32(xNorthWestGravity)
	*(*int32)(unsafe.Pointer(&attrs[40])) = int32(xWhenMapped)
	xChangeAttr(dpy, win, uint64(xCWBackPixmap|xCWBitGravity|xCWWinGravity|xCWBackingStore), unsafe.Pointer(&attrs[0]))

	tb := append([]byte(title), 0)
	xStoreName(dpy, win, &tb[0])

	// UTF-8 title.
	utf8Name := append([]byte("UTF8_STRING"), 0)
	netName := append([]byte("_NET_WM_NAME"), 0)
	if atUTF8 := xInternAtom(dpy, &utf8Name[0], 0); atUTF8 != 0 {
		if atNet := xInternAtom(dpy, &netName[0], 0); atNet != 0 {
			xChangeProperty(dpy, win, atNet, atUTF8, 8, 0, &tb[0], len(title))
		}
	}

	// WM_CLASS.
	resName := append([]byte("gpui"), 0)
	resClass := append([]byte("gpui"), 0)
	ch := xClassHint{ResName: &resName[0], ResClass: &resClass[0]}
	xSetClassHint(dpy, win, &ch)

	minW, minH := opts.MinWidth, opts.MinHeight
	if minW < 1 {
		minW = 160
	}
	if minH < 1 {
		minH = 120
	}
	maxW, maxH := opts.MaxWidth, opts.MaxHeight
	flags := int64(pSize | pMinSize | pBaseSize)
	hints := xSizeHints{
		Flags:      flags,
		Width:      int32(w),
		Height:     int32(h),
		MinWidth:   int32(minW),
		MinHeight:  int32(minH),
		BaseWidth:  int32(minW),
		BaseHeight: int32(minH),
	}
	if maxW > 0 && maxH > 0 {
		hints.Flags |= pMaxSize
		hints.MaxWidth, hints.MaxHeight = int32(maxW), int32(maxH)
	}
	// Resizable=false locks the window to its initial size (min==max).
	if !opts.Resizable {
		if minW != w || minH != h {
			hints.Flags |= pMaxSize
			hints.MaxWidth, hints.MaxHeight = int32(w), int32(h)
		}
	}
	xSetWMNormalHints(dpy, win, &hints)
	xSelectInput(dpy, win, xEventMask)

	delName := append([]byte("WM_DELETE_WINDOW"), 0)
	if wmDelete := xInternAtom(dpy, &delName[0], 0); wmDelete != 0 {
		protos := []uintptr{wmDelete}
		// _NET_WM_SYNC_REQUEST: interactive resize sync. Without it the
		// compositor stretches stale content while the mouse is held during
		// a resize drag and live frames are hidden until release.
		syncName := append([]byte("_NET_WM_SYNC_REQUEST"), 0)
		if atSync := xInternAtom(dpy, &syncName[0], 0); atSync != 0 {
			protos = append(protos, atSync)
			// Simple counter (mode 0): 64-bit value as two 32-bit words,
			// initially 0. Every painted frame after a sync request advances
			// it, which the compositor samples to stop stretching.
			counterName := append([]byte("_NET_WM_SYNC_REQUEST_COUNTER"), 0)
			if atCounter := xInternAtom(dpy, &counterName[0], 0); atCounter != 0 {
				cardName := append([]byte("CARDINAL"), 0)
				atCard := xInternAtom(dpy, &cardName[0], 0)
				var zero [2]uint32
				xChangeProperty(dpy, win, atCounter, atCard, 32, 0, (*byte)(unsafe.Pointer(&zero[0])), 2)
			}
		}
		xSetWMProtocols(dpy, win, &protos[0], len(protos))
	}

	// _NET_WM_WINDOW_TYPE_NORMAL.
	typeName := append([]byte("_NET_WM_WINDOW_TYPE"), 0)
	normalName := append([]byte("_NET_WM_WINDOW_TYPE_NORMAL"), 0)
	atomName := append([]byte("ATOM"), 0)
	if atType := xInternAtom(dpy, &typeName[0], 0); atType != 0 {
		if atNormal := xInternAtom(dpy, &normalName[0], 0); atNormal != 0 {
			if atAtom := xInternAtom(dpy, &atomName[0], 0); atAtom != 0 {
				var v uint64 = uint64(atNormal)
				xChangeProperty(dpy, win, atType, atAtom, 32, 0, (*byte)(unsafe.Pointer(&v)), 1)
			}
		}
	}

	xMapWindow(dpy, win)
	xFlush(dpy)
	// Drain the map-time noise (map/configure/expose burst) so the app's
	// first WaitEvents does not start with a stale batch.
	time.Sleep(50 * time.Millisecond)
	var buf [256]byte
	for xPending(dpy) > 0 {
		xNextEvent(dpy, &buf[0])
	}

	st := &x11State{
		display:   dpy,
		window:    win,
		root:      root,
		screen:    screen,
		wmDelete:  0,
		w:         w,
		h:         h,
		scale:     1,
		pending:   func() int { return xPending(dpy) },
		nextEvent: func(ev *byte) int { return xNextEvent(dpy, ev) },
		peekEvent: func(ev *byte) int { return xPeekEvent(dpy, ev) },
		nextRequest: func() uint64 {
			return xNextRequest(dpy)
		},
		flush: func() { xFlush(dpy) },
		keycodeToKeysym: func(dpy2 uintptr, keycode uint, index int) uintptr {
			if lib.keycodeToKeysym == nil {
				return 0
			}
			return lib.keycodeToKeysym(dpy, keycode, index)
		},
		translateCoordinates: lib.translateCoordinates,
		lib:                  lib,
		title:                title,
		decorated:            opts.Decorations,
		resizable:            opts.Resizable,
		visible:              opts.Visible == nil || *opts.Visible,
		xChangeProperty:      xChangeProperty,
	}
	// XPresent extension probe: the frame-presented notice source (块2).
	// Unavailable X servers simply leave presentOK=false → the scheduler
	// falls back to the DRM vblank waiter (still on-demand after 块1).
	var presentBase, presentErr int32
	if xPresentFuncsOK && xPresentQueryExt(dpy, &presentBase, &presentErr) != 0 {
		st.presentBase = int(presentBase)
		st.presentOK = true
		// PresentCompleteNotifyMask = 1L<<0.
		xPresentSelectInp(dpy, win, 1)
		st.xPresentNotifyMSC = xPresentNotifyMSC
	}
	// RandR scale probe: select screen-change notices on
	// the root and watch RESOURCE_MANAGER writes there (Xft.dpi). Best
	// effort — unavailable servers simply never report EventScale.
	if rl := xrandrLoad(); rl != nil && xrandrOK && rl.queryExtension != nil && rl.selectInput != nil {
		var evBase, errBase int32
		if rl.queryExtension(dpy, &evBase, &errBase) != 0 {
			st.rrBase, st.rrOK = int(evBase), true
			rl.selectInput(dpy, st.root, rrScreenChangeNotifyMask)
			xSelectInput(dpy, st.root, int64(xPropertyChangeMask))
		}
	}
	// The WM may resize the window at map time (maximize / fit the work
	// area), often animating the size over a few hundred ms. Wait until the
	// client geometry stabilizes (draining configure events meanwhile), then
	// use the ACTUAL size so the first frame and the initial EventResize
	// match the window — otherwise the content starts clipped/offset until
	// the first resize event (the Adopt path probes the same way). If the
	// WM changed the size, drainX emits an initial EventResize on the first
	// drain so the app re-lays-out at the real size.
	deadline := time.Now().Add(500 * time.Millisecond)
	var gw, gh int
	for time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		for xPending(dpy) > 0 {
			xNextEvent(dpy, &buf[0])
		}
		g, g2, ok := x11GetGeometry(st)
		if !ok || g <= 0 || g2 <= 0 {
			continue
		}
		if g == gw && g2 == gh {
			break // stable across two samples
		}
		gw, gh = g, g2
	}
	if gw > 0 && gh > 0 {
		if gw != w || gh != h {
			st.initResizePending = true
		}
		st.w, st.h = gw, gh
	}
	// Resolve EWMH atoms once; the controller and event pump share them.
	st.resolveAtoms(dpy)
	x11DndAdvertise(st)
	// Read the live desktop scale once (96-dpi desktops stay 1, HiDPI starts
	// right): the initial EventResize below carries it.
	if s := x11ScaleSource(st); s != 1 {
		st.scale = s
	}
	// Re-resolve wmDelete after drain (atom still valid).
	{
		delName := append([]byte("WM_DELETE_WINDOW"), 0)
		st.wmDelete = xInternAtom(dpy, &delName[0], 0)
	}
	host := &x11Host{st: st, lib: lib}
	host.bindWakes()
	// XIM removed in v2.0; X11 IME now via D-Bus (see x11_dbus_ime_linux.go).
	// No ximOpen here; Window.IME() will be nil until D-Bus IME lands (plain keyboard degrade).
	host.destroyFn = func() {
		xDestroyWindow(dpy, win)
		lib.closeDisplay(dpy)
	}
	ctl := &x11Controller{h: host}

	// Apply creation-time Options that cannot be expressed via XCreateSimple.
	// Order matters: position/map first, then size states so the WM sees a
	// consistent initial frame.
	if opts.Position != nil {
		ctl.SetPosition(opts.Position.X, opts.Position.Y)
	}
	if opts.Fullscreen {
		ctl.SetFullscreen(true)
	}
	if opts.Maximized {
		ctl.Maximize()
	}
	if opts.Cursor != CursorDefault {
		ctl.SetCursor(opts.Cursor)
	}
	if !opts.Decorations {
		ctl.SetDecorations(false)
	}
	visible := opts.Visible == nil || *opts.Visible
	if visible {
		xMapWindow(dpy, win)
	} else {
		ctl.Hide() // created mapped by default; unmap for Visible=false
	}
	xFlush(dpy)
	st.visible = visible
	st.resizable = opts.Resizable
	// XI2 touch probe (best-effort, silent when unavailable).
	st.xiMajor = x11ProbeTouch(dpy, win)
	st.xiTouch = st.xiMajor != 0
	// XI hierarchy probe: shares xiMajor, selection
	// is per-deviceid so it coexists with the touch selection above.
	if major, ok := x11SelectHierarchy(dpy, win); ok {
		if st.xiMajor == 0 {
			st.xiMajor = major
		}
		st.xiHierarchy = true
	}
	st.devClasses = make(map[int]DeviceClass)
	st.devNames = make(map[int]string)
	x11SeedDeviceCache(st)
	// Pen slaves: per-device XI Button/Motion selection; silent
	// without libXi / old server / no pen hardware.
	x11SeedStylus(st)

	ime := imeForX11(host)
	host.ime = ime
	clip := clipForX11(host)
	host.clip = clip
	return newWindow(host, PlatformX11, ime, clip, ctl, host.destroy), nil
}

// resolveAtoms resolves the EWMH atoms the controller and event pump share.
// Runs once with a valid display right after window creation.
func (st *x11State) resolveAtoms(dpy uintptr) {
	if st == nil || dpy == 0 {
		return
	}
	lib := ctlLib.open()
	if !lib.ok() || lib.internAtom == nil {
		return
	}
	atom := func(name string) uintptr {
		b := append([]byte(name), 0)
		return lib.internAtom(dpy, &b[0], 0)
	}
	st.atNetState = atom("_NET_WM_STATE")
	st.atWMState = atom("WM_STATE")
	st.atMaxV = atom("_NET_WM_STATE_MAXIMIZED_VERT")
	st.atMaxH = atom("_NET_WM_STATE_MAXIMIZED_HORZ")
	st.atFull = atom("_NET_WM_STATE_FULLSCREEN")
	st.atAbove = atom("_NET_WM_STATE_ABOVE")
	st.atActive = atom("_NET_WM_STATE_ACTIVE")
	st.atNetName = atom("_NET_WM_NAME")
	st.atUTF8 = atom("UTF8_STRING")
	st.atMotifHints = atom("_MOTIF_WM_HINTS")
	st.atSyncReq = atom("_NET_WM_SYNC_REQUEST")
	st.atSyncCounter = atom("_NET_WM_SYNC_REQUEST_COUNTER")
	st.atCardinal = atom("CARDINAL")
	st.atResManager = atom("RESOURCE_MANAGER")
	st.atXdndAware = atom("XdndAware")
	st.atXdndEnter = atom("XdndEnter")
	st.atXdndPosition = atom("XdndPosition")
	st.atXdndStatus = atom("XdndStatus")
	st.atXdndLeave = atom("XdndLeave")
	st.atXdndDrop = atom("XdndDrop")
	st.atXdndFinished = atom("XdndFinished")
	st.atXdndSelection = atom("XdndSelection")
	st.atXdndTypeList = atom("XdndTypeList")
	st.atXdndActionCopy = atom("XdndActionCopy")
	st.atTextUriList = atom("text/uri-list")
	st.atTargetsAtom = atom("TARGETS")
}

// --- window state ---

type x11State struct {
	display, window      uintptr
	root                 uintptr // root window (EWMH client-message target)
	screen               int     // default screen index
	wmDelete             uintptr
	mu                   sync.Mutex
	w, h                 int
	scale                float64
	pending              func() int
	nextEvent            func(ev *byte) int
	peekEvent            func(ev *byte) int // XPeekEvent (nil = no repeat detect)
	nextRequest          func() uint64      // XNextRequest (nil = no serial gate)
	flush                func()
	keycodeToKeysym      func(dpy uintptr, keycode uint, index int) uintptr
	translateCoordinates func(dpy uintptr, src uintptr, dest uintptr, srcX int32, srcY int32, destX *int32, destY *int32, child *uintptr) int
	lib                  *x11Lib

	// EWMH atoms (resolved at Create).
	atNetState, atMaxV, atMaxH uintptr
	atFull, atAbove, atActive  uintptr
	atWMState                  uintptr // WM_STATE (Iconic → minimized)
	atNetName, atUTF8          uintptr
	atMotifHints               uintptr
	atSyncReq, atSyncCounter   uintptr // _NET_WM_SYNC_REQUEST + counter property
	atCardinal                 uintptr
	title                      string
	decorated                  bool

	// last reported screen position (EventMove dedup)
	posX, posY int
	posInit    bool

	// A WM-applied map-time resize (maximize / work-area fit) never reaches
	// the app as a ConfigureNotify after the startup drain (setSize reports
	// "no change" against the probed size). Deliver it once as an initial
	// EventResize so the first layout matches the actual window size
	initResizePending bool

	// Async window state (updated by events + controller).
	maximized  bool
	fullscreen bool
	focused    bool
	visible    bool
	minimized  bool
	// hideSignaled tracks an outstanding Hidden{true} (set by controller
	// Hide, cleared by controller Show or an external re-map): back-to-back
	// calls stay exact without waiting for the MapNotify round-trip.
	hideSignaled bool
	// hideUnmapped marks an UnmapNotify witnessed while hideSignaled: a later
	// MapNotify is then a genuine external re-map (not a stale create-time
	// map racing the Hide call) and reports Hidden{false}.
	hideUnmapped bool
	// hideReq is the client request serial of the Hide unmap (XNextRequest-1
	// at call time): only MapNotifys the server generated after processing
	// it (event serial >= hideReq) can clear the signal. A stale create-time
	// Map predates it and stays quiet; a WM transition dance that genuinely
	// re-maps reports the truth.
	hideReq uint64

	// Auto-repeat arm (XKB pairs share keycode+timestamp): a release with a
	// matching press ahead is swallowed and the press is marked Repeat.
	repeatArmed   bool
	repeatKeycode uint32
	repeatTime    uint32

	// position for grab-break cancel stamping. Guarded by mu with the rest
	// of the async window state; the pump thread owns writes.
	modShift   bool
	modControl bool
	modAlt     bool
	modMeta    bool
	lastPX     float64
	lastPY     float64
	hasPtrPos  bool

	// XI2 touch gate: xiTouch set at Create when XI 2.2+ selects cleanly;
	// xiMajor is the extension opcode GenericEvents are checked against.
	xiTouch bool
	xiMajor int32
	// XI hierarchy gate: xiHierarchy set at Create
	// when XI 2.0+ selects XI_HierarchyChanged on XIAllDevices. Shares
	// xiMajor (same extension opcode); touch and hierarchy selections are
	// per-deviceid and coexist.
	xiHierarchy bool
	// Device cache for hot-plug classification: Added stores the resolved
	// class/name, Removed replays the cached value (the server has already
	// forgotten the device, XIQueryDevice would fail). Seeded at Create
	// with the current device list so pre-existing removals classify.
	devMu      sync.Mutex
	devClasses map[int]DeviceClass
	devNames   map[int]string
	// Pen cache: per-slave valuator maps + XI selections +
	// small tool IDs (0 = primary pen). Seeded at Create, hot-plug follows
	// hierarchy events; removals keep IDs stable.
	stylusMu   sync.Mutex
	stylusInfo map[int]*stylusAxes
	stylusSel  map[int]bool
	stylusIDs  map[int]int
	stylusNext int

	// Resizable / constraints bookkeeping for hints lock-restore.
	resizable          bool
	userMinW, userMinH int
	userMaxW, userMaxH int
	hints              xSizeHints // last-applied normal hints
	cursor             uintptr    // current X cursor (0 = default/undefined)

	// _NET_WM_SYNC_REQUEST (resize sync). syncCounter is the last advertised
	// frame counter; pendingSync is the latest request serial awaiting a
	// painted frame; syncDirty marks a property write owed to the X thread
	// (X calls must stay on the event pump thread, hence the flag).
	// frameSubmitCount / frameCompleteCount count non-idle presents and
	// their PresentCompleteNotify events (strict FIFO); a pending sync
	// request releases when the completing frame was submitted AFTER the
	// request (frameCompleteCount > syncReqSubmit) — a pre-request frame's
	// completion must never release a newer request's stretch.
	syncCounter      uint64
	pendingSync      uint64
	syncDirty        bool
	frameSubmitCount uint64
	syncReqSubmit    uint64
	frameCompleteCnt uint64
	// xChangeProperty is bound at Create for the event thread flush.
	xChangeProperty func(dpy uintptr, win uintptr, property, typ uintptr, format int, mode int, data *byte, nelements int) int

	// XPresent extension (frame-presented notice, ENGINE_FRAME_PRESENT_STANDARD.md 块2):
	// PresentCompleteNotify (event base + PresentCompleteNotify) arrives after
	// the display server has shown a frame — the X11 compositor-notice source.
	// presentOK=false → scheduler falls back to the DRM vblank waiter.
	presentBase int
	presentOK   bool
	// RandR scale notices: RRScreenChangeNotify arrives at
	// rrBase + 0 when outputs/modes change; Xft.dpi writes (Settings scale
	// flips change no pixels) arrive as root PropertyNotify on atResManager.
	// Both feed reconcileScale; rrOK=false keeps scale 1.
	rrBase       int
	rrOK         bool
	atResManager uintptr // RESOURCE_MANAGER (Xft.dpi lives here)
	// xPresentNotifyMSC is bound at Create for RequestFrameNotify (raster thread).
	xPresentNotifyMSC func(dpy uintptr, win uintptr, target, divisor, remainder uint64) int

	// + text/uri-list Drop). Atoms resolved at Create; dndMu guards the
	// in-flight drag below (event pump thread + test source helpers).
	atXdndAware, atXdndEnter, atXdndPosition uintptr
	atXdndStatus, atXdndLeave, atXdndDrop    uintptr
	atXdndFinished, atXdndSelection          uintptr
	atXdndTypeList, atXdndActionCopy         uintptr
	atTextUriList, atTargetsAtom             uintptr
	dndMu                                    sync.Mutex
	dndInside                                bool
	dndSource                                uintptr
	dndVersion                               int
	dndMimes                                 []string
	dndX, dndY                               float64
	dndTimestamp                             uint32
	dndPendingSource                         uintptr
	dndPendingX, dndPendingY                 float64
	dndPendingTime                           uint32
	dndPendingMimes                          []string
	// MIME phase 2: serial per-type conversion queue (TARGETS-negotiated;
	// uri-list fills Files, every fetched type fills DropData).
	dndPendingQueue []uintptr
	dndPendingAtoms map[uintptr]string
	dndDropFiles    []string
	dndDropData     map[string][]byte
	dndDropBytes    int
	dndSrcData      string            // test source role: uri-list payload served on SelectionRequest
	dndSrcMimeData  map[string]string // test source role: extra MIME payloads by type name
}

// xConnectionNumberFn is bound at Create/Adopt from libX11. It is package-
// level because the event pump (WaitEvents) reads the X connection fd for the
// kernel poll loop, outside the window-creation closure that owns the binding.
var xConnectionNumberFn func(dpy uintptr) int

// xPresentFuncsOK reports whether the XPresent extension client functions
// were bound successfully (libXpresent.so.1 present + all three symbols).
// When false, RequestFrameNotify stays a no-op and the scheduler falls back
// to the DRM vblank waiter (ENGINE_FRAME_PRESENT_STANDARD.md 块2 fallback).
var xPresentFuncsOK bool

// x11Host implements Host for an X11 window (event pump). Destroying the
// window is the Window.Close callback.
type x11Host struct {
	st  *x11State
	lib *x11Lib
	// wakeMu guards the lazy wake plumbing (wake channel + wakeW pipe end):
	// WakeUp runs on any thread (IME signal loop, async key completions),
	// WaitEvents/ensurePollFds on the event thread. Leaf lock, never held
	// across calls out.
	wakeMu    sync.Mutex
	wake      chan struct{}
	destroyFn func()
	// per-window D-Bus IME，共享 Conn 但每窗一 InputContext
	ime IME
	// X11 clipboard (ICCCM CLIPBOARD)
	clip Clipboard

	// Kernel-poll plumbing: WaitEvents blocks on unix.Poll over the X
	// connection fd + a self-pipe (WakeUp writes it) instead of a
	// runtime-timer slice — matches the Flutter/Skia event-loop model and
	// removes the Go timer dependency that the frame heartbeat compensated
	// for. Lazily initialized (fallback to the timed path if unavailable).
	pollOnce sync.Once
	xfd      int
	wakeR    *os.File
	wakeW    *os.File

	// Queues drained by WaitEvents (eventQueue: Push wakes the parked loop —
	// see event_queue.go for the producer contract).
	imeQ eventQueue
	// keysQ carries key events completed asynchronously by the IME: when IME
	// is active, keys are not emitted directly from drainX but queued here
	// and emitted later via callback, to avoid fixed-timeout guessing.
	keysQ eventQueue

	ctlQ eventQueue

	// refreshMu guards the cached RandR refresh rate: probed once on
	// first DisplayRefreshHz, invalidated on RRScreenChangeNotify
	// (outputs/modes changed). Probing round-trips the X server, so it
	// never runs per frame.
	refreshMu     sync.Mutex
	refreshHz     float64
	refreshProbed bool
}

// ximFocus is a stub after XIM removal in v2.0.
// X11 IME now via D-Bus, so this is a no-op kept for ABI.
func (h *x11Host) ximFocus(on bool) {}

// bindWakes 把唤醒通道统一挂到全部生产者队列上（host 构造点调用一次）。
// 唤醒与入队的结构化契约见 event_queue.go——X fd + self-pipe 停车的主循环
// 只能被 WakeUp 叫醒，只 append 不唤醒会让事件积压到下一个 ticker 截止才
// 一次倒出（连发分批的 X11 同类洞）。
func (h *x11Host) bindWakes() {
	wak := h.WakeUp
	h.imeQ.bindWake(wak)
	h.keysQ.bindWake(wak)
	h.ctlQ.bindWake(wak)
}

// pushIME queues an IME event for the next WaitEvents (thread-safe).
func (h *x11Host) pushIME(ev Event) {
	if h == nil {
		return
	}
	h.imeQ.push(ev)
}

// pushPendingKey queues a key event completed asynchronously by the IME
// (thread-safe).
func (h *x11Host) pushPendingKey(ev Event) {
	if h == nil {
		return
	}
	h.keysQ.push(ev)
}

// pushEvent queues a controller-side event for the next WaitEvents
// (thread-safe). Used for state the pump cannot observe itself
// (Hide/Show have no distinct X event from minimize).
func (h *x11Host) pushEvent(ev Event) {
	if h == nil {
		return
	}
	h.ctlQ.push(ev)
}

func (h *x11Host) destroy() {
	if h == nil {
		return
	}
	// per-window Destroy InputContext，避免泄漏
	if h.ime != nil {
		if closer, ok := h.ime.(interface{ Close() }); ok {
			closer.Close()
		}
		h.ime = nil
	}
	if h.destroyFn == nil {
		return
	}
	h.destroyFn()
	h.destroyFn = nil
}

func (h *x11Host) NativeSurface() NativeSurface {
	if h == nil || h.st == nil {
		return NativeSurface{}
	}
	return NativeSurface{Kind: PlatformX11, Display: h.st.display, Window: h.st.window}
}

func (h *x11Host) Size() (int, int) {
	if h == nil || h.st == nil {
		return 1, 1
	}
	h.st.mu.Lock()
	defer h.st.mu.Unlock()
	return h.st.w, h.st.h
}

func (h *x11Host) ScaleFactor() float64 {
	if h == nil || h.st == nil {
		return 1
	}
	h.st.mu.Lock()
	defer h.st.mu.Unlock()
	if h.st.scale <= 0 {
		return 1
	}
	return h.st.scale
}

// DisplayRefreshHz implements platform.DisplayRefreshReporter: the current
// RandR mode refresh. 0 = unknown. Probed once, re-probed after
// RRScreenChangeNotify; never per frame.
func (h *x11Host) DisplayRefreshHz() float64 {
	if h == nil || h.st == nil {
		return 0
	}
	h.refreshMu.Lock()
	defer h.refreshMu.Unlock()
	if !h.refreshProbed {
		h.refreshHz = x11DisplayRefreshHz(h.st.display, h.st.root)
		h.refreshProbed = true
	}
	if h.refreshHz <= 0 {
		return 0
	}
	return h.refreshHz
}

// invalidateRefresh drops the cached RandR refresh so the next
// DisplayRefreshHz re-probes (outputs/modes changed).
func (h *x11Host) invalidateRefresh() {
	if h == nil {
		return
	}
	h.refreshMu.Lock()
	h.refreshProbed = false
	h.refreshMu.Unlock()
}

// WaitVSync uses DRM vblank when available; the scheduler falls back to a
// software tick otherwise.
func (h *x11Host) WaitVSync() error { return WaitDRMVBlank() }

// FrameNotifyAvailable implements platform.NotifierAvailability: the
// XPresent notice path only works when the extension probe succeeded
// (libXpresent loaded + Present ext registered). When false, the scheduler's
// HostFrameNotifier returns nil and pacing falls back to the DRM vblank
// listener instead of a no-op notifier.
func (h *x11Host) FrameNotifyAvailable() bool {
	return h != nil && h.st != nil && h.st.presentOK && h.st.xPresentNotifyMSC != nil
}

// RequestFrameNotify implements platform.FrameNotifier: asks the display
// server to notify once the next vblank has been reached (XPresentNotifyMSC
// with divisor=1 → next msc where msc%1==0). The notice arrives as a
// PresentCompleteNotify event (drainX → EventFramePresented), the X11
// compositor-notice pacing source (ENGINE_FRAME_PRESENT_STANDARD.md 块2).
// Raster thread; Xlib marshaling is internally locked (XInitThreads active).
// No-op while XPresent is unavailable (presentOK=false).
func (h *x11Host) RequestFrameNotify() {
	if h == nil || h.st == nil || !h.st.presentOK || h.st.xPresentNotifyMSC == nil {
		return
	}
	st := h.st
	st.xPresentNotifyMSC(st.display, st.window, 0, 1, 0)
	// Flush the notify request immediately: the UI thread may be parked
	// in an infinite (idle true-block) poll, and Xlib would otherwise
	// buffer this raster-thread request until the next wake — delaying
	// the PresentCompleteNotify pacing stamp. XFlush is display-locked
	// (XInitThreads), safe from the raster thread.
	if st.flush != nil {
		st.flush()
	}
}

// advanceSyncCounter bumps _NET_WM_SYNC_REQUEST_COUNTER past any pending
// request serial (mu held by caller). Marks syncDirty for the pump-thread
// property write; returns the new counter value so an inline write (pump
// thread owns X calls) can use it directly.
func (st *x11State) advanceSyncCounter() uint64 {
	next := st.syncCounter + 1
	if st.pendingSync != 0 && st.pendingSync+1 > next {
		next = st.pendingSync + 1
	}
	st.syncCounter = next
	st.pendingSync = 0
	st.syncDirty = true
	return next
}

// NotifyFrameDrawn handles the _NET_WM_SYNC_REQUEST counter after a frame
// (FrameSync). idle=false frames defer the advance to their
// PresentCompleteNotify (drainX): the compositor samples the counter to stop
// stretching stale content during interactive resize drags, and advancing at
// submit time unstretches while the new-size buffer is still being rendered
// — the X window grows over an in-flight frame and the exposed band shows
// black until the frame lands (the interactive-resize black flash). With
// XPresent unavailable (no completion notices) or an idle frame (nothing was
// presented; content already current) the advance happens immediately, the
// pre-PresentComplete behavior. The actual X property write is deferred to
// the event pump thread via syncDirty (Xlib is not thread-safe).
func (h *x11Host) NotifyFrameDrawn(idle bool) {
	if h == nil || h.st == nil || h.st.atSyncCounter == 0 {
		return
	}
	st := h.st
	st.mu.Lock()
	if idle || !st.presentOK {
		st.advanceSyncCounter()
	} else {
		// FIFO completion-release accounting: this present's
		// PresentCompleteNotify releases a pending request only when it is
		// the first completion AFTER the request (frameCompleteCount >
		// syncReqSubmit) — see the PresentCompleteNotify case in drainX.
		st.frameSubmitCount++
	}
	st.mu.Unlock()
	h.WakeUp()
}

func (h *x11Host) setSize(w, ht int) bool {
	if h == nil || h.st == nil {
		return false
	}
	if w < 1 {
		w = 1
	}
	if ht < 1 {
		ht = 1
	}
	h.st.mu.Lock()
	defer h.st.mu.Unlock()
	if h.st.w == w && h.st.h == ht {
		return false
	}
	h.st.w, h.st.h = w, ht
	return true
}

// drain combines native event drain with the producer queues.
func (h *x11Host) drain() []Event {
	if h == nil {
		return nil
	}
	out := h.drainX()
	out = append(out, h.imeQ.drain()...)
	out = append(out, h.keysQ.drain()...)
	out = append(out, h.ctlQ.drain()...)
	return out
}

// WaitEvents drains X11 events (pointer/key/configure/close) plus queued IME
// events. Expose is always stripped: the GPU backend owns pixels; Expose is
// not architectural IDLE. Resize / input / close still flow.
//
// The wait loop blocks on unix.Poll over the X connection fd + a self-pipe
// (Flutter/Skia event-loop model: kernel-level wait, no runtime-timer
// dependency). Falls back to a timed slice if the poll fds are unavailable.
func (h *x11Host) WaitEvents(timeout time.Duration) []Event {
	if h == nil || h.st == nil {
		return nil
	}
	wakeCh := h.wakeChan()
	if timeout == 0 {
		if evs := filterXNoise(h.drain()); len(evs) > 0 {
			return evs
		}
		if h.st.flush != nil {
			h.st.flush()
		}
		return filterXNoise(h.drain())
	}

	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	if h.ensurePollFds() {
		for {
			if evs := filterXNoise(h.drain()); len(evs) > 0 {
				return evs
			}
			// Idle true-block: a single poll with the full remaining
			// timeout (or -1 infinite when no deadline). Slicing this
			// into 16ms quanta woke the loop ~60/s with nothing to do
			// (idle CPU). Display events, WakeUp (self-pipe) and the
			// RunFor deadline still interrupt; EINTR re-polls.
			// Flush cross-thread Xlib requests (e.g. raster present-path
			// notifies) before parking, so nothing waits on a wakeup
			// that only its own server reply would deliver.
			if h.st.flush != nil {
				h.st.flush()
			}
			timeoutMs := -1
			if !deadline.IsZero() {
				left := time.Until(deadline)
				if left <= 0 {
					if h.st.flush != nil {
						h.st.flush()
					}
					return filterXNoise(h.drain())
				}
				timeoutMs = int(left / time.Millisecond)
			}
			fds := []unix.PollFd{
				{Fd: int32(h.xfd), Events: unix.POLLIN},
				{Fd: int32(h.wakeR.Fd()), Events: unix.POLLIN},
			}
			n, err := unix.Poll(fds, timeoutMs)
			if err != nil {
				if err == unix.EINTR {
					continue
				}
				// Degraded safety: brief backoff, then re-evaluate
				// deadline/drain (never busy-spin).
				time.Sleep(16 * time.Millisecond)
				continue
			}
			if n == 0 {
				// Deadline reached (an infinite poll never returns 0).
				if h.st.flush != nil {
					h.st.flush()
				}
				return filterXNoise(h.drain())
			}
			if fds[1].Revents&unix.POLLIN != 0 {
				h.drainWakePipe()
				if evs := filterXNoise(h.drain()); len(evs) > 0 {
					return evs
				}
				return []Event{{Type: EventWake}}
			}
			// X fd readable → the loop drains it on the next iteration.
		}
	}

	// Fallback (poll fds unavailable): timed slice on the runtime timer.
	const pollSlice = 16 * time.Millisecond
	for {
		if evs := filterXNoise(h.drain()); len(evs) > 0 {
			return evs
		}
		wait := pollSlice
		if !deadline.IsZero() {
			left := time.Until(deadline)
			if left <= 0 {
				if h.st.flush != nil {
					h.st.flush()
				}
				return filterXNoise(h.drain())
			}
			if left < wait {
				wait = left
			}
		}
		select {
		case <-wakeCh:
			if evs := filterXNoise(h.drain()); len(evs) > 0 {
				return evs
			}
			return []Event{{Type: EventWake}}
		case <-time.After(wait):
			if h.st.flush != nil {
				h.st.flush()
			}
		}
	}
}

// ensurePollFds lazily initializes the kernel-poll plumbing: the X
// connection fd (XConnectionNumber) and a self-pipe for WakeUp. Returns true
// when both are usable.
func (h *x11Host) ensurePollFds() bool {
	if h == nil {
		return false
	}
	h.pollOnce.Do(func() {
		if h.st == nil || h.st.display == 0 || xConnectionNumberFn == nil {
			return
		}
		h.xfd = xConnectionNumberFn(h.st.display)
		if h.xfd <= 0 {
			// 0 would poll stdin — treat as unavailable and fall back.
			return
		}
		r, w, err := os.Pipe()
		if err != nil {
			return
		}
		h.wakeMu.Lock()
		h.wakeR, h.wakeW = r, w
		h.wakeMu.Unlock()
	})
	return h.wakeR != nil && h.wakeW != nil && h.xfd > 0
}

// drainWakePipe consumes the self-pipe wake byte after poll reports it
// readable. Non-blocking + single read: a blocking Read would hang when a
// previous drain already consumed the byte (the wake is a boolean signal).
func (h *x11Host) drainWakePipe() {
	if h == nil || h.wakeR == nil {
		return
	}
	var buf [8]byte
	_ = unix.SetNonblock(int(h.wakeR.Fd()), true)
	_, _ = h.wakeR.Read(buf[:])
}

func (h *x11Host) WakeUp() {
	if h == nil {
		return
	}
	h.wakeMu.Lock()
	wakeW := h.wakeW
	h.wakeMu.Unlock()
	if wakeW != nil {
		// Kernel-poll path: write the self-pipe to wake unix.Poll.
		_, _ = wakeW.Write([]byte{1})
		return
	}
	wakeCh := h.wakeChan()
	select {
	case wakeCh <- struct{}{}:
	default:
	}
}

// wakeChan returns the wake channel, creating it once (thread-safe).
// Callers keep the returned reference instead of re-reading h.wake.
func (h *x11Host) wakeChan() chan struct{} {
	h.wakeMu.Lock()
	defer h.wakeMu.Unlock()
	if h.wake == nil {
		h.wake = make(chan struct{}, 1)
	}
	return h.wake
}

// filterXNoise drops Expose (GPU present owns pixels). Keep input/lifecycle.
func filterXNoise(evs []Event) []Event {
	var out []Event
	for _, e := range evs {
		if e.Type == EventExpose {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (h *x11Host) drainX() []Event {
	st := h.st
	if st == nil || st.pending == nil {
		return nil
	}
	// Flush any owed _NET_WM_SYNC_REQUEST counter write. X calls must stay
	// on the event pump thread; NotifyFrameDrawn only marks it dirty.
	if st.atSyncCounter != 0 {
		st.mu.Lock()
		dirty := st.syncDirty
		val := st.syncCounter
		st.syncDirty = false
		st.mu.Unlock()
		if dirty && h.st.xChangeProperty != nil {
			// format=32 data must be a long[] (8 bytes/elem); Xlib copies the
			// low 32 bits of each long. Never pass a packed uint32 array here.
			var v [2]int64
			v[0] = int64(val)
			v[1] = int64(val >> 32)
			h.st.xChangeProperty(st.display, st.window, st.atSyncCounter, st.atCardinal, 32, 0, (*byte)(unsafe.Pointer(&v[0])), 2)
		}
	}
	var out []Event
	// Startup: the WM may have applied a map-time resize (maximize /
	// work-area fit) whose ConfigureNotify was consumed by the Open drain.
	// setSize below reports "no change" (the probed size is already
	// st.w/st.h), so emit the initial size once — the app's first layout
	// must match the actual window.
	if st.initResizePending {
		st.initResizePending = false
		out = append(out, Event{Type: EventResize, Width: st.w, Height: st.h, Scale: h.ScaleFactor()})
	}
	var buf [256]byte
	for st.pending() > 0 {
		st.nextEvent(&buf[0])
		t := int(readI32(buf[:], xevTypeOff))
		switch t {
		case st.presentBase: // PresentCompleteNotify (event base + 0): a frame was shown
			if st.presentOK && uintptr(readU64(buf[:], xevPresentWindowOff)) == st.window {
				// The presented frame just reached the screen. Release a
				// pending resize-sync here — NOT at submit time — so the
				// compositor unstretches against on-screen content (see
				// NotifyFrameDrawn). Release only when this completion is
				// the first AFTER the request (FIFO: the k-th submitted
				// frame's completion is the k-th completion) — a
				// pre-request frame's completion must never release a
				// newer request. The property write happens INLINE (pump
				// thread owns X calls): deferring it to the next drainX
				// could block in poll with no further events, starving the
				// final unstretch.
				st.mu.Lock()
				st.frameCompleteCnt++
				if st.pendingSync != 0 && st.frameCompleteCnt > st.syncReqSubmit {
					next := st.advanceSyncCounter()
					if h.st.xChangeProperty != nil {
						var v [2]int64
						v[0] = int64(next)
						v[1] = int64(next >> 32)
						h.st.xChangeProperty(st.display, st.window, st.atSyncCounter, st.atCardinal, 32, 0, (*byte)(unsafe.Pointer(&v[0])), 2)
					}
				}
				st.mu.Unlock()
				out = append(out, Event{Type: EventFramePresented})
			}
		case st.rrBase: // RRScreenChangeNotify (base + 0): outputs/modes changed
			if st.rrOK {
				h.invalidateRefresh()
				if ev, ok := h.reconcileScale(); ok {
					out = append(out, ev)
				}
			}
		case xConfigureNotify:
			nx := int(readI32(buf[:], xevXOff))
			ny := int(readI32(buf[:], xevYOff))
			nw := int(readI32(buf[:], xevWidthOff))
			nh := int(readI32(buf[:], xevHeightOff))
			moved := false
			st.mu.Lock()
			if !st.posInit || st.posX != nx || st.posY != ny {
				st.posX, st.posY, st.posInit = nx, ny, true
				moved = true
			}
			st.mu.Unlock()
			if nw > 0 && nh > 0 && h.setSize(nw, nh) {
				out = append(out, Event{
					Type: EventResize, Width: nw, Height: nh, Scale: h.ScaleFactor(),
				})
			}
			if moved {
				out = append(out, Event{Type: EventMove, MoveX: nx, MoveY: ny})
			}
		case xExpose:
			out = append(out, Event{Type: EventExpose})
		case xMapNotify:
			st.mu.Lock()
			wasMin := st.minimized
			// Genuine external re-map: signaled + witnessed unmap + server
			// causality (generated after our unmap was processed). A stale
			// create-time map predates hideReq and stays quiet; a WM
			// transition dance that genuinely re-maps reports the truth.
			restored := !wasMin && st.hideSignaled && st.hideUnmapped &&
				readU64(buf[:], xevSerialOff) >= st.hideReq
			st.visible = true
			st.minimized = false // remapped = restored from iconify
			max, full := st.maximized, st.fullscreen
			if restored {
				st.hideSignaled = false
				st.hideUnmapped = false
			}
			st.mu.Unlock()
			// External re-map of a hidden window (not via controller Show,
			// which clears the signal itself): report the visibility.
			if restored {
				h.pushEvent(Event{Type: EventHidden, Hidden: false})
			}
			// Restore from iconify must be observable: the silent
			// reset above would swallow the follow-up WM_STATE
			// PropertyNotify (reconcile sees no change), so report the
			// transition here. A later reconcile self-heals if the WM
			// still considers the window iconic.
			if wasMin {
				out = append(out, Event{Type: EventStateChanged, Minimized: false, Maximized: max, Fullscreen: full})
			}
		case xUnmapNotify:
			st.mu.Lock()
			st.visible = false
			if st.hideSignaled {
				st.hideUnmapped = true
			}
			st.mu.Unlock()
		case xVisibilityNotify:
			// 0 = unobscured, 1 = partially, 2 = fully obscured.
			state := int(readI32(buf[:], xevStateOff))
			occluded := state == 2
			out = append(out, Event{Type: EventOccluded, Occluded: occluded})
		case xMappingNotify:
			if h.st != nil && h.st.lib != nil && h.st.lib.xRefreshKeyboardMapping != nil {
				h.st.lib.xRefreshKeyboardMapping(unsafe.Pointer(&buf[0]))
			}
		case xGenericEvent:
			if ev, ok := h.decodeXITouch(buf[:]); ok {
				out = append(out, ev)
				break
			}
			if ev, ok := h.decodeXIStylus(buf[:]); ok {
				out = append(out, ev)
				break
			}
			if evs, ok := h.decodeXIHierarchy(buf[:]); ok {
				out = append(out, evs...)
			}
		case xFocusIn:
			st.mu.Lock()
			st.focused = true
			st.mu.Unlock()
			out = append(out, Event{Type: EventFocus, Focused: true})
		case xFocusOut:
			st.mu.Lock()
			st.focused = false
			px, py, has := st.lastPX, st.lastPY, st.hasPtrPos
			st.mu.Unlock()
			out = append(out, Event{Type: EventFocus, Focused: false})
			if mode := int(readI32(buf[:], xevFocusModeOff)); mode == xNotifyGrab ||
				mode == xNotifyWhileGrabbed {
				if !has {
					px, py = 0, 0
				}
				out = append(out, Event{Type: EventPointer, Pointer: PointerCancel, X: px, Y: py})
			}
		case xEnterNotify:
			px := float64(readI32(buf[:], xevPointerXOff))
			py := float64(readI32(buf[:], xevPointerYOff))
			st.mu.Lock()
			st.lastPX, st.lastPY, st.hasPtrPos = px, py, true
			st.mu.Unlock()
			out = append(out, Event{Type: EventPointer, Pointer: PointerEnter, X: px, Y: py})
		case xLeaveNotify:
			px := float64(readI32(buf[:], xevPointerXOff))
			py := float64(readI32(buf[:], xevPointerYOff))
			st.mu.Lock()
			st.lastPX, st.lastPY, st.hasPtrPos = px, py, true
			st.mu.Unlock()
			out = append(out, Event{Type: EventPointer, Pointer: PointerLeave, X: px, Y: py})
			if mode := int(readI32(buf[:], xevCrossModeOff)); mode == xNotifyGrab {
				out = append(out, Event{Type: EventPointer, Pointer: PointerCancel, X: px, Y: py})
			}
		case xButtonPress, xButtonRelease, xMotionNotify:
			if ev, ok := h.decodePointer(t, buf[:]); ok {
				st.mu.Lock()
				st.lastPX, st.lastPY, st.hasPtrPos = ev.X, ev.Y, true
				st.mu.Unlock()
				out = append(out, ev)
			}
		case xKeyPress, xKeyRelease:
			repeat, drop := h.checkAutoRepeat(t, buf[:])
			if drop {
				continue
			}
			stateForMods := uint32(readU32(buf[:], xevKeyStateOff))
			if ev, ok := h.decodeKey(t, buf[:], stateForMods); ok {
				isPress := t == xKeyPress
				// ModifiersChanged leads Key so the router's tracked mods are
				// fresh when the Key itself routes (plain typing stays quiet).
				ns, nc, na, nm := x11NewMods(stateForMods, ev.KeyCode, isPress)
				if mev, changed := h.x11TrackMods(ns, nc, na, nm); changed {
					out = append(out, mev)
				}
				ev.Repeat = repeat
				// X11 挂起队列等真回话，不靠固定闹钟（m/没 双写根治）
				if h.ime != nil {
					if x, ok := h.ime.(*x11Ime); ok && x != nil {
						keycode := uint32(readU32(buf[:], xevKeycodeOff))
						xTime := uint32(readU64(buf[:], xevKeyTimeOff) & 0xffffffff)
						x.ProcessKeyEventAsync(keycode, stateForMods, isPress, xTime, ev)
						continue
					}
				}
				// 无 IME 或非 x11Ime 测试桩，走本地
				out = append(out, ev)
			}
		case xClientMessage:
			data0 := readU64(buf[:], xevClientData0Off)
			msgType := uintptr(readU64(buf[:], xevAtomOff))
			switch {
			case st.atXdndEnter != 0 && msgType == st.atXdndEnter:
				out = append(out, h.handleXdndEnter(st, buf[:])...)
			case st.atXdndPosition != 0 && msgType == st.atXdndPosition:
				out = append(out, h.handleXdndPosition(st, buf[:])...)
			case st.atXdndLeave != 0 && msgType == st.atXdndLeave:
				out = append(out, h.handleXdndLeave(st, buf[:])...)
			case st.atXdndDrop != 0 && msgType == st.atXdndDrop:
				out = append(out, h.handleXdndDrop(st, buf[:])...)
			case st.atXdndFinished != 0 && msgType == st.atXdndFinished:
				// Source-side completion: the target finished our outbound
				// drop — stop serving the staged payload (in-flight converts
				// already hold their bytes).
				x11DndClearSource(st)
			case st.atXdndStatus != 0 && msgType == st.atXdndStatus:
				// Source-side Status reply (accept/want-position): no modal
				// loop consumes it yet — ignore.
			case st.wmDelete != 0 && uintptr(data0) == st.wmDelete:
				out = append(out, Event{Type: EventCloseRequested})
			case st.atSyncReq != 0 && uintptr(data0) == st.atSyncReq:
				// _NET_WM_SYNC_REQUEST (EWMH): l[1]=new width, l[2]=new
				// height, l[3]=serial low 32 | flags high 32 (mode 0:
				// flags=0), l[4]=serial high 32. Mode 0 (simple counter):
				// the painted frame must advance the counter past serial
				// before the compositor unstretches. Keep only the latest
				// serial; a frame in flight covers all prior requests at
				// once. XWayland/mutter drives an interactive drag with
				// sync requests and no ConfigureNotify, so the geometry
				// here is the only live-size signal — surface EventResize
				// like the ConfigureNotify path does (setSize dedups).
				sw := int(uint32(readU64(buf[:], xevClientData0Off+8)))
				sh := int(uint32(readU64(buf[:], xevClientData0Off+16)))
				raw := readU64(buf[:], xevClientData0Off+24)
				if uint32(raw>>32) == 0 { // simple counter mode
					serial := (uint64(uint32(readU64(buf[:], xevClientData0Off+32))) << 32) | uint64(uint32(raw))
					st.mu.Lock()
					st.pendingSync = serial
					// The stretch may only release when a frame submitted
					// AFTER this request completes (FIFO accounting, see
					// NotifyFrameDrawn).
					st.syncReqSubmit = st.frameSubmitCount
					st.mu.Unlock()
					out = append(out, Event{Type: EventResizeSync})
					if sw > 0 && sh > 0 && h.setSize(sw, sh) {
						out = append(out, Event{Type: EventResize, Width: sw, Height: sh, Scale: h.ScaleFactor()})
					}
				}
			}
		case xDestroyNotify:
			out = append(out, Event{Type: EventClose})
		case xSelectionClear:
			if c, ok := h.clip.(*x11Clipboard); ok {
				c.handleSelectionClear(buf[:])
			} else if c2, ok := h.clip.(*fallbackClipboard); ok {
				_ = c2
			}
		case xSelectionRequest:
			if c, ok := h.clip.(*x11Clipboard); ok {
				c.handleSelectionRequest(buf[:])
			}
			// XDND test-source role (two-window対拖): serve uri-list payload.
			h.handleXdndSelectionRequest(st, buf[:])
		case xSelectionNotify:
			if sel := uintptr(readU64(buf[:], 40)); st.atXdndSelection != 0 && sel == st.atXdndSelection {
				st.dndMu.Lock()
				pending := st.dndPendingSource
				st.dndMu.Unlock()
				if pending != 0 {
					out = append(out, h.handleXdndSelectionNotify(st, buf[:])...)
				} else {
					// Late TARGETS/convert reply after the drop already
					// finished (queue drained): still advance the serial
					// chain so a stalled conversion cannot wedge a later
					// drop. No event (the drop is over).
					h.handleXdndSelectionNotify(st, buf[:])
				}
				break
			}
			if c, ok := h.clip.(*x11Clipboard); ok {
				c.handleSelectionNotify(buf[:])
			}
		case xPropertyNotify:
			// INCR incremental chunks are polled in readProperty; no app event needed.
			if atom := uintptr(readU64(buf[:], xevAtomOff)); atom != 0 {
				switch {
				case atom == st.atNetState || atom == st.atWMState:
					if ev, ok := h.reconcileWindowState(); ok {
						out = append(out, ev)
					}
				case st.atResManager != 0 && atom == st.atResManager &&
					st.root != 0 && uintptr(readU64(buf[:], xevWindowOff)) == st.root:
					if ev, ok := h.reconcileScale(); ok {
						out = append(out, ev)
					}
				}
			}
		}
	}
	return out
}

func (h *x11Host) decodePointer(t int, buf []byte) (Event, bool) {
	x := float64(readI32(buf, xevPointerXOff))
	y := float64(readI32(buf, xevPointerYOff))
	ev := Event{Type: EventPointer, X: x, Y: y}
	switch t {
	case xMotionNotify:
		ev.Pointer = PointerMove
		return ev, true
	case xButtonPress, xButtonRelease:
		btn := int(readU32(buf, xevButtonOff))
		if btn == 4 || btn == 5 {
			ev.Pointer = PointerScroll
			if btn == 4 {
				ev.ScrollY = -1
			} else {
				ev.ScrollY = 1
			}
			return ev, true
		}
		// fromplatform keeps a fallback for backends reporting 6/7 as buttons.
		if t == xButtonPress && (btn == 6 || btn == 7) {
			ev.Pointer = PointerScroll
			if btn == 6 {
				ev.ScrollX = -1
			} else {
				ev.ScrollX = 1
			}
			return ev, true
		}
		ev.Button = btn
		if t == xButtonPress {
			ev.Pointer = PointerDown
		} else {
			ev.Pointer = PointerUp
		}
		return ev, true
	}
	return Event{}, false
}

func xKeysymForState(st *x11State, keycode uint, state uint32) uintptr {
	if st == nil || st.display == 0 {
		return 0
	}
	// Prefer XKB (group-aware) when available; fallback to legacy XKeycodeToKeysym(0/1)
	if st != nil && st.lib != nil && st.lib.xkbKeycodeToKeysym != nil && st.lib.xkbGetState != nil {
		// XkbStateRec: group is at offset 0 (int), mods at 16 etc. We only need group.
		var xkbState [32]byte
		if st.lib.xkbGetState(st.display, 0x0100, unsafe.Pointer(&xkbState[0])) == 0 {
			group := int(int32(readI32(xkbState[:], 0)))
			level := 0
			if state&xShiftMask != 0 {
				level = 1
			}
			if ks := st.lib.xkbKeycodeToKeysym(st.display, keycode, group, level); ks != 0 {
				// Still handle CapsLock correctly for letters
				if (ks >= 'a' && ks <= 'z') || (ks >= 'A' && ks <= 'Z') {
					shift := state&xShiftMask != 0
					caps := state&xLockMask != 0
					wantUpper := shift != caps
					if wantUpper && ks >= 'a' && ks <= 'z' {
						return uintptr(rune(ks) - 'a' + 'A')
					}
					if !wantUpper && ks >= 'A' && ks <= 'Z' {
						return uintptr(rune(ks) - 'A' + 'a')
					}
				}
				return ks
			}
		}
	}
	if st.keycodeToKeysym == nil {
		return 0
	}
	ks0 := st.keycodeToKeysym(st.display, keycode, 0)
	ks1 := st.keycodeToKeysym(st.display, keycode, 1)
	isLetter := (ks0 >= 'a' && ks0 <= 'z') || (ks0 >= 'A' && ks0 <= 'Z') || (ks1 >= 'a' && ks1 <= 'z') || (ks1 >= 'A' && ks1 <= 'Z')
	if isLetter {
		shift := state&xShiftMask != 0
		caps := state&xLockMask != 0
		wantUpper := shift != caps // CapsLock 与 Shift 异或决定大小写
		if wantUpper {
			if ks1 >= 'A' && ks1 <= 'Z' {
				return ks1
			}
			if ks0 >= 'a' && ks0 <= 'z' {
				return uintptr(rune(ks0) - 'a' + 'A')
			}
			if ks0 >= 'A' && ks0 <= 'Z' {
				return ks0
			}
			return ks1
		}
		if ks0 >= 'a' && ks0 <= 'z' {
			return ks0
		}
		if ks1 >= 'a' && ks1 <= 'z' {
			return ks1
		}
		if ks0 >= 'A' && ks0 <= 'Z' {
			return uintptr(rune(ks0) - 'A' + 'a')
		}
		return ks0
	}
	if state&xShiftMask != 0 && ks1 != 0 {
		return ks1
	}
	return ks0
}

// checkAutoRepeat folds XKB auto-repeat pairs (a release immediately followed
// by a press sharing keycode and timestamp) into a single Repeat press: the
// release drops (drop=true), the press carries repeat=true. Plain keys pass
// through untouched; without a peek func every key is plain.
func (h *x11Host) checkAutoRepeat(t int, buf []byte) (repeat, drop bool) {
	st := h.st
	if st == nil {
		return false, false
	}
	keycode := uint32(readU32(buf, xevKeycodeOff))
	keyTime := uint32(readU64(buf, xevKeyTimeOff) & 0xffffffff)
	st.mu.Lock()
	defer st.mu.Unlock()
	if t == xKeyRelease {
		if st.repeatArmed = h.peekKeyPress(keycode, keyTime); st.repeatArmed {
			st.repeatKeycode, st.repeatTime = keycode, keyTime
			return false, true
		}
		return false, false
	}
	repeat = st.repeatArmed && st.repeatKeycode == keycode && st.repeatTime == keyTime
	st.repeatArmed = false
	return repeat, false
}

// x11ModsFromState derives the four reported modifiers from an XKeyEvent
// state mask (pre-event bits). Alt lives on Mod1 and Meta/Super on Mod4 on
// standard layouts; other Mod bits (Mod2/3/5, Lock) are not reported.
func x11ModsFromState(state uint32) (shift, ctrl, alt, meta bool) {
	return state&xShiftMask != 0, state&xControlMask != 0,
		state&xMod1Mask != 0, state&xMod4Mask != 0
}

// x11NewMods folds one KeyPress/Release into the modifier state. The X state
// mask predates the event itself, so a modifier key press/release overrides
// its own bit (press sets, release clears); other keys keep the mask as is.
func x11NewMods(state uint32, keysym int, pressed bool) (shift, ctrl, alt, meta bool) {
	shift, ctrl, alt, meta = x11ModsFromState(state)
	switch uint32(keysym) {
	case 0xffe1, 0xffe2: // Shift L/R
		shift = pressed
	case 0xffe3, 0xffe4: // Control L/R
		ctrl = pressed
	case 0xffe9, 0xffea: // Alt L/R
		alt = pressed
	case 0xffeb, 0xffec: // Super/Meta L/R
		meta = pressed
	}
	return shift, ctrl, alt, meta
}

// x11TrackMods compares the new modifier state against the cached report and
// emits EventModifiersChanged on change. Callers hold no locks. Returns the
// event and true only when the state moved; unchanged stays quiet so plain
// typing costs nothing.
func (h *x11Host) x11TrackMods(shift, ctrl, alt, meta bool) (Event, bool) {
	st := h.st
	if st == nil {
		return Event{}, false
	}
	st.mu.Lock()
	changed := shift != st.modShift || ctrl != st.modControl ||
		alt != st.modAlt || meta != st.modMeta
	if changed {
		st.modShift, st.modControl, st.modAlt, st.modMeta = shift, ctrl, alt, meta
	}
	st.mu.Unlock()
	if !changed {
		return Event{}, false
	}
	return Event{Type: EventModifiersChanged,
		ModShift: shift, ModControl: ctrl, ModAlt: alt, ModMeta: meta}, true
}

// peekKeyPress reports whether the next queued event is a KeyPress with the
// same keycode and timestamp (an XKB auto-repeat pair). It takes no locks:
// queue funcs are wired once at Create; callers hold st.mu.
func (h *x11Host) peekKeyPress(keycode uint32, keyTime uint32) bool {
	st := h.st
	if st == nil || st.peekEvent == nil || st.pending == nil || st.pending() == 0 {
		return false
	}
	var pbuf [256]byte
	st.peekEvent(&pbuf[0])
	if int(readI32(pbuf[:], xevTypeOff)) != xKeyPress {
		return false
	}
	return uint32(readU32(pbuf[:], xevKeycodeOff)) == keycode &&
		uint32(readU64(pbuf[:], xevKeyTimeOff)&0xffffffff) == keyTime
}

// reconcileWindowState re-reads _NET_WM_STATE/WM_STATE after a PropertyNotify
// and emits EventStateChanged when the derived triple moved. No change (or an
// unreadable property) stays quiet so title renames and hint updates cost
// nothing.
func (h *x11Host) reconcileWindowState() (Event, bool) {
	st := h.st
	if st == nil {
		return Event{}, false
	}
	min, max, full, ok := x11ReadWindowStates(st)
	if !ok {
		return Event{}, false
	}
	st.mu.Lock()
	changed := min != st.minimized || max != st.maximized || full != st.fullscreen
	st.minimized, st.maximized, st.fullscreen = min, max, full
	st.mu.Unlock()
	if !changed {
		return Event{}, false
	}
	return Event{Type: EventStateChanged, Minimized: min, Maximized: max, Fullscreen: full}, true
}

// reconcileScale re-reads the desktop scale (Xft.dpi) and emits EventScale
// when the derived value moved. Unchanged — or unreadable, which falls back
// to the running value's neighborhood of 1 — stays quiet, so unrelated root
// property churn and no-op RandR notices cost nothing.
func (h *x11Host) reconcileScale() (Event, bool) {
	st := h.st
	if st == nil {
		return Event{}, false
	}
	s := x11ScaleSource(st)
	st.mu.Lock()
	changed := s != st.scale
	if changed {
		st.scale = s
	}
	st.mu.Unlock()
	if !changed {
		return Event{}, false
	}
	return Event{Type: EventScale, Scale: s}, true
}

// x11ReadWindowStates reads back _NET_WM_STATE (maximized/fullscreen atoms)
// and WM_STATE (Iconic → minimized) so user-driven WM button clicks reconcile
// the optimistic controller flags. Best-effort: any failure reports !ok and
// the caller keeps its flags.
func x11ReadWindowStates(st *x11State) (minimized, maximized, fullscreen bool, ok bool) {
	if st == nil || st.display == 0 || st.window == 0 {
		return false, false, false, false
	}
	lib, err := x11OpenLib()
	if err != nil {
		return false, false, false, false
	}
	var (
		xGetWindowProperty func(dpy, w, prop uintptr, longOffset, longLength int64, del int, reqType uintptr, actualType *uintptr, actualFormat *int, nitems, bytesAfter *uint64, propReturn **byte) int
		xFree              func(ptr unsafe.Pointer) int
	)
	purego.RegisterLibFunc(&xGetWindowProperty, lib.lib, "XGetWindowProperty")
	purego.RegisterLibFunc(&xFree, lib.lib, "XFree")
	if xGetWindowProperty == nil || xFree == nil {
		return false, false, false, false
	}
	readAtoms := func(prop uintptr) []uint64 {
		var actualType uintptr
		var actualFormat int
		var nitems, bytesAfter uint64
		var data *byte
		if xGetWindowProperty(st.display, st.window, prop, 0, 64, 0, 0, &actualType, &actualFormat, &nitems, &bytesAfter, &data) != 0 {
			return nil
		}
		if data == nil {
			return nil
		}
		defer xFree(unsafe.Pointer(data))
		if actualFormat != 32 || nitems == 0 {
			return nil
		}
		// format=32 arrives as long[] (8 bytes/elem on LP64); only the low
		// 32 bits carry the atom (same layout note as the sync counter).
		atoms := make([]uint64, 0, nitems)
		base := uintptr(unsafe.Pointer(data))
		for i := uint64(0); i < nitems; i++ {
			atoms = append(atoms, uint64(*(*uint64)(unsafe.Pointer(base + uintptr(i*8)))))
		}
		return atoms
	}
	has := func(atoms []uint64, want uintptr) bool {
		for _, a := range atoms {
			if uint32(a) == uint32(want) {
				return true
			}
		}
		return false
	}
	if st.atNetState != 0 {
		if atoms := readAtoms(st.atNetState); atoms != nil {
			maximized = has(atoms, st.atMaxV) && has(atoms, st.atMaxH)
			fullscreen = has(atoms, st.atFull)
		}
	}
	if st.atWMState != 0 {
		// WM_STATE is CARDINAL[2]: 0 Withdrawn, 1 Normal, 3 Iconic.
		if atoms := readAtoms(st.atWMState); len(atoms) > 0 {
			minimized = uint32(atoms[0]) == 3
		}
	}
	return minimized, maximized, fullscreen, true
}

// --- XInput2 touch ---
//
// Probe (XI 2.2+) + select at Create; GenericEvent cookies decode into
// EventTouch. Everything is gated: no libXi / old server / no touch device
// → xiTouch stays false and the pump never sees touch. libXi selection on a
// window without touch devices is harmless (the server simply never sends).

var (
	xiOnce            sync.Once
	xiLib             uintptr
	xiOK              bool
	xXIQueryExtension func(dpy uintptr, name *byte, major, firstEvent, firstError *int32) int
	xXIQueryVersion   func(dpy uintptr, major, minor *int32) int
	xXISelectEvents   func(dpy, win uintptr, masks unsafe.Pointer, nmasks int) int
	xXIGetEventData   func(dpy uintptr, cookie unsafe.Pointer) int
	xXIFreeEventData  func(dpy uintptr, cookie unsafe.Pointer)
)

func x11ResolveXI() bool {
	xiOnce.Do(func() {
		lib, err := purego.Dlopen("libXi.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			lib, err = purego.Dlopen("libXi.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		}
		if err != nil {
			return
		}
		reg := func(fptr any, name string) bool {
			if _, err := purego.Dlsym(lib, name); err != nil {
				return false
			}
			purego.RegisterLibFunc(fptr, lib, name)
			return true
		}
		xiOK = reg(&xXIQueryExtension, "XQueryExtension") &&
			reg(&xXIQueryVersion, "XIQueryVersion") &&
			reg(&xXISelectEvents, "XISelectEvents") &&
			reg(&xXIGetEventData, "XGetEventData") &&
			reg(&xXIFreeEventData, "XFreeEventData")
		if xiOK {
			xiLib = lib
		}
	})
	return xiOK
}

// xiEventMask selects touch Begin/Update/End on all master devices.
type xiEventMask struct {
	deviceid int32
	maskLen  int32
	mask     *byte
}

// x11ProbeTouch enables XI2 touch on win. Returns the XI extension major
// opcode (0 = unavailable). Called once at Create; safe on any server.
func x11ProbeTouch(dpy, win uintptr) int32 {
	if dpy == 0 || win == 0 || !x11ResolveXI() {
		return 0
	}
	name := append([]byte("XInputExtension"), 0)
	var major, firstEvent, firstError int32
	if xXIQueryExtension(dpy, &name[0], &major, &firstEvent, &firstError) == 0 {
		return 0
	}
	var vmajor, vminor int32 = 2, 2
	if xXIQueryVersion(dpy, &vmajor, &vminor) != 0 {
		return 0
	}
	if vmajor < 2 || (vmajor == 2 && vminor < 2) {
		return 0
	}
	// evtypes 18/19/20 live in mask byte 2, bits 2/3/4.
	mask := [3]byte{0, 0, (1 << 2) | (1 << 3) | (1 << 4)}
	sel := xiEventMask{deviceid: xiAllMaster, maskLen: int32(len(mask)), mask: &mask[0]}
	if xXISelectEvents(dpy, win, unsafe.Pointer(&sel), 1) != 0 {
		return 0
	}
	return major
}

// parseXITouch decodes an XIDeviceEvent (post-XGetEventData) into EventTouch.
// detail is the server touch ID (offset +1 keeps the ≥1 slot invariant);
// event_x/y are window-relative logical px (X11 scale is 1 here).
func parseXITouch(data []byte, evtype int) (Event, bool) {
	var phase PointerKind
	switch evtype {
	case xiTouchBegin:
		phase = PointerDown
	case xiTouchUpdate:
		phase = PointerMove
	case xiTouchEnd:
		phase = PointerUp
	default:
		return Event{}, false
	}
	if len(data) < xiEvYOff+8 {
		return Event{}, false
	}
	detail := int32(readU32(data, xiEvDetailOff))
	x := math.Float64frombits(readU64(data, xiEvXOff))
	y := math.Float64frombits(readU64(data, xiEvYOff))
	return Event{Type: EventTouch, Pointer: phase, TouchID: int(detail) + 1, X: x, Y: y}, true
}

// decodeXITouch handles one GenericEvent buffer: XI extension + touch evtype
// → GetEventData → parse. Anything else is ignored (other extensions share
// type 35).
func (h *x11Host) decodeXITouch(buf []byte) (Event, bool) {
	st := h.st
	if st == nil || !st.xiTouch || st.xiMajor == 0 || len(buf) < 56 {
		return Event{}, false
	}
	if int32(readU32(buf, xiEvExtensionOff)) != st.xiMajor {
		return Event{}, false
	}
	evtype := int(readU32(buf, xiEvTypeOff))
	if evtype != xiTouchBegin && evtype != xiTouchUpdate && evtype != xiTouchEnd {
		return Event{}, false
	}
	if xXIGetEventData == nil || xXIFreeEventData == nil {
		return Event{}, false
	}
	if xXIGetEventData(st.display, unsafe.Pointer(&buf[0])) == 0 {
		return Event{}, false
	}
	defer xXIFreeEventData(st.display, unsafe.Pointer(&buf[0]))
	dataPtr := *(*unsafe.Pointer)(unsafe.Pointer(&buf[48]))
	if dataPtr == nil {
		return Event{}, false
	}
	return parseXITouch(unsafe.Slice((*byte)(dataPtr), xiEvYOff+8), evtype)
}

func (h *x11Host) decodeKey(t int, buf []byte, state uint32) (Event, bool) {
	st := h.st
	keycode := uint(readU32(buf, xevKeycodeOff))
	ev := Event{Type: EventKey, Pressed: t == xKeyPress, KeyCode: int(keycode)}
	// Dead-key compose (P11): try XLookupString first — it handles dead keys (´+e=é) via X's compose table
	if st != nil && st.lib != nil && st.lib.xLookupString != nil && st.display != 0 {
		var tmp [32]byte
		var ks uintptr
		n := st.lib.xLookupString(unsafe.Pointer(&buf[0]), &tmp[0], len(tmp)-1, &ks, nil)
		if n > 0 {
			tmp[n] = 0
			s := string(tmp[:n])
			if s == "\r" || s == "\n" {
				ev.KeyCode = int(xkReturn)
				ev.Rune = 0
				return ev, true
			}
			if len(s) > 0 {
				// XLookupString already composed dead keys; use its result
				r, _ := decodeFirstRune(s)
				ev.KeyCode = int(ks)
				if ks == 0 {
					ev.KeyCode = int(r)
				}
				ev.Rune = r
				// Special keys still need keysym mapping
				switch ks {
				case xkTab:
					ev.KeyCode = int(xkTab)
				case xkReturn:
					ev.KeyCode = int(xkReturn)
				}
				return ev, true
			}
		}
	}
	if st != nil && st.keycodeToKeysym != nil && keycode != 0 {
		ks := xKeysymForState(st, keycode, state)
		ev.KeyCode = int(ks)
		if ks >= 0x20 && ks <= 0x7e {
			ev.Rune = rune(ks)
		}
		switch ks {
		case xkTab:
			ev.KeyCode = int(xkTab)
		case xkReturn:
			ev.KeyCode = int(xkReturn)
		case xkSpace:
			ev.KeyCode = int(xkSpace)
			ev.Rune = ' '
		case xkShiftL, xkShiftR:
			// keep keysym as KeyCode for focus.IsShift
		}
	}
	return ev, true
}

func decodeFirstRune(s string) (rune, int) {
	for i, r := range s {
		return r, i
	}
	return 0, 0
}

// --- geometry probe (Adopt) ---

func x11KeycodeToKeysym(lib *x11Lib) func(dpy uintptr, keycode uint, index int) uintptr {
	if lib == nil {
		return nil
	}
	return lib.keycodeToKeysym
}

// x11GetGeometry probes the current client size via XGetGeometry when the
// symbol is available; returns ok=false on failure (caller keeps defaults).
func x11GetGeometry(st *x11State) (w, h int, ok bool) {
	if st == nil || st.display == 0 || st.window == 0 {
		return 0, 0, false
	}
	lib, err := x11OpenLib()
	if err != nil {
		return 0, 0, false
	}
	var (
		xGetGeometry func(dpy, win uintptr, root *uintptr, x, y *int32, w, h *uint32, border *uint32, depth *uint32) int
	)
	purego.RegisterLibFunc(&xGetGeometry, lib.lib, "XGetGeometry")
	if xGetGeometry == nil {
		return 0, 0, false
	}
	var (
		rootRet uintptr
		x, y    int32
		wd, ht  uint32
		border  uint32
		depth   uint32
	)
	// XGetGeometry writes root_return unconditionally — a nil root pointer
	// dereferences address 0 in the X server client library.
	if xGetGeometry(st.display, st.window, &rootRet, &x, &y, &wd, &ht, &border, &depth) == 0 {
		return 0, 0, false
	}
	return int(wd), int(ht), true
}

func readU32(b []byte, off int) uint32 {
	if off+4 > len(b) {
		return 0
	}
	return uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16 | uint32(b[off+3])<<24
}

func readI32(b []byte, off int) int32 {
	if off+4 > len(b) {
		return 0
	}
	return int32(b[off]) | int32(b[off+1])<<8 | int32(b[off+2])<<16 | int32(b[off+3])<<24
}

func readU64(b []byte, off int) uint64 {
	if off+8 > len(b) {
		return 0
	}
	var v uint64
	for i := 0; i < 8; i++ {
		v |= uint64(b[off+i]) << (8 * i)
	}
	return v
}

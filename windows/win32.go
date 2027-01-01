//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	qrcode "github.com/skip2/go-qrcode"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procGetDpiForSystem               = user32.NewProc("GetDpiForSystem")
	procGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procRegisterWindowMessageW        = user32.NewProc("RegisterWindowMessageW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procUpdateWindow                  = user32.NewProc("UpdateWindow")
	procSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procPostMessageW                  = user32.NewProc("PostMessageW")
	procSendMessageW                  = user32.NewProc("SendMessageW")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procMessageBoxW                   = user32.NewProc("MessageBoxW")
	procCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = user32.NewProc("AppendMenuW")
	procTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	procDestroyMenu                   = user32.NewProc("DestroyMenu")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procBeginPaint                    = user32.NewProc("BeginPaint")
	procEndPaint                      = user32.NewProc("EndPaint")
	procFillRect                      = user32.NewProc("FillRect")
	procInvalidateRect                = user32.NewProc("InvalidateRect")
	procSetWindowTextW                = user32.NewProc("SetWindowTextW")
	procGetClientRect                 = user32.NewProc("GetClientRect")
	procDrawTextW                     = user32.NewProc("DrawTextW")
	procCreateIconIndirect            = user32.NewProc("CreateIconIndirect")
	procDestroyIcon                   = user32.NewProc("DestroyIcon")
	procOpenClipboard                 = user32.NewProc("OpenClipboard")
	procCloseClipboard                = user32.NewProc("CloseClipboard")
	procEmptyClipboard                = user32.NewProc("EmptyClipboard")
	procSetClipboardData              = user32.NewProc("SetClipboardData")
	procGetClipboardData              = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable    = user32.NewProc("IsClipboardFormatAvailable")
	procCountClipboardFormats         = user32.NewProc("CountClipboardFormats")
	procSendInput                     = user32.NewProc("SendInput")
	procMapVirtualKeyW                = user32.NewProc("MapVirtualKeyW")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW     = kernel32.NewProc("CreateMutexW")
	procCloseHandle      = kernel32.NewProc("CloseHandle")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procGlobalFree       = kernel32.NewProc("GlobalFree")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
	procLstrlenW         = kernel32.NewProc("lstrlenW")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")

	procCreateDIBSection = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap     = gdi32.NewProc("CreateBitmap")
	procDeleteObject     = gdi32.NewProc("DeleteObject")
	procGetStockObject   = gdi32.NewProc("GetStockObject")
	procCreateFontW      = gdi32.NewProc("CreateFontW")
	procSetBkMode        = gdi32.NewProc("SetBkMode")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
	procSelectObject     = gdi32.NewProc("SelectObject")

	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW  = advapi32.NewProc("RegDeleteValueW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")
)

const (
	errorAlreadyExists = 183

	wmNull        = 0x0000
	wmDestroy     = 0x0002
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmSetFont     = 0x0030
	wmCommand     = 0x0111
	wmLButtonUp   = 0x0202
	wmLButtonDbl  = 0x0203
	wmRButtonUp   = 0x0205
	wmContextMenu = 0x007B
	wmAppTray     = 0x8001

	wsOverlapped  = 0x00000000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabStop     = 0x00010000
	wsBorder      = 0x00800000
	esReadOnly    = 0x0800
	esAutoHScroll = 0x0080
	esCenter      = 0x0001
	wsExClientEdge = 0x00000200

	swShow = 5

	idcArrow = 32512

	mbOK              = 0x00000000
	mbIconInformation = 0x00000040
	mbIconError       = 0x00000010

	mfString    = 0x00000000
	mfSeparator = 0x00000800
	mfGrayed    = 0x00000001
	mfChecked   = 0x00000008

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmReturnCmd   = 0x0100
	tpmNonotify    = 0x0080

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nifInfo    = 0x00000010
	niifInfo   = 0x00000001

	cfUnicodeText = 13
	gmemMoveable  = 0x0002

	inputKeyboard   = 1
	keyeventfKeyUp  = 0x0002

	vkBack    = 0x08
	vkTab     = 0x09
	vkReturn  = 0x0D
	vkControl = 0x11
	vkEscape  = 0x1B
	vkA       = 0x41
	vkV       = 0x56
	vkZ       = 0x5A

	hkeyCurrentUser = uintptr(0x80000001)
	keyQueryValue   = 0x0001
	keySetValue     = 0x0002
	regSZ           = 1

	whiteBrush = 0
	blackBrush = 4
	transparentBk = 1
	dtCenter   = 0x0001
	dtVCenter  = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix = 0x0800

	smCxScreen = 0
	smCyScreen = 1

	// Tray menu command IDs
	cmdShowQR    = 1001
	cmdCopyLink  = 1002
	cmdOpenWeb   = 1003
	cmdAutostart = 1004
	cmdPreserve  = 1005
	cmdExit      = 1006

	// QR window control IDs
	ctrlURLEdit  = 2001
	ctrlCopyBtn  = 2002
	ctrlNextBtn  = 2003
	ctrlOpenBtn  = 2004

	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValName  = "Winoboard"
	mutexName   = `Local\WinoboardSingleInstance`
)

type winPoint struct {
	X, Y int32
}

type winRect struct {
	Left, Top, Right, Bottom int32
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winMsg struct {
	HWnd    uintptr
	Message uint32
	_       uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
	_       uint32
}

type paintStruct struct {
	HDC         uintptr
	FErase      int32
	RcPaint     winRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         guid
	HBalloonIcon     uintptr
}

type keybdInput struct {
	Type        uint32
	_           uint32
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	_           uint32
	DwExtraInfo uintptr
	_           [8]byte
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func copyUTF16Fixed(dst []uint16, s string) {
	u := utf16.Encode([]rune(s))
	if len(u) >= len(dst) {
		u = u[:len(dst)-1]
	}
	for i := range dst {
		dst[i] = 0
	}
	copy(dst, u)
}

func acquireSingleInstance() (func(), bool) {
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr(mutexName))))
	if h == 0 {
		return func() {}, true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == errorAlreadyExists {
		procCloseHandle.Call(h)
		return func() {}, false
	}
	return func() {
		procCloseHandle.Call(h)
	}, true
}

func showAlreadyRunningNotice() {
	procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("Winoboard is already running!\n\nLook for the blue W icon in the bottom-right tray (near the clock)."))),
		uintptr(unsafe.Pointer(utf16Ptr(appName))),
		mbOK|mbIconInformation,
	)
}

func showErrorNotice(msg string) {
	procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr(msg))),
		uintptr(unsafe.Pointer(utf16Ptr(appName))),
		mbOK|mbIconError,
	)
}

func enableDPIAwareness() {
	if procSetProcessDpiAwarenessContext.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
		r, _, _ := procSetProcessDpiAwarenessContext.Call(^uintptr(3))
		if r != 0 {
			return
		}
	}
	if procSetProcessDPIAware.Find() == nil {
		procSetProcessDPIAware.Call()
	}
}

func scaleDPI(px int32, dpi uint32) int32 {
	if dpi == 0 {
		dpi = 96
	}
	return int32(int64(px) * int64(dpi) / 96)
}

func getWindowDPI(hwnd uintptr) uint32 {
	if hwnd != 0 && procGetDpiForWindow.Find() == nil {
		d, _, _ := procGetDpiForWindow.Call(hwnd)
		if d > 0 {
			return uint32(d)
		}
	}
	if procGetDpiForSystem.Find() == nil {
		d, _, _ := procGetDpiForSystem.Call()
		if d > 0 {
			return uint32(d)
		}
	}
	return 96
}

// --- Windows Clipboard + SendInput Paster ---

type winPaster struct {
	mu                 sync.Mutex
	preserveClipboard  bool
	backupActive       bool
	hasSavedText       bool
	savedClipboardText string
	pasteSeq           uint64
}

func newPlatformPaster() *winPaster {
	return &winPaster{preserveClipboard: true}
}

func (p *winPaster) SetPreserveClipboard(enabled bool) {
	p.mu.Lock()
	p.preserveClipboard = enabled
	p.mu.Unlock()
}

func (p *winPaster) PreserveClipboard() bool {
	p.mu.Lock()
	v := p.preserveClipboard
	p.mu.Unlock()
	return v
}

func openClipboardRetry() bool {
	for i := 0; i < 12; i++ {
		r, _, _ := procOpenClipboard.Call(0)
		if r != 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func getClipboardTextLocked() (text string, hasText bool, hasAny bool) {
	cnt, _, _ := procCountClipboardFormats.Call()
	hasAny = cnt > 0
	avail, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText)
	if avail == 0 {
		return "", false, hasAny
	}
	hData, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if hData == 0 {
		return "", false, hasAny
	}
	ptr, _, _ := procGlobalLock.Call(hData)
	if ptr == 0 {
		return "", false, hasAny
	}
	defer procGlobalUnlock.Call(hData)

	length, _, _ := procLstrlenW.Call(ptr)
	if length == 0 {
		return "", true, hasAny
	}
	buf := make([]uint16, length)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, length*2)
	return string(utf16.Decode(buf)), true, hasAny
}

func setClipboardTextLocked(text string) error {
	u16 := utf16.Encode([]rune(text))
	u16 = append(u16, 0)
	byteLen := uintptr(len(u16) * 2)

	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return errors.New("GlobalAlloc failed")
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("GlobalLock failed")
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&u16[0])), byteLen)
	procGlobalUnlock.Call(hMem)

	procEmptyClipboard.Call()
	res, _, _ := procSetClipboardData.Call(cfUnicodeText, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return errors.New("SetClipboardData failed")
	}
	return nil
}

func makeKeyEvent(vk uint16, keyUp bool) keybdInput {
	scan, _, _ := procMapVirtualKeyW.Call(uintptr(vk), 0)
	var flags uint32
	if keyUp {
		flags = keyeventfKeyUp
	}
	return keybdInput{
		Type:    inputKeyboard,
		WVk:     vk,
		WScan:   uint16(scan),
		DwFlags: flags,
	}
}

func sendKeys(events []keybdInput) {
	if len(events) == 0 {
		return
	}
	procSendInput.Call(
		uintptr(len(events)),
		uintptr(unsafe.Pointer(&events[0])),
		unsafe.Sizeof(events[0]),
	)
}

func sendTapKey(vk uint16) {
	sendKeys([]keybdInput{
		makeKeyEvent(vk, false),
		makeKeyEvent(vk, true),
	})
}

func sendCtrlChord(vk uint16) {
	sendKeys([]keybdInput{
		makeKeyEvent(vkControl, false),
		makeKeyEvent(vk, false),
		makeKeyEvent(vk, true),
		makeKeyEvent(vkControl, true),
	})
}

func (p *winPaster) PasteText(text string, pressEnter bool) error {
	if text == "" {
		if pressEnter {
			sendTapKey(vkReturn)
		}
		return nil
	}

	normalized := normalizeNewlines(text)

	p.mu.Lock()
	defer p.mu.Unlock()

	preserve := p.preserveClipboard
	if !openClipboardRetry() {
		return errors.New("clipboard busy")
	}

	if preserve && !p.backupActive {
		saved, hasText, _ := getClipboardTextLocked()
		p.backupActive = true
		p.hasSavedText = hasText
		p.savedClipboardText = saved
	}

	err := setClipboardTextLocked(normalized)
	procCloseClipboard.Call()
	if err != nil {
		return err
	}

	sendCtrlChord(vkV)
	if pressEnter {
		time.Sleep(45 * time.Millisecond)
		sendTapKey(vkReturn)
	}

	p.pasteSeq++
	mySeq := p.pasteSeq

	if preserve && p.backupActive {
		go func(seq uint64) {
			time.Sleep(240 * time.Millisecond)
			p.mu.Lock()
			defer p.mu.Unlock()
			if p.pasteSeq != seq || !p.backupActive {
				return
			}
			saved := p.savedClipboardText
			hasSaved := p.hasSavedText
			p.backupActive = false
			p.hasSavedText = false
			p.savedClipboardText = ""
			if hasSaved && openClipboardRetry() {
				_ = setClipboardTextLocked(saved)
				procCloseClipboard.Call()
			}
		}(mySeq)
	}

	return nil
}

func (p *winPaster) PressKey(key string) error {
	switch key {
	case "enter":
		sendTapKey(vkReturn)
	case "backspace":
		sendTapKey(vkBack)
	case "undo":
		sendCtrlChord(vkZ)
	case "select_all":
		sendCtrlChord(vkA)
	case "tab":
		sendTapKey(vkTab)
	case "escape":
		sendTapKey(vkEscape)
	default:
		return errors.New("unsupported key")
	}
	return nil
}

func (p *winPaster) SetClipboardDirect(text string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !openClipboardRetry() {
		return false
	}
	err := setClipboardTextLocked(text)
	procCloseClipboard.Call()
	return err == nil
}

// --- Windows Autostart (HKCU Run) ---

func isAutostartEnabled() bool {
	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(utf16Ptr(runKeyPath))),
		0,
		keyQueryValue,
		uintptr(unsafe.Pointer(&hKey)),
	)
	if r != 0 {
		return false
	}
	defer procRegCloseKey.Call(hKey)

	var typ, size uint32
	r, _, _ = procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(utf16Ptr(runValName))),
		0,
		uintptr(unsafe.Pointer(&typ)),
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	return r == 0 && size > 0
}

func setAutostartEnabled(enable bool) error {
	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(utf16Ptr(runKeyPath))),
		0,
		keySetValue,
		uintptr(unsafe.Pointer(&hKey)),
	)
	if r != 0 {
		return fmt.Errorf("registry open failed: %d", r)
	}
	defer procRegCloseKey.Call(hKey)

	if !enable {
		procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(utf16Ptr(runValName))))
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	val := `"` + exePath + `"`
	u16 := utf16.Encode([]rune(val))
	u16 = append(u16, 0)
	r, _, _ = procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(utf16Ptr(runValName))),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)*2),
	)
	if r != 0 {
		return fmt.Errorf("registry write failed: %d", r)
	}
	return nil
}

// --- Crisp Runtime Tray Icon ---

func createAppIcon() uintptr {
	const size = 32
	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = size
	bi.BmiHeader.BiHeight = -size // top-down
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32

	var bits uintptr
	hColor, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&bi)),
		0,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if hColor == 0 || bits == 0 {
		return 0
	}

	pixels := make([]uint32, size*size)
	// Crisp blue rounded badge with a bold white "W"
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Rounded square mask (radius 7)
			inBadge := true
			rx, ry := 0, 0
			if x < 7 {
				rx = 7 - x
			} else if x > size-8 {
				rx = x - (size - 8)
			}
			if y < 7 {
				ry = 7 - y
			} else if y > size-8 {
				ry = y - (size - 8)
			}
			if rx*rx+ry*ry > 49 {
				inBadge = false
			}
			if !inBadge {
				pixels[y*size+x] = 0x00000000
				continue
			}
			// Subtle vertical gradient (#3B82F6 -> #1D4ED8)
			r := uint32(59 - y*30/size)
			g := uint32(130 - y*52/size)
			b := uint32(246 - y*30/size)
			pixels[y*size+x] = (0xFF << 24) | (r << 16) | (g << 8) | b
		}
	}

	// Paint crisp "W" glyph using 4 slanted thick strokes
	drawSeg := func(x0, y0, x1, y1, halfW float64) {
		dx := x1 - x0
		dy := y1 - y0
		lenSq := dx*dx + dy*dy
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				t := ((float64(x)-x0)*dx + (float64(y)-y0)*dy) / lenSq
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				px := x0 + t*dx
				py := y0 + t*dy
				ddx := float64(x) - px
				ddy := float64(y) - py
				if ddx*ddx+ddy*ddy <= halfW*halfW {
					pixels[y*size+x] = 0xFFFFFFFF
				}
			}
		}
	}
	drawSeg(6.5, 9.5, 10.5, 22.5, 1.8)
	drawSeg(10.5, 22.5, 15.5, 12.5, 1.65)
	drawSeg(15.5, 12.5, 20.5, 22.5, 1.65)
	drawSeg(20.5, 22.5, 24.5, 9.5, 1.8)

	procRtlMoveMemory.Call(bits, uintptr(unsafe.Pointer(&pixels[0])), uintptr(len(pixels)*4))

	maskBytes := make([]byte, (size/8)*size)
	hMask, _, _ := procCreateBitmap.Call(size, size, 1, 1, uintptr(unsafe.Pointer(&maskBytes[0])))

	ii := iconInfo{
		FIcon:    1,
		HbmMask:  hMask,
		HbmColor: hColor,
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	procDeleteObject.Call(hColor)
	if hMask != 0 {
		procDeleteObject.Call(hMask)
	}
	return hIcon
}

// --- Tray + Native QR Popup Window ---

type trayApp struct {
	hInst          uintptr
	hIcon          uintptr
	trayHwnd       uintptr
	qrHwnd         uintptr
	qrEditHwnd     uintptr
	qrNextBtnHwnd  uintptr
	qrFont         uintptr
	qrTitleFont    uintptr
	qrBlackBrush   uintptr
	qrWhiteBrush   uintptr
	taskbarCreated uint32

	hostname   string
	port       int
	ips        []string
	ipIdx      int
	qrMatrix   [][]bool
	paster     *winPaster
	onShutdown func()
}

var globalTray *trayApp

func (a *trayApp) currentIP() string {
	if len(a.ips) == 0 {
		a.ips = getLANIPs()
	}
	if a.ipIdx >= len(a.ips) {
		a.ipIdx = 0
	}
	return a.ips[a.ipIdx]
}

func (a *trayApp) currentURL() string {
	return fmt.Sprintf("http://%s:%d", a.currentIP(), a.port)
}

func (a *trayApp) refreshQRData() {
	a.ips = getLANIPs()
	if a.ipIdx >= len(a.ips) {
		a.ipIdx = 0
	}
	qr, err := qrcode.New(a.currentURL(), qrcode.Medium)
	if err == nil {
		a.qrMatrix = qr.Bitmap()
	} else {
		a.qrMatrix = nil
	}
}

func (a *trayApp) addTrayIcon(showBalloon bool) {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.trayHwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmAppTray
	nid.HIcon = a.hIcon
	copyUTF16Fixed(nid.SzTip[:], fmt.Sprintf("Winoboard — %s", a.currentURL()))
	if showBalloon {
		nid.UFlags |= nifInfo
		nid.DwInfoFlags = niifInfo
		copyUTF16Fixed(nid.SzInfoTitle[:], "Winoboard Ready")
		copyUTF16Fixed(nid.SzInfo[:], fmt.Sprintf("Open the Winoboard app on your phone, or click this icon for the QR code (%s).", a.currentURL()))
	}
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func (a *trayApp) showBalloon(title, text string) {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.trayHwnd
	nid.UID = 1
	nid.UFlags = nifInfo | nifTip
	nid.DwInfoFlags = niifInfo
	copyUTF16Fixed(nid.SzTip[:], fmt.Sprintf("Winoboard — %s", a.currentURL()))
	copyUTF16Fixed(nid.SzInfoTitle[:], title)
	copyUTF16Fixed(nid.SzInfo[:], text)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (a *trayApp) removeTrayIcon() {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.trayHwnd
	nid.UID = 1
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func (a *trayApp) openInBrowser(url string) {
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16Ptr("open"))), uintptr(unsafe.Pointer(utf16Ptr(url))), 0, 0, swShow)
}

func (a *trayApp) showContextMenu() {
	a.ips = getLANIPs()
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	procAppendMenuW.Call(hMenu, mfString|mfGrayed, 0, uintptr(unsafe.Pointer(utf16Ptr("Winoboard · "+a.currentIP()))))
	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	procAppendMenuW.Call(hMenu, mfString, cmdShowQR, uintptr(unsafe.Pointer(utf16Ptr("Show QR Code & Web Link"))))
	procAppendMenuW.Call(hMenu, mfString, cmdCopyLink, uintptr(unsafe.Pointer(utf16Ptr("Copy Web Link"))))
	procAppendMenuW.Call(hMenu, mfString, cmdOpenWeb, uintptr(unsafe.Pointer(utf16Ptr("Open Web Page"))))
	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)

	autoFlags := uintptr(mfString)
	if isAutostartEnabled() {
		autoFlags |= mfChecked
	}
	procAppendMenuW.Call(hMenu, autoFlags, cmdAutostart, uintptr(unsafe.Pointer(utf16Ptr("Start with Windows"))))

	preserveFlags := uintptr(mfString)
	if a.paster.PreserveClipboard() {
		preserveFlags |= mfChecked
	}
	procAppendMenuW.Call(hMenu, preserveFlags, cmdPreserve, uintptr(unsafe.Pointer(utf16Ptr("Keep Previous Clipboard"))))

	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	procAppendMenuW.Call(hMenu, mfString, cmdExit, uintptr(unsafe.Pointer(utf16Ptr("Exit"))))

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(a.trayHwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		hMenu,
		tpmReturnCmd|tpmNonotify|tpmRightButton|tpmBottomAlign,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		a.trayHwnd,
		0,
	)
	procPostMessageW.Call(a.trayHwnd, wmNull, 0, 0)

	switch cmd {
	case cmdShowQR:
		a.showQRWindow()
	case cmdCopyLink:
		if a.paster.SetClipboardDirect(a.currentURL()) {
			a.showBalloon("Link Copied", a.currentURL())
		}
	case cmdOpenWeb:
		a.openInBrowser(a.currentURL())
	case cmdAutostart:
		cur := isAutostartEnabled()
		if err := setAutostartEnabled(!cur); err != nil {
			showErrorNotice("Could not update Start with Windows setting:\n" + err.Error())
		}
	case cmdPreserve:
		a.paster.SetPreserveClipboard(!a.paster.PreserveClipboard())
	case cmdExit:
		a.removeTrayIcon()
		if a.onShutdown != nil {
			a.onShutdown()
		}
		procPostQuitMessage.Call(0)
	}
}

func (a *trayApp) makeFont(height int32, weight int32) uintptr {
	h, _, _ := procCreateFontW.Call(
		uintptr(-height),
		0, 0, 0,
		uintptr(weight),
		0, 0, 0,
		1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16Ptr("Segoe UI"))),
	)
	return h
}

func (a *trayApp) showQRWindow() {
	a.refreshQRData()
	if a.qrHwnd != 0 {
		if a.qrEditHwnd != 0 {
			procSetWindowTextW.Call(a.qrEditHwnd, uintptr(unsafe.Pointer(utf16Ptr(a.currentURL()))))
		}
		if a.qrNextBtnHwnd != 0 {
			sw := uintptr(0)
			if len(a.ips) > 1 {
				sw = swShow
			}
			procShowWindow.Call(a.qrNextBtnHwnd, sw)
		}
		procInvalidateRect.Call(a.qrHwnd, 0, 1)
		procShowWindow.Call(a.qrHwnd, swShow)
		procSetForegroundWindow.Call(a.qrHwnd)
		return
	}

	dpi := getWindowDPI(0)
	winW := scaleDPI(340, dpi)
	winH := scaleDPI(435, dpi)
	sx, _, _ := procGetSystemMetrics.Call(smCxScreen)
	sy, _, _ := procGetSystemMetrics.Call(smCyScreen)
	posX := (int32(sx) - winW) / 2
	posY := (int32(sy) - winH) / 2

	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("WinoboardQRClass"))),
		uintptr(unsafe.Pointer(utf16Ptr("Winoboard — Connect Phone"))),
		style,
		uintptr(posX), uintptr(posY),
		uintptr(winW), uintptr(winH),
		0, 0, a.hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	a.qrHwnd = hwnd
	dpi = getWindowDPI(hwnd)
	a.qrFont = a.makeFont(scaleDPI(14, dpi), 400)
	a.qrTitleFont = a.makeFont(scaleDPI(18, dpi), 700)

	var rc winRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	cw := rc.Right - rc.Left

	pad := scaleDPI(20, dpi)
	editY := scaleDPI(298, dpi)
	editH := scaleDPI(28, dpi)

	a.qrEditHwnd, _, _ = procCreateWindowExW.Call(
		wsExClientEdge,
		uintptr(unsafe.Pointer(utf16Ptr("EDIT"))),
		uintptr(unsafe.Pointer(utf16Ptr(a.currentURL()))),
		wsChild|wsVisible|esReadOnly|esAutoHScroll|esCenter,
		uintptr(pad), uintptr(editY), uintptr(cw-pad*2), uintptr(editH),
		hwnd, ctrlURLEdit, a.hInst, 0,
	)

	btnY := editY + editH + scaleDPI(12, dpi)
	btnH := scaleDPI(32, dpi)
	gap := scaleDPI(8, dpi)
	btnW := (cw - pad*2 - gap) / 2

	copyBtn, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
		uintptr(unsafe.Pointer(utf16Ptr("Copy Link"))),
		wsChild|wsVisible|wsTabStop,
		uintptr(pad), uintptr(btnY), uintptr(btnW), uintptr(btnH),
		hwnd, ctrlCopyBtn, a.hInst, 0,
	)
	openBtn, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
		uintptr(unsafe.Pointer(utf16Ptr("Open Page"))),
		wsChild|wsVisible|wsTabStop,
		uintptr(pad+btnW+gap), uintptr(btnY), uintptr(btnW), uintptr(btnH),
		hwnd, ctrlOpenBtn, a.hInst, 0,
	)

	nextBtn, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
		uintptr(unsafe.Pointer(utf16Ptr("Switch Network IP"))),
		wsChild|wsTabStop,
		uintptr(pad), uintptr(btnY+btnH+scaleDPI(8, dpi)), uintptr(cw-pad*2), uintptr(scaleDPI(28, dpi)),
		hwnd, ctrlNextBtn, a.hInst, 0,
	)
	a.qrNextBtnHwnd = nextBtn
	if len(a.ips) > 1 {
		procShowWindow.Call(nextBtn, swShow)
	}

	if a.qrFont != 0 {
		procSendMessageW.Call(a.qrEditHwnd, wmSetFont, a.qrFont, 1)
		procSendMessageW.Call(copyBtn, wmSetFont, a.qrFont, 1)
		procSendMessageW.Call(openBtn, wmSetFont, a.qrFont, 1)
		procSendMessageW.Call(nextBtn, wmSetFont, a.qrFont, 1)
	}

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
}

func (a *trayApp) paintQRWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var rc winRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), a.qrWhiteBrush)

	dpi := getWindowDPI(hwnd)
	cw := rc.Right - rc.Left

	procSetBkMode.Call(hdc, transparentBk)
	procSetTextColor.Call(hdc, 0x002A170F) // dark slate BGR

	if a.qrTitleFont != 0 {
		old, _, _ := procSelectObject.Call(hdc, a.qrTitleFont)
		titleRc := winRect{Left: 0, Top: scaleDPI(12, dpi), Right: cw, Bottom: scaleDPI(38, dpi)}
		title := utf16Ptr("Winoboard · " + a.hostname)
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(title)), ^uintptr(0), uintptr(unsafe.Pointer(&titleRc)), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
		procSelectObject.Call(hdc, old)
	}

	if a.qrFont != 0 {
		procSetTextColor.Call(hdc, 0x00695547)
		old, _, _ := procSelectObject.Call(hdc, a.qrFont)
		subRc := winRect{Left: scaleDPI(12, dpi), Top: scaleDPI(38, dpi), Right: cw - scaleDPI(12, dpi), Bottom: scaleDPI(58, dpi)}
		sub := utf16Ptr("Scan with phone camera for instant web typing")
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(sub)), ^uintptr(0), uintptr(unsafe.Pointer(&subRc)), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
		procSelectObject.Call(hdc, old)
	}

	// Render crisp QR matrix using pure Win32 FillRect (zero bitmap bloat).
	if len(a.qrMatrix) > 0 {
		n := int32(len(a.qrMatrix))
		boxSize := scaleDPI(220, dpi)
		cell := boxSize / n
		if cell < 1 {
			cell = 1
		}
		qrTotal := cell * n
		startX := (cw - qrTotal) / 2
		startY := scaleDPI(66, dpi) + (boxSize-qrTotal)/2

		for y, row := range a.qrMatrix {
			for x, black := range row {
				if black {
					r := winRect{
						Left:   startX + int32(x)*cell,
						Top:    startY + int32(y)*cell,
						Right:  startX + int32(x+1)*cell,
						Bottom: startY + int32(y+1)*cell,
					}
					procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), a.qrBlackBrush)
				}
			}
		}
	}
}

func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := globalTray
	if a != nil && uint32(msg) == a.taskbarCreated && a.taskbarCreated != 0 {
		a.addTrayIcon(false)
		return 0
	}
	switch msg {
	case wmAppTray:
		switch lParam {
		case wmRButtonUp, wmContextMenu:
			if a != nil {
				a.showContextMenu()
			}
			return 0
		case wmLButtonUp, wmLButtonDbl:
			if a != nil {
				a.showQRWindow()
			}
			return 0
		}
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return ret
}

func qrWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := globalTray
	switch msg {
	case wmPaint:
		if a != nil {
			a.paintQRWindow(hwnd)
		}
		return 0
	case wmCommand:
		if a == nil {
			break
		}
		id := wParam & 0xFFFF
		switch id {
		case ctrlCopyBtn:
			a.paster.SetClipboardDirect(a.currentURL())
			a.showBalloon("Link Copied", a.currentURL())
			return 0
		case ctrlOpenBtn:
			a.openInBrowser(a.currentURL())
			return 0
		case ctrlNextBtn:
			a.ips = getLANIPs()
			if len(a.ips) > 0 {
				a.ipIdx = (a.ipIdx + 1) % len(a.ips)
			}
			qr, err := qrcode.New(a.currentURL(), qrcode.Medium)
			if err == nil {
				a.qrMatrix = qr.Bitmap()
			}
			if a.qrEditHwnd != 0 {
				procSetWindowTextW.Call(a.qrEditHwnd, uintptr(unsafe.Pointer(utf16Ptr(a.currentURL()))))
			}
			procInvalidateRect.Call(hwnd, 0, 1)
			return 0
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if a != nil {
			a.qrHwnd = 0
			a.qrEditHwnd = 0
			a.qrNextBtnHwnd = 0
			if a.qrFont != 0 {
				procDeleteObject.Call(a.qrFont)
				a.qrFont = 0
			}
			if a.qrTitleFont != 0 {
				procDeleteObject.Call(a.qrTitleFont)
				a.qrTitleFont = 0
			}
		}
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return ret
}

func runTrayLoop(hostname string, port int, paster *winPaster, onShutdown func()) {
	runtime.LockOSThread()
	enableDPIAwareness()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	whiteBrushHandle, _, _ := procGetStockObject.Call(whiteBrush)
	blackBrushHandle, _, _ := procGetStockObject.Call(blackBrush)

	hIcon := createAppIcon()
	tbCreated, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16Ptr("TaskbarCreated"))))

	app := &trayApp{
		hInst:          hInst,
		hIcon:          hIcon,
		qrWhiteBrush:   whiteBrushHandle,
		qrBlackBrush:   blackBrushHandle,
		taskbarCreated: uint32(tbCreated),
		hostname:       hostname,
		port:           port,
		ips:            getLANIPs(),
		paster:         paster,
		onShutdown:     onShutdown,
	}
	globalTray = app

	// Register hidden tray window class.
	trayClass := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInst,
		HIcon:         hIcon,
		HIconSm:       hIcon,
		LpszClassName: utf16Ptr("WinoboardTrayClass"),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&trayClass)))

	// Register QR popup window class.
	qrClass := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(qrWndProc),
		HInstance:     hInst,
		HIcon:         hIcon,
		HIconSm:       hIcon,
		HCursor:       cursor,
		HbrBackground: whiteBrushHandle,
		LpszClassName: utf16Ptr("WinoboardQRClass"),
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&qrClass)))

	trayHwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("WinoboardTrayClass"))),
		uintptr(unsafe.Pointer(utf16Ptr("Winoboard"))),
		wsOverlapped,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	app.trayHwnd = trayHwnd
	app.addTrayIcon(true)

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	app.removeTrayIcon()
	if hIcon != 0 {
		procDestroyIcon.Call(hIcon)
	}
}

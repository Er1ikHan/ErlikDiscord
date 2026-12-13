package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	procSetProcessDPIAware       = user32.NewProc("SetProcessDPIAware")
	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW             = kernel32.NewProc("CreateMutexW")
	procGetLastError             = kernel32.NewProc("GetLastError")
	procCreateToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = kernel32.NewProc("Process32FirstW")
	procProcess32NextW           = kernel32.NewProc("Process32NextW")
	procCloseHandle              = kernel32.NewProc("CloseHandle")

	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procShowWindow         = user32.NewProc("ShowWindow")
	procUpdateWindow       = user32.NewProc("UpdateWindow")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procTranslateMessage   = user32.NewProc("TranslateMessage")
	procDispatchMessageW   = user32.NewProc("DispatchMessageW")
	procPostQuitMessage    = user32.NewProc("PostQuitMessage")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procLoadCursorW        = user32.NewProc("LoadCursorW")
	procLoadIconW          = user32.NewProc("LoadIconW")
	procGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	procSetWindowTextW     = user32.NewProc("SetWindowTextW")
	procEnableWindow       = user32.NewProc("EnableWindow")
	procInvalidateRect     = user32.NewProc("InvalidateRect")
	procPostMessageW       = user32.NewProc("PostMessageW")
	procSendMessageW       = user32.NewProc("SendMessageW")
	procBeginPaint         = user32.NewProc("BeginPaint")
	procEndPaint           = user32.NewProc("EndPaint")
	procFillRect           = user32.NewProc("FillRect")
	procFrameRect          = user32.NewProc("FrameRect")
	procDrawTextW          = user32.NewProc("DrawTextW")
	procSetTimer           = user32.NewProc("SetTimer")
	procKillTimer          = user32.NewProc("KillTimer")
	procReleaseCapture     = user32.NewProc("ReleaseCapture")
	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procScreenToClient     = user32.NewProc("ScreenToClient")
	procGetWindowRect      = user32.NewProc("GetWindowRect")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	procAppendMenuW        = user32.NewProc("AppendMenuW")
	procTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	procDestroyMenu        = user32.NewProc("DestroyMenu")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")
	procMessageBoxW        = user32.NewProc("MessageBoxW")

	procCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	procCreatePen          = gdi32.NewProc("CreatePen")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procRoundRect          = gdi32.NewProc("RoundRect")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procSetTextColor       = gdi32.NewProc("SetTextColor")
	procSetBkColor         = gdi32.NewProc("SetBkColor")
	procCreateFontW        = gdi32.NewProc("CreateFontW")

	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	procShellNotifyIconW      = shell32.NewProc("Shell_NotifyIconW")
)

const (
	th32csSnapProcess = 0x00000002
	errorAlreadyExist = 183

	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsPopup        = 0x80000000
	wsVisible      = 0x10000000
	wsChild        = 0x40000000
	wsTabStop      = 0x00010000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080

	bsOwnerDraw    = 0x0000000B
	bsAutoCheckBox = 0x00000003
	bmGetCheck     = 0x00F0
	bmSetCheck     = 0x00F1
	bstChecked     = 1

	wmDestroy      = 0x0002
	wmPaint        = 0x000F
	wmSetFont      = 0x0030
	wmDrawItem     = 0x002B
	wmCommand      = 0x0111
	wmTimer        = 0x0113
	wmLButtonDown  = 0x0201
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
	wmCtlColorStat = 0x0138
	wmCtlColorBtn  = 0x0135
	wmSysCommand   = 0x0112
	wmApp          = 0x8000
	wmTrayCallback = wmApp + 1
	wmJobDone      = wmApp + 2

	scMove         = 0xF012
	htCaption      = 2
	wmNCLButtonDn  = 0x00A1

	swShow         = 5
	swHide         = 0
	swRestore      = 9

	smCxScreen     = 0
	smCyScreen     = 1

	idcArrow       = 32512
	idiApplication = 32512

	dtCenter       = 0x00000001
	dtVCenter      = 0x00000004
	dtSingleLine   = 0x00000020
	dtLeft         = 0x00000000
	dtWordBreak    = 0x00000010

	odsSelected    = 0x0001
	odsDisabled    = 0x0004

	transparentBk  = 1
	psSolid        = 0

	nimAdd         = 0x00000000
	nimDelete      = 0x00000002
	nifMessage     = 0x00000001
	nifIcon        = 0x00000002
	nifTip         = 0x00000004

	mfString       = 0x00000000
	mfSeparator    = 0x00000800
	tpmRightButton = 0x0002
)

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

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	HDC        uintptr
	FErase     int32
	RcPaint    rect
	FRestore   int32
	FIncUpdate int32
	RgbReserve [32]byte
}

type drawItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemAction uint32
	ItemState  uint32
	HwndItem   uintptr
	HDC        uintptr
	RcItem     rect
	ItemData   uintptr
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
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type processEntry32W struct {
	DwSize              uint32
	CntUsage            uint32
	Th32ProcessID       uint32
	Th32DefaultHeapID   uintptr
	Th32ModuleID        uint32
	CntThreads          uint32
	Th32ParentProcessID uint32
	PcPriClassBase      int32
	DwFlags             uint32
	SzExeFile           [260]uint16
}

func rgb(r, g, b byte) uintptr {
	return uintptr(uint32(r) | uint32(g)<<8 | uint32(b)<<16)
}

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func getHInstance() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func setDPIAware() {
	procSetProcessDPIAware.Call()
}

func enableDarkWindow(hwnd uintptr, rounded bool) {
	dark := int32(1)
	procDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	if rounded {
		pref := int32(2) // DWMWCP_ROUND
		procDwmSetWindowAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&pref)), 4)
	}
}

func createUIFont(size int32, bold bool) uintptr {
	weight := int32(400)
	if bold {
		weight = 700
	}
	h, _, _ := procCreateFontW.Call(
		uintptr(size), 0, 0, 0, uintptr(weight),
		0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16Ptr("Segoe UI"))),
	)
	return h
}

type btnStyle struct {
	Text   string
	Bg     uintptr
	BgDown uintptr
	Border uintptr
	Fg     uintptr
}

func drawStyledButton(dis *drawItemStruct, font uintptr, st btnStyle, radius int32) {
	bg := st.Bg
	fg := st.Fg
	if (dis.ItemState & odsDisabled) != 0 {
		bg = rgb(43, 45, 49)
		fg = rgb(130, 134, 142)
	} else if (dis.ItemState & odsSelected) != 0 {
		bg = st.BgDown
	}

	brush, _, _ := procCreateSolidBrush.Call(bg)
	borderCol := st.Border
	if borderCol == 0 {
		borderCol = bg
	}
	pen, _, _ := procCreatePen.Call(psSolid, 1, borderCol)
	oldBrush, _, _ := procSelectObject.Call(dis.HDC, brush)
	oldPen, _, _ := procSelectObject.Call(dis.HDC, pen)
	oldFont, _, _ := procSelectObject.Call(dis.HDC, font)

	procRoundRect.Call(
		dis.HDC,
		uintptr(dis.RcItem.Left), uintptr(dis.RcItem.Top),
		uintptr(dis.RcItem.Right), uintptr(dis.RcItem.Bottom),
		uintptr(radius), uintptr(radius),
	)

	procSetBkMode.Call(dis.HDC, transparentBk)
	procSetTextColor.Call(dis.HDC, fg)
	r := dis.RcItem
	procDrawTextW.Call(
		dis.HDC,
		uintptr(unsafe.Pointer(utf16Ptr(st.Text))),
		^uintptr(0),
		uintptr(unsafe.Pointer(&r)),
		dtCenter|dtVCenter|dtSingleLine,
	)

	procSelectObject.Call(dis.HDC, oldFont)
	procSelectObject.Call(dis.HDC, oldPen)
	procSelectObject.Call(dis.HDC, oldBrush)
	procDeleteObject.Call(pen)
	procDeleteObject.Call(brush)
}

func messageBox(hwnd uintptr, title, body string, flags uint32) {
	procMessageBoxW.Call(
		hwnd,
		uintptr(unsafe.Pointer(utf16Ptr(body))),
		uintptr(unsafe.Pointer(utf16Ptr(title))),
		uintptr(flags),
	)
}

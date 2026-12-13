package main

import (
	"syscall"
	"time"
	"unsafe"
)

const (
	idSwVencord = 201
	idSwClean   = 202
	idSwManager = 203
	idSwHide    = 204
	idSwExit    = 205

	swTimerID = 1
)

type switcherState struct {
	hwnd       uintptr
	btnVencord uintptr
	btnClean   uintptr
	btnManager uintptr
	btnHide    uintptr
	bgBrush    uintptr
	fontReg    uintptr
	fontBold   uintptr
	nid        notifyIconDataW
	startedAt  time.Time
	seenPhx    bool
}

var sw *switcherState

func getSwitcherButtonStyle(id uint32) (btnStyle, bool) {
	switch id {
	case idSwVencord:
		return btnStyle{
			Text:   "Vencord'a Geç",
			Bg:     rgb(88, 101, 242),
			BgDown: rgb(71, 82, 196),
			Fg:     rgb(255, 255, 255),
		}, true
	case idSwClean:
		return btnStyle{
			Text:   "Orijinal Discord",
			Bg:     rgb(36, 128, 70),
			BgDown: rgb(26, 99, 52),
			Fg:     rgb(255, 255, 255),
		}, true
	case idSwManager:
		return btnStyle{
			Text:   "Yönetici",
			Bg:     rgb(56, 58, 64),
			BgDown: rgb(78, 80, 88),
			Border: rgb(78, 80, 88),
			Fg:     rgb(255, 255, 255),
		}, true
	case idSwHide:
		return btnStyle{
			Text:   "–",
			Bg:     rgb(43, 45, 49),
			BgDown: rgb(65, 68, 75),
			Border: rgb(63, 65, 71),
			Fg:     rgb(200, 204, 210),
		}, true
	}
	return btnStyle{}, false
}

func (s *switcherState) showTrayMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	procAppendMenuW.Call(menu, mfString, idSwVencord, uintptr(unsafe.Pointer(utf16Ptr("Vencord'a Geç"))))
	procAppendMenuW.Call(menu, mfString, idSwClean, uintptr(unsafe.Pointer(utf16Ptr("Orijinal Temiz Discord'a Geç"))))
	procAppendMenuW.Call(menu, mfString, idSwManager, uintptr(unsafe.Pointer(utf16Ptr("Yönetici Penceresini Aç"))))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	toggleLabel := "Geçiş Çubuğunu Göster"
	vis, _, _ := procIsWindowVisible.Call(s.hwnd)
	if vis != 0 {
		toggleLabel = "Geçiş Çubuğunu Gizle"
	}
	procAppendMenuW.Call(menu, mfString, idSwHide, uintptr(unsafe.Pointer(utf16Ptr(toggleLabel))))
	procAppendMenuW.Call(menu, mfString, idSwExit, uintptr(unsafe.Pointer(utf16Ptr("Çıkış"))))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(s.hwnd)
	procTrackPopupMenu.Call(menu, tpmRightButton, uintptr(pt.X), uintptr(pt.Y), 0, s.hwnd, 0)
}

func (s *switcherState) handleCommand(id uint32) {
	switch id {
	case idSwVencord:
		go func() {
			if err := LaunchVencordDiscord(); err != nil {
				messageBox(s.hwnd, "Vencord Phoenix Switcher", err.Error(), 0x10)
				return
			}
			procPostMessageW.Call(s.hwnd, wmDestroy, 0, 0)
		}()
	case idSwClean:
		go func() {
			if err := RestoreCleanDiscord(false, true); err != nil {
				messageBox(s.hwnd, "Vencord Phoenix Switcher", err.Error(), 0x10)
				return
			}
			procPostMessageW.Call(s.hwnd, wmDestroy, 0, 0)
		}()
	case idSwManager:
		_ = OpenManagerProcess()
	case idSwHide:
		vis, _, _ := procIsWindowVisible.Call(s.hwnd)
		if vis != 0 {
			procShowWindow.Call(s.hwnd, swHide)
		} else {
			procShowWindow.Call(s.hwnd, swShow)
			procSetForegroundWindow.Call(s.hwnd)
		}
	case idSwExit:
		procDestroyWindow.Call(s.hwnd)
	}
}

func switcherWndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	switch uMsg {
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		r := rect{0, 0, 446, 44}
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), sw.bgBrush)
		borderBrush, _, _ := procCreateSolidBrush.Call(rgb(63, 65, 71))
		procFrameRect.Call(hdc, uintptr(unsafe.Pointer(&r)), borderBrush)
		procDeleteObject.Call(borderBrush)

		procSetBkMode.Call(hdc, transparentBk)
		oldFont, _, _ := procSelectObject.Call(hdc, sw.fontBold)
		procSetTextColor.Call(hdc, rgb(249, 115, 22))
		lblR := rect{12, 0, 92, 44}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr("Phoenix"))), ^uintptr(0), uintptr(unsafe.Pointer(&lblR)), dtLeft|dtVCenter|dtSingleLine)
		procSelectObject.Call(hdc, oldFont)

		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmLButtonDown:
		procReleaseCapture.Call()
		procSendMessageW.Call(hwnd, wmNCLButtonDn, htCaption, 0)
		return 0

	case wmDrawItem:
		dis := (*drawItemStruct)(unsafe.Pointer(lParam))
		if st, ok := getSwitcherButtonStyle(dis.CtlID); ok {
			drawStyledButton(dis, sw.fontBold, st, 6)
			return 1
		}

	case wmCommand:
		sw.handleCommand(uint32(wParam & 0xFFFF))
		return 0

	case wmTrayCallback:
		if uint32(lParam) == wmLButtonUp {
			vis, _, _ := procIsWindowVisible.Call(hwnd)
			if vis != 0 {
				procShowWindow.Call(hwnd, swHide)
			} else {
				procShowWindow.Call(hwnd, swShow)
				procSetForegroundWindow.Call(hwnd)
			}
			return 0
		}
		if uint32(lParam) == wmRButtonUp {
			sw.showTrayMenu()
			return 0
		}

	case wmTimer:
		if isPhoenixRunning() {
			sw.seenPhx = true
		} else if sw.seenPhx || time.Since(sw.startedAt) > 15*time.Second {
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case wmDestroy:
		procKillTimer.Call(hwnd, swTimerID)
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&sw.nid)))
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

func runSwitcherGUI() {
	mtx, _, _ := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr("Local\\VencordPhoenixSwitcherMutex"))))
	if mtx != 0 {
		lastErr, _, _ := procGetLastError.Call()
		if lastErr == errorAlreadyExist {
			return
		}
		defer procCloseHandle.Call(mtx)
	}

	setDPIAware()
	hInst := getHInstance()

	bgBrush, _, _ := procCreateSolidBrush.Call(rgb(30, 31, 34))
	sw = &switcherState{
		bgBrush:   bgBrush,
		fontReg:   createUIFont(-13, false),
		fontBold:  createUIFont(-13, true),
		startedAt: time.Now(),
	}

	className := utf16Ptr("VencordPhoenixSwitcherClass")
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	icon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(switcherWndProc),
		HInstance:     hInst,
		HIcon:         icon,
		HCursor:       cursor,
		HbrBackground: bgBrush,
		LpszClassName: className,
		HIconSm:       icon,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	winW, winH := int32(446), int32(44)
	scrW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	posX := (int32(scrW) - winW) / 2
	posY := int32(10)

	hwnd, _, _ := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("Phoenix Switcher"))),
		wsPopup|wsVisible,
		uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	sw.hwnd = hwnd
	enableDarkWindow(hwnd, true)

	createBtn := func(text string, x, y, w, h int32, id uint32) uintptr {
		c, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
			uintptr(unsafe.Pointer(utf16Ptr(text))),
			uintptr(wsChild|wsVisible|bsOwnerDraw),
			uintptr(x), uintptr(y), uintptr(w), uintptr(h),
			hwnd, uintptr(id), hInst, 0,
		)
		procSendMessageW.Call(c, wmSetFont, sw.fontBold, 1)
		return c
	}

	sw.btnVencord = createBtn("Vencord'a Geç", 88, 7, 114, 30, idSwVencord)
	sw.btnClean = createBtn("Orijinal Discord", 208, 7, 116, 30, idSwClean)
	sw.btnManager = createBtn("Yönetici", 330, 7, 74, 30, idSwManager)
	sw.btnHide = createBtn("–", 410, 7, 28, 30, idSwHide)

	sw.nid = notifyIconDataW{
		CbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:             hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTrayCallback,
		HIcon:            icon,
	}
	tip, _ := syscall.UTF16FromString("Discord Phoenix Geçiş Çubuğu (Sağ tık: Menü)")
	copy(sw.nid.SzTip[:], tip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&sw.nid)))

	procSetTimer.Call(hwnd, swTimerID, 2000, 0)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

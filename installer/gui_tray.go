package main

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	idTrayVencord = 201
	idTrayClean   = 202
	idTrayManager = 203
	idTrayExit    = 204
)

type trayState struct {
	hwnd      uintptr
	nid       notifyIconDataW
	startedAt time.Time
	seenPhx   bool
}

var tray *trayState

func (t *trayState) showMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	procAppendMenuW.Call(menu, mfString, idTrayVencord, uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord (Vencord)'a Geç"))))
	procAppendMenuW.Call(menu, mfString, idTrayClean, uintptr(unsafe.Pointer(utf16Ptr("Orijinal Temiz Discord'a Geç"))))
	procAppendMenuW.Call(menu, mfString, idTrayManager, uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord Yöneticisini Aç"))))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	procAppendMenuW.Call(menu, mfString, idTrayExit, uintptr(unsafe.Pointer(utf16Ptr("Çıkış"))))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(t.hwnd)
	procTrackPopupMenu.Call(menu, tpmRightButton, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
}

func (t *trayState) handleCommand(id uint32) {
	switch id {
	case idTrayVencord:
		go func() {
			if err := LaunchVencordDiscord(); err != nil {
				messageBox(0, "ErlikDiscord", err.Error(), 0x10)
				return
			}
			procPostMessageW.Call(t.hwnd, wmCloseApp, 0, 0)
		}()
	case idTrayClean:
		go func() {
			if err := RestoreCleanDiscord(false, true); err != nil {
				messageBox(0, "ErlikDiscord", err.Error(), 0x10)
				return
			}
			procPostMessageW.Call(t.hwnd, wmCloseApp, 0, 0)
		}()
	case idTrayManager:
		_ = OpenManagerProcess()
	case idTrayExit:
		procPostMessageW.Call(t.hwnd, wmCloseApp, 0, 0)
	}
}

func trayWndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	switch uMsg {
	case wmCommand:
		tray.handleCommand(uint32(wParam & 0xFFFF))
		return 0

	case wmTrayCallback:
		if uint32(lParam) == wmLButtonUp || uint32(lParam) == wmRButtonUp {
			tray.showMenu()
			return 0
		}

	case wmCloseApp, wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&tray.nid)))
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

func runTrayHelper() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	mtx, _, _ := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr("Local\\ErlikDiscordTrayMutex"))))
	if mtx != 0 {
		lastErr, _, _ := procGetLastError.Call()
		if lastErr == errorAlreadyExist {
			return
		}
		defer procCloseHandle.Call(mtx)
	}

	setDPIAware()
	hInst := getHInstance()

	tray = &trayState{
		startedAt: time.Now(),
	}

	className := utf16Ptr("ErlikDiscordTrayClass")
	icon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInst,
		HIcon:         icon,
		LpszClassName: className,
		HIconSm:       icon,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// Invisible message-only window — no floating bar on screen
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord Tray"))),
		wsPopup,
		0, 0, 0, 0,
		hwndMessage, 0, hInst, 0,
	)
	tray.hwnd = hwnd

	tray.nid = notifyIconDataW{
		CbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:             hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTrayCallback,
		HIcon:            icon,
	}
	tip, _ := syscall.UTF16FromString("ErlikDiscord — Phoenix'ten Vencord / Orijinal Discord'a Geçiş")
	copy(tray.nid.SzTip[:], tip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&tray.nid)))

	// Monitor Phoenix process in a background goroutine (never block GUI thread)
	stopMon := make(chan struct{})
	defer close(stopMon)
	go func() {
		ticker := time.NewTicker(2500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopMon:
				return
			case <-ticker.C:
				if isPhoenixRunning() {
					tray.seenPhx = true
				} else if tray.seenPhx || time.Since(tray.startedAt) > 20*time.Second {
					procPostMessageW.Call(hwnd, wmCloseApp, 0, 0)
					return
				}
			}
		}
	}()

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
